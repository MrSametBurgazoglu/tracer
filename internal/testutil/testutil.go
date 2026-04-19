package testutil

import (
	"context"
	"testing"

	"github.com/MrSametBurgazoglu/tracer/internal/service"
	postgresStore "github.com/MrSametBurgazoglu/tracer/internal/store/postgres/store"
	"github.com/MrSametBurgazoglu/tracer/models"
	"github.com/MrSametBurgazoglu/tracer/pkg/cache"
	"github.com/jackc/pgx/v5"
)

const testDBURL = "postgresql://tracer:tracer@localhost:5432/tracer_test?sslmode=disable"

func NewTestDB(t *testing.T) models.IDatabase {
	t.Helper()
	db, err := models.NewDB(&models.Options{Url: testDBURL})
	if err != nil {
		t.Skip("PostgreSQL not available, skipping integration test:", err)
	}
	if err := db.Ping(context.Background()); err != nil {
		db.Exit()
		t.Skip("PostgreSQL not available, skipping integration test:", err)
	}
	t.Cleanup(func() { db.Exit() })
	return db
}

func NewTestStore(t *testing.T) postgresStore.Store {
	t.Helper()
	_ = NewTestDB(t)
	store, err := postgresStore.NewStore(testDBURL)
	if err != nil {
		t.Skip("PostgreSQL not available, skipping integration test:", err)
	}
	t.Cleanup(func() { store.Exit() })
	return store
}

func NewTestCache(t *testing.T) *cache.Cache {
	t.Helper()
	c := cache.NewCache(5*60, 1000)
	t.Cleanup(func() { c.Stop() })
	return c
}

func NewTestService(t *testing.T) service.Service {
	t.Helper()
	store := NewTestStore(t)
	c := NewTestCache(t)
	return service.InitService(store, c, 0, 0)
}

func TruncateTables(t *testing.T, db models.IDatabase) {
	t.Helper()
	db.Exec(context.Background(), "TRUNCATE TABLE spans CASCADE", pgx.NamedArgs{})
	db.Exec(context.Background(), "TRUNCATE TABLE processes CASCADE", pgx.NamedArgs{})
}
