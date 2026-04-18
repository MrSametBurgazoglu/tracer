package client

import (
	"encoding/json"
	"strconv"
	"time"

	"github.com/MrSametBurgazoglu/tracer/gen/tracerv1"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type SpanType string

const (
	SpanTypeInternal        SpanType = "internal"
	SpanTypeDatabase        SpanType = "database"
	SpanTypeInternalService SpanType = "internal-service"
	SpanTypeMiddleware      SpanType = "middleware"
	SpanTypeExternalService SpanType = "external-service"
)

type LogEntry struct {
	Timestamp time.Time
	Message   string
	Fields    map[string]string
}

type Span struct {
	traceID      string
	spanID       string
	parentSpanID string
	operation    string
	name         string
	startTime    time.Time
	duration     time.Duration
	tags         map[string]string
	spanType     SpanType
	extra        map[string]interface{}
	logs         []LogEntry
	finished     bool
	reporter     *Reporter
}

func newChildSpan(parent *Span, spanType SpanType, operation string) *Span {
	return &Span{
		traceID:      parent.traceID,
		spanID:       uuid.New().String(),
		parentSpanID: parent.spanID,
		operation:    operation,
		name:         operation,
		startTime:    time.Now(),
		spanType:     spanType,
		tags:         make(map[string]string),
		logs:         make([]LogEntry, 0),
		reporter:     parent.reporter,
	}
}

func (s *Span) TraceID() string          { return s.traceID }
func (s *Span) SpanID() string           { return s.spanID }
func (s *Span) ParentSpanID() string     { return s.parentSpanID }
func (s *Span) Operation() string        { return s.operation }
func (s *Span) Name() string             { return s.name }
func (s *Span) Type() SpanType           { return s.spanType }
func (s *Span) Tags() map[string]string  { return s.tags }
func (s *Span) Logs() []LogEntry         { return s.logs }
func (s *Span) Extra() map[string]interface{} { return s.extra }

func (s *Span) SetTag(key, value string) *Span {
	s.tags[key] = value
	return s
}

func (s *Span) AddLog(message string, fields map[string]string) *Span {
	s.logs = append(s.logs, LogEntry{
		Timestamp: time.Now(),
		Message:   message,
		Fields:    fields,
	})
	return s
}

func (s *Span) SetExtra(data map[string]interface{}) *Span {
	s.extra = data
	return s
}

func (s *Span) SetName(name string) *Span {
	s.name = name
	return s
}

func (s *Span) SetRowsAffected(rows int) *Span {
	s.tags["db.rows_affected"] = strconv.Itoa(rows)
	return s
}

func (s *Span) SetStatusCode(code int) *Span {
	s.tags["service.status_code"] = strconv.Itoa(code)
	return s
}

func (s *Span) SetRequestPayload(payload string) *Span {
	s.tags["service.request_payload"] = payload
	return s
}

func (s *Span) SetResponsePayload(payload string) *Span {
	s.tags["service.response_payload"] = payload
	return s
}

func (s *Span) SetLayer(layer string) *Span {
	s.tags["middleware.layer"] = layer
	return s
}

func (s *Span) SetMethod(method string) *Span {
	s.tags["external.method"] = method
	return s
}

func (s *Span) SetRequestHeaders(headers map[string]string) *Span {
	if s.extra == nil {
		s.extra = make(map[string]interface{})
	}
	s.extra["request_headers"] = headers
	return s
}

func (s *Span) SetResponseHeaders(headers map[string]string) *Span {
	if s.extra == nil {
		s.extra = make(map[string]interface{})
	}
	s.extra["response_headers"] = headers
	return s
}

func (s *Span) Finish() {
	if s.finished {
		return
	}
	s.duration = time.Since(s.startTime)
	s.finished = true
	if s.reporter != nil {
		s.reporter.Add(s)
	}
}

func (s *Span) ToProto() *tracerv1.Span {
	protoSpan := &tracerv1.Span{
		TraceId:      s.traceID,
		SpanId:       s.spanID,
		ParentSpanId: s.parentSpanID,
		Operation:    s.operation,
		Name:         s.name,
		StartTime:    timestamppb.New(s.startTime),
		DurationNs:   s.duration.Nanoseconds(),
		Tags:         s.tags,
		Type:         spanTypeToProto(s.spanType),
	}

	if s.extra != nil {
		extraBytes, _ := json.Marshal(s.extra)
		protoSpan.Extra = string(extraBytes)
	}

	for _, log := range s.logs {
		protoSpan.Logs = append(protoSpan.Logs, &tracerv1.LogEntry{
			Timestamp: timestamppb.New(log.Timestamp),
			Message:   log.Message,
			Fields:    log.Fields,
		})
	}

	return protoSpan
}

func spanTypeToProto(t SpanType) tracerv1.SpanType {
	switch t {
	case SpanTypeDatabase:
		return tracerv1.SpanType_SPAN_TYPE_DATABASE
	case SpanTypeInternalService:
		return tracerv1.SpanType_SPAN_TYPE_INTERNAL_SERVICE
	case SpanTypeMiddleware:
		return tracerv1.SpanType_SPAN_TYPE_MIDDLEWARE
	case SpanTypeExternalService:
		return tracerv1.SpanType_SPAN_TYPE_EXTERNAL_SERVICE
	default:
		return tracerv1.SpanType_SPAN_TYPE_INTERNAL
	}
}
