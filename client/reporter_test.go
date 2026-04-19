package client

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/MrSametBurgazoglu/tracer/gen/tracerv1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
)

type mockIngestServer struct {
	tracerv1.UnimplementedIngestServiceServer
	receivedSpans []*tracerv1.Span
	receivedProcess *tracerv1.Process
	callCount int
}

func (m *mockIngestServer) ReportSpans(ctx context.Context, req *tracerv1.ReportSpansRequest) (*tracerv1.ReportSpansResponse, error) {
	m.receivedSpans = append(m.receivedSpans, req.Spans...)
	m.receivedProcess = req.Process
	m.callCount++
	return &tracerv1.ReportSpansResponse{AcceptedCount: int32(len(req.Spans))}, nil
}

func (m *mockIngestServer) RegisterProcess(ctx context.Context, req *tracerv1.RegisterProcessRequest) (*tracerv1.RegisterProcessResponse, error) {
	return &tracerv1.RegisterProcessResponse{ProcessId: "test-process-id"}, nil
}

func startMockServer(t *testing.T) (*grpc.Server, string) {
	t.Helper()

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	mockServer := &mockIngestServer{
		receivedSpans: make([]*tracerv1.Span, 0),
	}

	server := grpc.NewServer()
	tracerv1.RegisterIngestServiceServer(server, mockServer)

	go func() {
		err := server.Serve(lis)
		assert.NoError(t, err)
	}()

	t.Cleanup(func() {
		server.Stop()
	})

	return server, lis.Addr().String()
}

func TestReporterCreation(t *testing.T) {
	_, addr := startMockServer(t)

	config := DefaultConfig()
	config.ServerAddr = addr
	config.ServiceName = "test-service"
	config.Name = "test-name"

	reporter, err := NewReporter(config)
	require.NoError(t, err)
	require.NotNil(t, reporter)
	assert.NotNil(t, reporter.client)
	assert.NotNil(t, reporter.conn)

	err = reporter.Close()
	assert.NoError(t, err)
}

func TestReporterAddAndFlush(t *testing.T) {
	_, addr := startMockServer(t)

	config := DefaultConfig()
	config.ServerAddr = addr
	config.ServiceName = "test-service"
	config.Name = "test-name"
	config.BatchSize = 2

	reporter, err := NewReporter(config)
	require.NoError(t, err)

	span1 := &Span{
		traceID:   "trace-1",
		spanID:    "span-1",
		operation: "operation-1",
		name:      "operation-1",
		startTime: time.Now(),
		spanType:  SpanTypeDatabase,
		tags:      make(map[string]string),
		logs:      make([]LogEntry, 0),
		reporter:  reporter,
	}

	span1.Finish()

	span2 := &Span{
		traceID:   "trace-1",
		spanID:    "span-2",
		operation: "operation-2",
		name:      "operation-2",
		startTime: time.Now(),
		spanType:  SpanTypeDatabase,
		tags:      make(map[string]string),
		logs:      make([]LogEntry, 0),
		reporter:  reporter,
	}

	span2.Finish()

	time.Sleep(100 * time.Millisecond)

	err = reporter.Close()
	assert.NoError(t, err)
}

func TestReporterFlushOnClose(t *testing.T) {
	_, addr := startMockServer(t)

	config := DefaultConfig()
	config.ServerAddr = addr
	config.ServiceName = "test-service"
	config.Name = "test-name"
	config.FlushInterval = 1 * time.Second

	reporter, err := NewReporter(config)
	require.NoError(t, err)

	span := &Span{
		traceID:   "trace-1",
		spanID:    "span-1",
		operation: "operation-1",
		name:      "operation-1",
		startTime: time.Now(),
		spanType:  SpanTypeDatabase,
		tags:      make(map[string]string),
		logs:      make([]LogEntry, 0),
		reporter:  reporter,
	}

	span.Finish()

	err = reporter.Close()
	assert.NoError(t, err)
}

func TestReporterBufferOverflow(t *testing.T) {
	_, addr := startMockServer(t)

	config := DefaultConfig()
	config.ServerAddr = addr
	config.ServiceName = "test-service"
	config.Name = "test-name"
	config.MaxBufferSize = 5

	reporter, err := NewReporter(config)
	require.NoError(t, err)

	for i := 0; i < 10; i++ {
		span := &Span{
			traceID:   "trace-1",
			spanID:    "span-" + string(rune('a'+i)),
			operation: "operation",
			name:      "operation",
			startTime: time.Now(),
			spanType:  SpanTypeDatabase,
			tags:      make(map[string]string),
			logs:      make([]LogEntry, 0),
			reporter:  reporter,
		}
		span.Finish()
	}

	time.Sleep(100 * time.Millisecond)

	err = reporter.Close()
	assert.NoError(t, err)
}

func TestReporterFlushLoop(t *testing.T) {
	_, addr := startMockServer(t)

	config := DefaultConfig()
	config.ServerAddr = addr
	config.ServiceName = "test-service"
	config.Name = "test-name"
	config.FlushInterval = 100 * time.Millisecond

	reporter, err := NewReporter(config)
	require.NoError(t, err)

	span := &Span{
		traceID:   "trace-1",
		spanID:    "span-1",
		operation: "operation-1",
		name:      "operation-1",
		startTime: time.Now(),
		spanType:  SpanTypeDatabase,
		tags:      make(map[string]string),
		logs:      make([]LogEntry, 0),
		reporter:  reporter,
	}

	span.Finish()

	time.Sleep(200 * time.Millisecond)

	err = reporter.Close()
	assert.NoError(t, err)
}

func TestReporterDefaultValues(t *testing.T) {
	config := &Config{
		ServerAddr:    "localhost:4317",
		ServiceName:   "test-service",
		Name:          "test-name",
		FlushInterval: -1,
		BatchSize:     -1,
		MaxBufferSize: -1,
	}

	_, addr := startMockServer(t)
	config.ServerAddr = addr

	reporter, err := NewReporter(config)
	require.NoError(t, err)

	assert.Equal(t, 5*time.Second, reporter.config.FlushInterval)
	assert.Equal(t, 100, reporter.config.BatchSize)
	assert.Equal(t, 10000, reporter.config.MaxBufferSize)

	err = reporter.Close()
	assert.NoError(t, err)
}

func TestReporterWithCustomConfig(t *testing.T) {
	_, addr := startMockServer(t)

	config := &Config{
		ServerAddr:    addr,
		ServiceName:   "custom-service",
		Name:          "custom-name",
		Host:          "custom-host",
		APIKey:        "custom-api-key",
		ProcessType:   ProcessTypeEndpoint,
		BatchSize:     50,
		FlushInterval: 2 * time.Second,
		MaxBufferSize: 5000,
		Tags: map[string]string{
			"env":  "test",
			"team": "backend",
		},
		Extra: map[string]interface{}{
			"version": "1.0.0",
		},
	}

	reporter, err := NewReporter(config)
	require.NoError(t, err)

	assert.Equal(t, "custom-service", reporter.config.ServiceName)
	assert.Equal(t, "custom-name", reporter.config.Name)
	assert.Equal(t, "custom-host", reporter.config.Host)
	assert.Equal(t, "custom-api-key", reporter.config.APIKey)
	assert.Equal(t, ProcessTypeEndpoint, reporter.config.ProcessType)
	assert.Equal(t, 50, reporter.config.BatchSize)
	assert.Equal(t, 2*time.Second, reporter.config.FlushInterval)
	assert.Equal(t, 5000, reporter.config.MaxBufferSize)
	assert.Equal(t, "test", reporter.config.Tags["env"])
	assert.Equal(t, "backend", reporter.config.Tags["team"])
	assert.Equal(t, "1.0.0", reporter.config.Extra["version"])

	err = reporter.Close()
	assert.NoError(t, err)
}

func TestReporterMultipleFlushes(t *testing.T) {
	_, addr := startMockServer(t)

	config := DefaultConfig()
	config.ServerAddr = addr
	config.ServiceName = "test-service"
	config.Name = "test-name"
	config.BatchSize = 2

	reporter, err := NewReporter(config)
	require.NoError(t, err)

	for i := 0; i < 6; i++ {
		span := &Span{
			traceID:   "trace-1",
			spanID:    "span-" + string(rune('0'+i)),
			operation: "operation",
			name:      "operation",
			startTime: time.Now(),
			spanType:  SpanTypeDatabase,
			tags:      make(map[string]string),
			logs:      make([]LogEntry, 0),
			reporter:  reporter,
		}
		span.Finish()
	}

	time.Sleep(100 * time.Millisecond)

	err = reporter.Close()
	assert.NoError(t, err)
}

func TestProcessTypeConversion(t *testing.T) {
	tests := []struct {
		name     string
		input    ProcessType
		expected tracerv1.ProcessType
	}{
		{"endpoint", ProcessTypeEndpoint, tracerv1.ProcessType_PROCESS_TYPE_ENDPOINT},
		{"internal", ProcessTypeInternal, tracerv1.ProcessType_PROCESS_TYPE_INTERNAL},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := processTypeToProto(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}
