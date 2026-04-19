package service_test

import (
	"context"
	"testing"

	"github.com/MrSametBurgazoglu/tracer/gen/tracerv1"
	"github.com/MrSametBurgazoglu/tracer/internal/models"
	"github.com/MrSametBurgazoglu/tracer/internal/testutil"
	ormmodels "github.com/MrSametBurgazoglu/tracer/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReportSpans_BatchWrite(t *testing.T) {
	ctx := context.Background()
	svc := testutil.NewTestService(t)
	db := testutil.NewTestDB(t)

	testutil.TruncateTables(t, db)

	process := &tracerv1.Process{
		ServiceName: "batch-test-service",
		Host:        "localhost",
	}

	spans := []*tracerv1.Span{
		{TraceId: "batch-trace-1", SpanId: "batch-span-1", Operation: "GET /api/test"},
		{TraceId: "batch-trace-1", SpanId: "batch-span-2", Operation: "POST /api/test"},
		{TraceId: "batch-trace-2", SpanId: "batch-span-3", Operation: "DELETE /api/test"},
	}

	accepted, err := svc.ReportSpans(ctx, spans, process)
	require.NoError(t, err)
	assert.Equal(t, int32(3), accepted)

	// Flush buffer and verify spans are in DB
	svc.Stop()

	// Verify spans persisted using ORM directly
	spanList := ormmodels.NewspanList(ctx, db)
	require.NoError(t, spanList.List())

	found := make(map[string]bool)
	for _, s := range spanList.Items {
		found[s.GetSpanID()] = true
	}
	assert.True(t, found["batch-span-1"])
	assert.True(t, found["batch-span-2"])
	assert.True(t, found["batch-span-3"])
}

func TestReportSpans_GracefulShutdown(t *testing.T) {
	ctx := context.Background()
	svc := testutil.NewTestService(t)
	db := testutil.NewTestDB(t)

	testutil.TruncateTables(t, db)

	process := &tracerv1.Process{
		ServiceName: "shutdown-test-service",
		Host:        "localhost",
	}

	spans := []*tracerv1.Span{
		{TraceId: "shutdown-trace", SpanId: "shutdown-span-1", Operation: "GET /shutdown"},
	}

	accepted, err := svc.ReportSpans(ctx, spans, process)
	require.NoError(t, err)
	assert.Equal(t, int32(1), accepted)

	svc.Stop()

	freshSvc := testutil.NewTestService(t)

	resp, errResp := freshSvc.GetTrace(ctx, &models.GetTraceRequest{TraceID: "shutdown-trace"})
	require.Nil(t, errResp)
	assert.Len(t, resp.Spans, 1)
	assert.Equal(t, "shutdown-span-1", resp.Spans[0].SpanID)
}
