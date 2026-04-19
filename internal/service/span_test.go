package service_test

import (
	"context"
	"testing"

	"github.com/MrSametBurgazoglu/tracer/internal/models"
	"github.com/MrSametBurgazoglu/tracer/internal/testutil"
	ormmodels "github.com/MrSametBurgazoglu/tracer/models"
)

func TestListSpans(t *testing.T) {
	ctx := context.Background()
	svc := testutil.NewTestService(t)
	db := testutil.NewTestDB(t)

	testutil.TruncateTables(t, db)

	process := ormmodels.Newprocess(ctx, db)
	process.SetServiceName("list-spans-service")
	process.SetHost("localhost")
	process.SetProcessType(ormmodels.ProcessTypeEndpoint)
	if err := process.Create(); err != nil {
		t.Fatalf("failed to create process: %v", err)
	}

	span1 := ormmodels.Newspan(ctx, db)
	span1.SetTraceID("trace-1")
	span1.SetSpanID("span-list-1")
	span1.SetOperation("GET /api/products")
	span1.SetSpanType(ormmodels.SpanTypeInternal)
	span1.SetStartTime(span1.GetStartTime())
	span1.SetDurationNs(4000000)
	span1.SetProcessID(process.GetID())
	if err := span1.Create(); err != nil {
		t.Fatalf("failed to create span1: %v", err)
	}

	span2 := ormmodels.Newspan(ctx, db)
	span2.SetTraceID("trace-2")
	span2.SetSpanID("span-list-2")
	span2.SetOperation("SELECT * FROM products")
	span2.SetSpanType(ormmodels.SpanTypeDatabase)
	span2.SetStartTime(span2.GetStartTime())
	span2.SetDurationNs(2000000)
	span2.SetProcessID(process.GetID())
	if err := span2.Create(); err != nil {
		t.Fatalf("failed to create span2: %v", err)
	}

	req := &models.ListSpansRequest{
		PageSize: 50,
	}

	resp, errResp := svc.ListSpans(ctx, req)
	if errResp != nil {
		t.Fatalf("ListSpans failed: %s", errResp.ErrorMessage)
	}

	if len(resp.Spans) < 2 {
		t.Errorf("expected at least 2 spans, got %d", len(resp.Spans))
	}

	foundSpan1 := false
	foundSpan2 := false
	for _, span := range resp.Spans {
		if span.SpanID == "span-list-1" {
			foundSpan1 = true
			if span.Operation != "GET /api/products" {
				t.Errorf("expected operation GET /api/products, got %s", span.Operation)
			}
		}
		if span.SpanID == "span-list-2" {
			foundSpan2 = true
			if span.Operation != "SELECT * FROM products" {
				t.Errorf("expected operation SELECT * FROM products, got %s", span.Operation)
			}
		}
		if span.Process == nil {
			t.Error("expected process to be populated in span")
		} else {
			if span.Process.ServiceName != "list-spans-service" {
				t.Errorf("expected service_name list-spans-service, got %s", span.Process.ServiceName)
			}
		}
	}

	if !foundSpan1 || !foundSpan2 {
		t.Error("expected both spans to be present in response")
	}

	reqWithFilter := &models.ListSpansRequest{
		ServiceName: "list-spans-service",
		PageSize:    50,
	}

	respFiltered, errResp := svc.ListSpans(ctx, reqWithFilter)
	if errResp != nil {
		t.Fatalf("ListSpans with filter failed: %s", errResp.ErrorMessage)
	}

	if len(respFiltered.Spans) < 2 {
		t.Errorf("expected at least 2 spans with service filter, got %d", len(respFiltered.Spans))
	}

	reqWithTypeFilter := &models.ListSpansRequest{
		Type:     "database",
		PageSize: 50,
	}

	respTypeFiltered, errResp := svc.ListSpans(ctx, reqWithTypeFilter)
	if errResp != nil {
		t.Fatalf("ListSpans with type filter failed: %s", errResp.ErrorMessage)
	}

	if len(respTypeFiltered.Spans) < 1 {
		t.Error("expected at least 1 database span, got none")
	}

	for _, span := range respTypeFiltered.Spans {
		if span.Type != "database" {
			t.Errorf("expected type database, got %s", span.Type)
		}
	}

	reqWithPagination := &models.ListSpansRequest{
		PageSize: 1,
	}

	respPaginated, errResp := svc.ListSpans(ctx, reqWithPagination)
	if errResp != nil {
		t.Fatalf("ListSpans with pagination failed: %s", errResp.ErrorMessage)
	}

	if len(respPaginated.Spans) != 1 {
		t.Errorf("expected 1 span with page size 1, got %d", len(respPaginated.Spans))
	}
}

func TestGetSpan(t *testing.T) {
	ctx := context.Background()
	svc := testutil.NewTestService(t)
	db := testutil.NewTestDB(t)

	testutil.TruncateTables(t, db)

	process := ormmodels.Newprocess(ctx, db)
	process.SetServiceName("get-span-service")
	process.SetHost("localhost")
	process.SetProcessType(ormmodels.ProcessTypeEndpoint)
	if err := process.Create(); err != nil {
		t.Fatalf("failed to create process: %v", err)
	}

	spanID := "get-span-123"
	span := ormmodels.Newspan(ctx, db)
	span.SetTraceID("trace-get")
	span.SetSpanID(spanID)
	span.SetOperation("GET /api/customers")
	span.SetSpanType(ormmodels.SpanTypeInternal)
	span.SetStartTime(span.GetStartTime())
	span.SetDurationNs(6000000)
	span.SetProcessID(process.GetID())
	if err := span.Create(); err != nil {
		t.Fatalf("failed to create span: %v", err)
	}

	req := &models.GetSpanRequest{
		SpanID: spanID,
	}

	resp, errResp := svc.GetSpan(ctx, req)
	if errResp != nil {
		t.Fatalf("GetSpan failed: %s", errResp.ErrorMessage)
	}

	if resp.Span == nil {
		t.Fatal("expected span to be returned, got nil")
	}

	if resp.Span.SpanID != spanID {
		t.Errorf("expected span_id %s, got %s", spanID, resp.Span.SpanID)
	}

	if resp.Span.Operation != "GET /api/customers" {
		t.Errorf("expected operation GET /api/customers, got %s", resp.Span.Operation)
	}

	if resp.Span.Type != "internal" {
		t.Errorf("expected type internal, got %s", resp.Span.Type)
	}

	if resp.Span.Process == nil {
		t.Error("expected process to be populated in span")
	} else {
		if resp.Span.Process.ServiceName != "get-span-service" {
			t.Errorf("expected service_name get-span-service, got %s", resp.Span.Process.ServiceName)
		}
		if resp.Span.Process.Host != "localhost" {
			t.Errorf("expected host localhost, got %s", resp.Span.Process.Host)
		}
	}

	reqNonExistent := &models.GetSpanRequest{
		SpanID: "non-existent-span",
	}

	respNonExistent, errResp := svc.GetSpan(ctx, reqNonExistent)
	if errResp == nil {
		t.Error("expected error for non-existent span, got nil")
	}

	if errResp.StatusCode != 404 {
		t.Errorf("expected status code 404, got %d", errResp.StatusCode)
	}

	if respNonExistent != nil && respNonExistent.Span != nil {
		t.Error("expected nil span for non-existent span")
	}
}
