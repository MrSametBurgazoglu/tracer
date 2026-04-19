package service_test

import (
	"context"
	"testing"

	"github.com/MrSametBurgazoglu/tracer/internal/models"
	"github.com/MrSametBurgazoglu/tracer/internal/testutil"
	ormmodels "github.com/MrSametBurgazoglu/tracer/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListTraces(t *testing.T) {
	ctx := context.Background()
	svc := testutil.NewTestService(t)
	db := testutil.NewTestDB(t)

	testutil.TruncateTables(t, db)

	process := ormmodels.Newprocess(ctx, db)
	process.SetServiceName("test-service")
	process.SetHost("localhost")
	process.SetProcessType(ormmodels.ProcessTypeEndpoint)
	if err := process.Create(); err != nil {
		t.Fatalf("failed to create process: %v", err)
	}

	traceID := "test-trace-456"
	span1 := ormmodels.Newspan(ctx, db)
	span1.SetTraceID(traceID)
	span1.SetSpanID("span-1")
	span1.SetOperation("GET /api/users")
	span1.SetSpanType(ormmodels.SpanTypeInternal)
	span1.SetStartTime(span1.GetStartTime())
	span1.SetDurationNs(5000000)
	span1.SetProcessID(process.GetID())
	if err := span1.Create(); err != nil {
		t.Fatalf("failed to create span1: %v", err)
	}

	span2 := ormmodels.Newspan(ctx, db)
	span2.SetTraceID(traceID)
	span2.SetSpanID("span-2")
	span2.SetOperation("SELECT * FROM users")
	span2.SetSpanType(ormmodels.SpanTypeDatabase)
	span2.SetStartTime(span2.GetStartTime())
	span2.SetDurationNs(3000000)
	span2.SetProcessID(process.GetID())
	if err := span2.Create(); err != nil {
		t.Fatalf("failed to create span2: %v", err)
	}

	req := &models.ListTracesRequest{
		PageSize: 50,
	}

	resp, errResp := svc.ListTraces(ctx, req)
	if errResp != nil {
		t.Fatalf("ListTraces failed: %s", errResp.ErrorMessage)
	}

	if len(resp.Traces) == 0 {
		t.Fatal("expected at least one trace, got none")
	}

	foundTrace := false
	for _, trace := range resp.Traces {
		if trace.TraceID == traceID {
			foundTrace = true
			if len(trace.Spans) != 2 {
				t.Errorf("expected 2 spans in trace, got %d", len(trace.Spans))
			}
			break
		}
	}

	if !foundTrace {
		t.Errorf("trace %s not found in response", traceID)
	}

	reqWithFilter := &models.ListTracesRequest{
		ServiceName: "test-service",
		PageSize:    50,
	}

	respFiltered, errResp := svc.ListTraces(ctx, reqWithFilter)
	if errResp != nil {
		t.Fatalf("ListTraces with filter failed: %s", errResp.ErrorMessage)
	}

	if len(respFiltered.Traces) == 0 {
		t.Fatal("expected at least one trace with service filter, got none")
	}

	reqWithPagination := &models.ListTracesRequest{
		PageSize: 1,
	}

	respPaginated, errResp := svc.ListTraces(ctx, reqWithPagination)
	if errResp != nil {
		t.Fatalf("ListTraces with pagination failed: %s", errResp.ErrorMessage)
	}

	if len(respPaginated.Traces) != 1 {
		t.Errorf("expected 1 trace with page size 1, got %d", len(respPaginated.Traces))
	}
}

func TestGetTrace(t *testing.T) {
	ctx := context.Background()
	svc := testutil.NewTestService(t)
	db := testutil.NewTestDB(t)

	testutil.TruncateTables(t, db)

	process := ormmodels.Newprocess(ctx, db)
	process.SetServiceName("get-trace-service")
	process.SetHost("localhost")
	process.SetProcessType(ormmodels.ProcessTypeEndpoint)
	if err := process.Create(); err != nil {
		t.Fatalf("failed to create process: %v", err)
	}

	traceID := "test-trace-789"
	span1 := ormmodels.Newspan(ctx, db)
	span1.SetTraceID(traceID)
	span1.SetSpanID("get-span-1")
	span1.SetOperation("GET /api/orders")
	span1.SetSpanType(ormmodels.SpanTypeInternal)
	span1.SetStartTime(span1.GetStartTime())
	span1.SetDurationNs(8000000)
	span1.SetProcessID(process.GetID())
	if err := span1.Create(); err != nil {
		t.Fatalf("failed to create span1: %v", err)
	}

	span2 := ormmodels.Newspan(ctx, db)
	span2.SetTraceID(traceID)
	span2.SetSpanID("get-span-2")
	span2.SetOperation("POST /api/notify")
	span2.SetSpanType(ormmodels.SpanTypeExternalService)
	span2.SetStartTime(span2.GetStartTime())
	span2.SetDurationNs(2000000)
	span2.SetProcessID(process.GetID())
	if err := span2.Create(); err != nil {
		t.Fatalf("failed to create span2: %v", err)
	}

	req := &models.GetTraceRequest{
		TraceID: traceID,
	}

	resp, errResp := svc.GetTrace(ctx, req)
	if errResp != nil {
		t.Fatalf("GetTrace failed: %s", errResp.ErrorMessage)
	}

	if len(resp.Spans) != 2 {
		t.Errorf("expected 2 spans, got %d", len(resp.Spans))
	}

	spanIDs := make(map[string]bool)
	for _, span := range resp.Spans {
		spanIDs[span.SpanID] = true
		if span.TraceID != traceID {
			t.Errorf("expected trace_id %s, got %s", traceID, span.TraceID)
		}
		if span.Process == nil {
			t.Error("expected process to be populated in span")
		} else {
			if span.Process.ServiceName != "get-trace-service" {
				t.Errorf("expected service_name get-trace-service, got %s", span.Process.ServiceName)
			}
		}
	}

	if !spanIDs["get-span-1"] || !spanIDs["get-span-2"] {
		t.Error("expected both span IDs to be present in response")
	}

	reqNonExistent := &models.GetTraceRequest{
		TraceID: "non-existent-trace",
	}

	respNonExistent, errResp := svc.GetTrace(ctx, reqNonExistent)
	if errResp != nil {
		t.Fatalf("GetTrace with non-existent trace failed: %s", errResp.ErrorMessage)
	}

	if len(respNonExistent.Spans) != 0 {
		t.Errorf("expected 0 spans for non-existent trace, got %d", len(respNonExistent.Spans))
	}
}

func TestGetTrace_CacheHit(t *testing.T) {
	ctx := context.Background()
	svc := testutil.NewTestService(t)
	db := testutil.NewTestDB(t)

	testutil.TruncateTables(t, db)

	process := ormmodels.Newprocess(ctx, db)
	process.SetServiceName("cache-test-service")
	process.SetHost("localhost")
	process.SetProcessType(ormmodels.ProcessTypeEndpoint)
	require.NoError(t, process.Create())

	span := ormmodels.Newspan(ctx, db)
	span.SetTraceID("cache-trace-1")
	span.SetSpanID("cache-span-1")
	span.SetOperation("GET /cached")
	span.SetSpanType(ormmodels.SpanTypeInternal)
	span.SetStartTime(span.GetStartTime())
	span.SetDurationNs(1000000)
	span.SetProcessID(process.GetID())
	require.NoError(t, span.Create())

	resp1, errResp := svc.GetTrace(ctx, &models.GetTraceRequest{TraceID: "cache-trace-1"})
	require.Nil(t, errResp)
	require.Len(t, resp1.Spans, 1)
	assert.Equal(t, "cache-span-1", resp1.Spans[0].SpanID)

	testutil.TruncateTables(t, db)

	resp2, errResp := svc.GetTrace(ctx, &models.GetTraceRequest{TraceID: "cache-trace-1"})
	require.Nil(t, errResp)
	assert.Len(t, resp2.Spans, 1)
	assert.Equal(t, "cache-span-1", resp2.Spans[0].SpanID)
}
