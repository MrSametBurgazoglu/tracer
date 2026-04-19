package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/MrSametBurgazoglu/tracer/models"
	postgresStore "github.com/MrSametBurgazoglu/tracer/internal/store/postgres/store"
	"github.com/MrSametBurgazoglu/tracer/internal/testutil"
	"github.com/google/uuid"
)

const testDBURL = "postgresql://tracer:tracer@localhost:5432/tracer_test?sslmode=disable"

func getTestStore(t *testing.T) postgresStore.Store {
	db, err := models.NewDB(&models.Options{Url: testDBURL})
	if err != nil {
		t.Skip("PostgreSQL not available, skipping integration test:", err)
	}
	if err := db.Ping(context.Background()); err != nil {
		t.Skip("PostgreSQL not available, skipping integration test:", err)
	}
	db.Exit()

	store, err := postgresStore.NewStore(testDBURL)
	if err != nil {
		t.Skip("PostgreSQL not available, skipping integration test:", err)
	}
	t.Cleanup(func() { store.Exit() })
	return store
}

func getTestDB(t *testing.T) models.IDatabase {
	db, err := models.NewDB(&models.Options{Url: testDBURL})
	if err != nil {
		t.Skip("PostgreSQL not available, skipping integration test:", err)
	}
	if err := db.Ping(context.Background()); err != nil {
		t.Skip("PostgreSQL not available, skipping integration test:", err)
	}
	t.Cleanup(func() { db.Exit() })
	return db
}

func createTestProcess(t *testing.T, ctx context.Context, db models.IDatabase, serviceName string) uuid.UUID {
	t.Helper()
	process := models.Newprocess(ctx, db)
	process.SetServiceName(serviceName)
	process.SetHost("test-host")
	process.SetProcessType(models.ProcessTypeEndpoint)
	if err := process.Create(); err != nil {
		t.Fatalf("failed to create test process: %v", err)
	}
	return process.GetID()
}

func createTestSpan(t *testing.T, ctx context.Context, db models.IDatabase, processID uuid.UUID, traceID, spanID string) {
	t.Helper()
	span := models.Newspan(ctx, db)
	span.SetTraceID(traceID)
	span.SetSpanID(spanID)
	span.SetOperation("test-operation")
	span.SetSpanType(models.SpanTypeInternal)
	span.SetStartTime(time.Now())
	span.SetDurationNs(1000000)
	span.SetProcessID(processID)
	if err := span.Create(); err != nil {
		t.Fatalf("failed to create test span: %v", err)
	}
}

func TestStoreGetSpansByTraceID(t *testing.T) {
	ctx := context.Background()
	store := getTestStore(t)
	db := getTestDB(t)

	testutil.TruncateTables(t, db)

	processID := createTestProcess(t, ctx, db, "test-service")
	traceID := "test-trace-123"
	createTestSpan(t, ctx, db, processID, traceID, "span-1")
	createTestSpan(t, ctx, db, processID, traceID, "span-2")

	spans, err := store.GetSpansByTraceID(ctx, traceID)
	if err != nil {
		t.Fatalf("GetSpansByTraceID failed: %v", err)
	}

	if len(spans) != 2 {
		t.Errorf("expected 2 spans, got %d", len(spans))
	}

	if spans[0].GetTraceID() != traceID {
		t.Errorf("expected trace_id %s, got %s", traceID, spans[0].GetTraceID())
	}

	emptySpans, err := store.GetSpansByTraceID(ctx, "non-existent-trace")
	if err != nil {
		t.Fatalf("GetSpansByTraceID with non-existent trace failed: %v", err)
	}
	if len(emptySpans) != 0 {
		t.Errorf("expected 0 spans for non-existent trace, got %d", len(emptySpans))
	}
}

func TestStoreListSpans(t *testing.T) {
	ctx := context.Background()
	store := getTestStore(t)
	db := getTestDB(t)

	testutil.TruncateTables(t, db)

	processID := createTestProcess(t, ctx, db, "list-spans-service")
	traceID := "test-trace-list"
	createTestSpan(t, ctx, db, processID, traceID, "span-a")
	createTestSpan(t, ctx, db, processID, traceID, "span-b")

	spans, err := store.ListSpans(ctx, "", "", "", "", "", 50, 0)
	if err != nil {
		t.Fatalf("ListSpans failed: %v", err)
	}

	if len(spans) < 2 {
		t.Errorf("expected at least 2 spans, got %d", len(spans))
	}

	spans, err = store.ListSpans(ctx, "list-spans-service", "", "", "", "", 50, 0)
	if err != nil {
		t.Fatalf("ListSpans with service name failed: %v", err)
	}

	if len(spans) != 2 {
		t.Errorf("expected 2 spans for service filter, got %d", len(spans))
	}

	spans, err = store.ListSpans(ctx, "", "internal", "", "", "", 50, 0)
	if err != nil {
		t.Fatalf("ListSpans with span type failed: %v", err)
	}

	if len(spans) < 2 {
		t.Errorf("expected at least 2 spans for type filter, got %d", len(spans))
	}

	spans, err = store.ListSpans(ctx, "", "", "test-operation", "", "", 50, 0)
	if err != nil {
		t.Fatalf("ListSpans with operation filter failed: %v", err)
	}

	if len(spans) < 2 {
		t.Errorf("expected at least 2 spans for operation filter, got %d", len(spans))
	}

	spans, err = store.ListSpans(ctx, "", "", "", "", "", 1, 0)
	if err != nil {
		t.Fatalf("ListSpans with pagination failed: %v", err)
	}

	if len(spans) != 1 {
		t.Errorf("expected 1 span with page size 1, got %d", len(spans))
	}
}

func TestStoreGetProcessByServiceName(t *testing.T) {
	ctx := context.Background()
	store := getTestStore(t)
	db := getTestDB(t)

	testutil.TruncateTables(t, db)

	serviceName := "test-service-for-lookup"
	processID := createTestProcess(t, ctx, db, serviceName)

	process, err := store.GetProcessByServiceName(ctx, serviceName)
	if err != nil {
		t.Fatalf("GetProcessByServiceName failed: %v", err)
	}

	if process == nil {
		t.Fatal("expected process to be found, got nil")
	}

	if process.GetServiceName() != serviceName {
		t.Errorf("expected service_name %s, got %s", serviceName, process.GetServiceName())
	}

	if process.GetID() != processID {
		t.Errorf("expected process ID %v, got %v", processID, process.GetID())
	}

	nonExistentProcess, err := store.GetProcessByServiceName(ctx, "non-existent-service")
	if err != nil {
		t.Fatalf("GetProcessByServiceName with non-existent service failed: %v", err)
	}

	if nonExistentProcess != nil {
		t.Error("expected nil for non-existent service, got process")
	}
}
