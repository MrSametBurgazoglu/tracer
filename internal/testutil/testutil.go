package testutil

import (
	"context"
	"testing"

	"github.com/MrSametBurgazoglu/tracer/internal/service"
	postgresStore "github.com/MrSametBurgazoglu/tracer/internal/store/postgres/store"
	"github.com/MrSametBurgazoglu/tracer/models"
	"github.com/MrSametBurgazoglu/tracer/pkg/cache"
)

const testDBURL = "postgresql://tracer:tracer@localhost:5432/tracer_test?sslmode=disable"

func NewTestDB(t *testing.T) models.IDatabase {
	t.Helper()
	db, err := models.NewDB(&models.Options{Url: testDBURL})
	if err != nil {
		t.Fatalf("failed to connect test DB: %v", err)
	}
	t.Cleanup(func() { db.Exit() })
	return db
}

func NewTestStore(t *testing.T) postgresStore.Store {
	t.Helper()
	store, err := postgresStore.NewStore(testDBURL)
	if err != nil {
		t.Fatalf("failed to create test store: %v", err)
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
	return service.InitService(store, c)
}

func TruncateTables(t *testing.T, db models.IDatabase) {
	t.Helper()
	// Truncate spans then processes (FK order)
	db.Exec(context.Background(), "TRUNCATE TABLE spans CASCADE")
	db.Exec(context.Background(), "TRUNCATE TABLE processes CASCADE")
}
