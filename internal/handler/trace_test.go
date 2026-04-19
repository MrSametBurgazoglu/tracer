package handler_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/MrSametBurgazoglu/tracer/internal/models"
	"github.com/MrSametBurgazoglu/tracer/internal/testutil"
	ormmodels "github.com/MrSametBurgazoglu/tracer/models"
)

func TestListTracesHandler(t *testing.T) {
	ctx := t.Context()
	svc := testutil.NewTestService(t)
	db := testutil.NewTestDB(t)

	testutil.TruncateTables(t, db)

	process := ormmodels.Newprocess(ctx, db)
	process.SetServiceName("handler-test-service")
	process.SetHost("localhost")
	process.SetProcessType(ormmodels.ProcessTypeEndpoint)
	if err := process.Create(); err != nil {
		t.Fatalf("failed to create process: %v", err)
	}

	traceID := "handler-trace-123"
	span := ormmodels.Newspan(ctx, db)
	span.SetTraceID(traceID)
	span.SetSpanID("handler-span-1")
	span.SetOperation("GET /api/test")
	span.SetSpanType(ormmodels.SpanTypeInternal)
	span.SetStartTime(span.GetStartTime())
	span.SetDurationNs(1000000)
	span.SetProcessID(process.GetID())
	if err := span.Create(); err != nil {
		t.Fatalf("failed to create span: %v", err)
	}

	healthy := func(context.Context) error { return nil }
	server := testutil.NewTestServer(t, svc, healthy)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/traces")
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("failed to read response body: %v", err)
	}

	var result models.ListTracesResponse
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if len(result.Traces) == 0 {
		t.Error("expected at least one trace, got none")
	}

	foundTrace := false
	for _, trace := range result.Traces {
		if trace.TraceID == traceID {
			foundTrace = true
			if len(trace.Spans) == 0 {
				t.Error("expected at least one span in trace, got none")
			}
			break
		}
	}

	if !foundTrace {
		t.Errorf("trace %s not found in response", traceID)
	}

	respWithFilter, err := http.Get(server.URL + "/api/traces?service_name=handler-test-service")
	if err != nil {
		t.Fatalf("failed to make filtered request: %v", err)
	}
	defer respWithFilter.Body.Close()

	if respWithFilter.StatusCode != http.StatusOK {
		t.Errorf("expected status 200 for filtered request, got %d", respWithFilter.StatusCode)
	}

	bodyFiltered, err := io.ReadAll(respWithFilter.Body)
	if err != nil {
		t.Fatalf("failed to read filtered response body: %v", err)
	}

	var resultFiltered models.ListTracesResponse
	if err := json.Unmarshal(bodyFiltered, &resultFiltered); err != nil {
		t.Fatalf("failed to unmarshal filtered response: %v", err)
	}

	if len(resultFiltered.Traces) == 0 {
		t.Error("expected at least one trace with service filter, got none")
	}
}

func TestGetTraceHandler(t *testing.T) {
	ctx := t.Context()
	svc := testutil.NewTestService(t)
	db := testutil.NewTestDB(t)

	testutil.TruncateTables(t, db)

	process := ormmodels.Newprocess(ctx, db)
	process.SetServiceName("get-handler-service")
	process.SetHost("localhost")
	process.SetProcessType(ormmodels.ProcessTypeEndpoint)
	if err := process.Create(); err != nil {
		t.Fatalf("failed to create process: %v", err)
	}

	traceID := "get-handler-trace-456"
	span1 := ormmodels.Newspan(ctx, db)
	span1.SetTraceID(traceID)
	span1.SetSpanID("get-handler-span-1")
	span1.SetOperation("GET /api/items")
	span1.SetSpanType(ormmodels.SpanTypeInternal)
	span1.SetStartTime(span1.GetStartTime())
	span1.SetDurationNs(2000000)
	span1.SetProcessID(process.GetID())
	if err := span1.Create(); err != nil {
		t.Fatalf("failed to create span1: %v", err)
	}

	span2 := ormmodels.Newspan(ctx, db)
	span2.SetTraceID(traceID)
	span2.SetSpanID("get-handler-span-2")
	span2.SetOperation("SELECT * FROM items")
	span2.SetSpanType(ormmodels.SpanTypeDatabase)
	span2.SetStartTime(span2.GetStartTime())
	span2.SetDurationNs(1000000)
	span2.SetProcessID(process.GetID())
	if err := span2.Create(); err != nil {
		t.Fatalf("failed to create span2: %v", err)
	}

	healthy := func(context.Context) error { return nil }
	server := testutil.NewTestServer(t, svc, healthy)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/traces/" + traceID)
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("failed to read response body: %v", err)
	}

	var result models.GetTraceResponse
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if len(result.Spans) != 2 {
		t.Errorf("expected 2 spans, got %d", len(result.Spans))
	}

	spanIDs := make(map[string]bool)
	for _, span := range result.Spans {
		spanIDs[span.SpanID] = true
		if span.TraceID != traceID {
			t.Errorf("expected trace_id %s, got %s", traceID, span.TraceID)
		}
	}

	if !spanIDs["get-handler-span-1"] || !spanIDs["get-handler-span-2"] {
		t.Error("expected both span IDs to be present in response")
	}

	respNonExistent, err := http.Get(server.URL + "/api/traces/non-existent-trace")
	if err != nil {
		t.Fatalf("failed to make request for non-existent trace: %v", err)
	}
	defer respNonExistent.Body.Close()

	if respNonExistent.StatusCode != http.StatusOK {
		t.Errorf("expected status 200 for non-existent trace, got %d", respNonExistent.StatusCode)
	}

	bodyNonExistent, err := io.ReadAll(respNonExistent.Body)
	if err != nil {
		t.Fatalf("failed to read non-existent trace response body: %v", err)
	}

	var resultNonExistent models.GetTraceResponse
	if err := json.Unmarshal(bodyNonExistent, &resultNonExistent); err != nil {
		t.Fatalf("failed to unmarshal non-existent trace response: %v", err)
	}

	if len(resultNonExistent.Spans) != 0 {
		t.Errorf("expected 0 spans for non-existent trace, got %d", len(resultNonExistent.Spans))
	}
}

