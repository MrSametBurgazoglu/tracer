package client

import (
	"testing"
	"time"

	"github.com/MrSametBurgazoglu/tracer/gen/tracerv1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSpanBuilderMethods(t *testing.T) {
	span := &Span{
		traceID:   "trace-123",
		spanID:    "span-456",
		operation: "test-operation",
		name:      "test-operation",
		startTime: time.Now(),
		spanType:  SpanTypeDatabase,
		tags:      make(map[string]string),
		logs:      make([]LogEntry, 0),
	}

	assert.Equal(t, "trace-123", span.TraceID())
	assert.Equal(t, "span-456", span.SpanID())
	assert.Equal(t, "", span.ParentSpanID())
	assert.Equal(t, "test-operation", span.Operation())
	assert.Equal(t, "test-operation", span.Name())
	assert.Equal(t, SpanTypeDatabase, span.Type())
	assert.NotNil(t, span.Tags())
	assert.Empty(t, span.Tags())
	assert.Empty(t, span.Logs())
	assert.Nil(t, span.Extra())

	span.SetTag("key1", "value1")
	assert.Equal(t, "value1", span.Tags()["key1"])

	span.AddLog("test message", map[string]string{"field1": "value1"})
	assert.Len(t, span.Logs(), 1)
	assert.Equal(t, "test message", span.Logs()[0].Message)
	assert.Equal(t, "value1", span.Logs()[0].Fields["field1"])

	span.SetExtra(map[string]interface{}{"key": "value"})
	assert.Equal(t, "value", span.Extra()["key"])

	span.SetName("new-name")
	assert.Equal(t, "new-name", span.Name())

	span.SetRowsAffected(42)
	assert.Equal(t, "42", span.Tags()["db.rows_affected"])

	span.SetStatusCode(200)
	assert.Equal(t, "200", span.Tags()["service.status_code"])

	span.SetRequestPayload(`{"test": "request"}`)
	assert.Equal(t, `{"test": "request"}`, span.Tags()["service.request_payload"])

	span.SetResponsePayload(`{"test": "response"}`)
	assert.Equal(t, `{"test": "response"}`, span.Tags()["service.response_payload"])

	span.SetLayer("security")
	assert.Equal(t, "security", span.Tags()["middleware.layer"])

	span.SetMethod("GET")
	assert.Equal(t, "GET", span.Tags()["external.method"])

	span.SetRequestHeaders(map[string]string{"Content-Type": "application/json"})
	assert.Equal(t, "application/json", span.Extra()["request_headers"].(map[string]string)["Content-Type"])

	span.SetResponseHeaders(map[string]string{"Content-Type": "application/json"})
	assert.Equal(t, "application/json", span.Extra()["response_headers"].(map[string]string)["Content-Type"])
}

func TestSpanFinish(t *testing.T) {
	span := &Span{
		traceID:   "trace-123",
		spanID:    "span-456",
		operation: "test-operation",
		name:      "test-operation",
		startTime: time.Now(),
		spanType:  SpanTypeDatabase,
		tags:      make(map[string]string),
		logs:      make([]LogEntry, 0),
		reporter:  nil,
	}

	time.Sleep(10 * time.Millisecond)
	span.Finish()

	assert.True(t, span.finished)
	assert.Greater(t, span.duration, time.Duration(0))
	assert.GreaterOrEqual(t, span.duration, 10*time.Millisecond)

	span.Finish()
	assert.True(t, span.finished)
}

func TestChildSpanCreation(t *testing.T) {
	parent := &Span{
		traceID:   "trace-123",
		spanID:    "span-456",
		operation: "parent-operation",
		name:      "parent-operation",
		startTime: time.Now(),
		spanType:  SpanTypeInternalService,
		tags:      make(map[string]string),
		logs:      make([]LogEntry, 0),
		reporter:  nil,
	}

	child := newChildSpan(parent, SpanTypeDatabase, "child-operation")

	assert.Equal(t, parent.traceID, child.traceID)
	assert.Equal(t, parent.spanID, child.parentSpanID)
	assert.NotEqual(t, parent.spanID, child.spanID)
	assert.Equal(t, "child-operation", child.operation)
	assert.Equal(t, "child-operation", child.name)
	assert.Equal(t, SpanTypeDatabase, child.spanType)
}

func TestSpanToProto(t *testing.T) {
	span := &Span{
		traceID:      "trace-123",
		spanID:       "span-456",
		parentSpanID: "parent-789",
		operation:    "test-operation",
		name:         "test-name",
		startTime:    time.Now(),
		duration:     100 * time.Millisecond,
		spanType:     SpanTypeDatabase,
		tags: map[string]string{
			"db.system":        "postgresql",
			"db.rows_affected": "42",
		},
		extra: map[string]interface{}{
			"custom_field": "custom_value",
		},
		logs: []LogEntry{
			{
				Timestamp: time.Now(),
				Message:   "test log",
				Fields:    map[string]string{"key": "value"},
			},
		},
	}

	protoSpan := span.ToProto()

	require.NotNil(t, protoSpan)
	assert.Equal(t, "trace-123", protoSpan.TraceId)
	assert.Equal(t, "span-456", protoSpan.SpanId)
	assert.Equal(t, "parent-789", protoSpan.ParentSpanId)
	assert.Equal(t, "test-operation", protoSpan.Operation)
	assert.Equal(t, "test-name", protoSpan.Name)
	assert.Equal(t, int64(100*time.Millisecond), protoSpan.DurationNs)
	assert.Equal(t, tracerv1.SpanType_SPAN_TYPE_DATABASE, protoSpan.Type)
	assert.Equal(t, "postgresql", protoSpan.Tags["db.system"])
	assert.Equal(t, "42", protoSpan.Tags["db.rows_affected"])
	assert.NotEmpty(t, protoSpan.Extra)

	assert.Len(t, protoSpan.Logs, 1)
	assert.Equal(t, "test log", protoSpan.Logs[0].Message)
	assert.Equal(t, "value", protoSpan.Logs[0].Fields["key"])
}

func TestSpanToProtoForDifferentTypes(t *testing.T) {
	tests := []struct {
		name     string
		spanType SpanType
		expected tracerv1.SpanType
	}{
		{"internal", SpanTypeInternal, tracerv1.SpanType_SPAN_TYPE_INTERNAL},
		{"database", SpanTypeDatabase, tracerv1.SpanType_SPAN_TYPE_DATABASE},
		{"internal-service", SpanTypeInternalService, tracerv1.SpanType_SPAN_TYPE_INTERNAL_SERVICE},
		{"middleware", SpanTypeMiddleware, tracerv1.SpanType_SPAN_TYPE_MIDDLEWARE},
		{"external-service", SpanTypeExternalService, tracerv1.SpanType_SPAN_TYPE_EXTERNAL_SERVICE},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			span := &Span{
				traceID:   "trace-123",
				spanID:    "span-456",
				operation: "test-operation",
				name:      "test-name",
				startTime: time.Now(),
				duration:  100 * time.Millisecond,
				spanType:  tt.spanType,
				tags:      make(map[string]string),
				logs:      make([]LogEntry, 0),
			}

			protoSpan := span.ToProto()
			assert.Equal(t, tt.expected, protoSpan.Type)
		})
	}
}

func TestSpanToProtoWithNilExtra(t *testing.T) {
	span := &Span{
		traceID:   "trace-123",
		spanID:    "span-456",
		operation: "test-operation",
		name:      "test-name",
		startTime: time.Now(),
		duration:  100 * time.Millisecond,
		spanType:  SpanTypeInternal,
		tags:      make(map[string]string),
		logs:      make([]LogEntry, 0),
		extra:     nil,
	}

	protoSpan := span.ToProto()
	assert.Empty(t, protoSpan.Extra)
}

func TestSpanToProtoWithEmptyLogs(t *testing.T) {
	span := &Span{
		traceID:   "trace-123",
		spanID:    "span-456",
		operation: "test-operation",
		name:      "test-name",
		startTime: time.Now(),
		duration:  100 * time.Millisecond,
		spanType:  SpanTypeInternal,
		tags:      make(map[string]string),
		logs:      make([]LogEntry, 0),
	}

	protoSpan := span.ToProto()
	assert.Empty(t, protoSpan.Logs)
}

func TestLogEntry(t *testing.T) {
	timestamp := time.Now()
	fields := map[string]string{"key": "value"}

	entry := LogEntry{
		Timestamp: timestamp,
		Message:   "test message",
		Fields:    fields,
	}

	assert.Equal(t, timestamp, entry.Timestamp)
	assert.Equal(t, "test message", entry.Message)
	assert.Equal(t, "value", entry.Fields["key"])
}

func TestSpanTypeConstants(t *testing.T) {
	assert.Equal(t, SpanType("internal"), SpanTypeInternal)
	assert.Equal(t, SpanType("database"), SpanTypeDatabase)
	assert.Equal(t, SpanType("internal-service"), SpanTypeInternalService)
	assert.Equal(t, SpanType("middleware"), SpanTypeMiddleware)
	assert.Equal(t, SpanType("external-service"), SpanTypeExternalService)
}

func TestSpanBuilderChaining(t *testing.T) {
	span := &Span{
		traceID:   "trace-123",
		spanID:    "span-456",
		operation: "test-operation",
		name:      "test-operation",
		startTime: time.Now(),
		spanType:  SpanTypeDatabase,
		tags:      make(map[string]string),
		logs:      make([]LogEntry, 0),
	}

	result := span.
		SetTag("key1", "value1").
		SetTag("key2", "value2").
		SetName("new-name").
		SetRowsAffected(42).
		SetStatusCode(200).
		AddLog("message", map[string]string{"field": "value"})

	assert.Same(t, span, result)
	assert.Equal(t, "value1", span.Tags()["key1"])
	assert.Equal(t, "value2", span.Tags()["key2"])
	assert.Equal(t, "new-name", span.Name())
	assert.Equal(t, "42", span.Tags()["db.rows_affected"])
	assert.Equal(t, "200", span.Tags()["service.status_code"])
	assert.Len(t, span.Logs(), 1)
}
