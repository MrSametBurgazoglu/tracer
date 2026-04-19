package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/MrSametBurgazoglu/enterprise/migrate"
	"github.com/MrSametBurgazoglu/tracer/db_models"
	"github.com/MrSametBurgazoglu/tracer/gen/tracerv1"
	"github.com/MrSametBurgazoglu/tracer/internal/configs"
	"github.com/MrSametBurgazoglu/tracer/internal/handler"
	"github.com/MrSametBurgazoglu/tracer/internal/service"
	postgresStore "github.com/MrSametBurgazoglu/tracer/internal/store/postgres/store"
	"github.com/MrSametBurgazoglu/tracer/models"
	"github.com/MrSametBurgazoglu/tracer/pkg/middleware"
	"github.com/MrSametBurgazoglu/tracer/pkg/cache"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	envVariables, err := configs.LoadEnvVars()
	if err != nil {
		log.Fatal(err)
	}

	dbURL := fmt.Sprintf("postgresql://%s:%s@%s:%s/%s?search_path=public&sslmode=disable",
		envVariables.Postgres.User, envVariables.Postgres.Password,
		envVariables.Postgres.Server, envVariables.Postgres.Port, envVariables.Postgres.DB)

	migrate.AutoApplyMigration(context.Background(), dbURL, "tracer_schema", db_models.Process(), db_models.Span())

	db, err := models.NewDB(&models.Options{Url: dbURL})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Exit()

	store, err := postgresStore.NewStore(dbURL)
	if err != nil {
		log.Fatalf("Failed to create store: %v", err)
	}
	defer store.Exit()

	c := cache.NewCache(7*24*time.Hour, 100000)
	c.StartCleanup(time.Hour)
	defer c.Stop()

	var flushInterval time.Duration
	var maxSize int
	if envVariables.Batch != nil {
		flushInterval = time.Duration(envVariables.Batch.FlushIntervalMs) * time.Millisecond
		maxSize = envVariables.Batch.MaxSize
	}
	svc := service.InitService(store, c, flushInterval, maxSize)

	healthCheck := func(ctx context.Context) error {
		_, err := db.Exec(ctx, "SELECT 1", pgx.NamedArgs{})
		return err
	}
	mux := handler.SetHandlers(svc, healthCheck)

	var h http.Handler = mux
	h = middleware.CORS([]string{"*"})(h)

	httpPort := envVariables.HTTP.Port
	if httpPort == "" {
		httpPort = "8080"
	} else if httpPort[0] != ':' {
		httpPort = ":" + httpPort
	}

	hs := &http.Server{
		Addr:         httpPort,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		IdleTimeout:  5 * time.Second,
		Handler:      h,
	}

	grpcPort := envVariables.GRPC.Port
	if grpcPort == "" {
		grpcPort = "4317"
	}

	gsrv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(middleware.APIKeyInterceptor),
	)

	tracerv1.RegisterIngestServiceServer(gsrv, NewIngestService(svc))
	tracerv1.RegisterQueryServiceServer(gsrv, NewQueryService(svc))

	reflection.Register(gsrv)

	lis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	errs := make(chan error)
	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
		errs <- errors.New((<-c).String())
	}()

	go func() {
		log.Printf("Tracer HTTP server listening on %s", httpPort)
		if err := hs.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errs <- err
		}
	}()

	go func() {
		log.Printf("Tracer gRPC server listening on :%s", grpcPort)
		if err := gsrv.Serve(lis); err != nil {
			errs <- err
		}
	}()

	err = <-errs
	log.Printf("shutting down: %v", err)

	ctx, cf := context.WithTimeout(context.Background(), 10*time.Second)
	defer cf()

	if err := hs.Shutdown(ctx); err != nil {
		log.Printf("error shutting down HTTP server: %v", err)
	}

	gsrv.GracefulStop()

	svc.Stop()
}
