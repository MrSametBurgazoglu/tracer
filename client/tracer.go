package client

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Tracer struct {
	config   *Config
	reporter *Reporter
	traceID  string
}

func NewTracer(config *Config) (*Tracer, error) {
	reporter, err := NewReporter(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create reporter: %w", err)
	}
	return &Tracer{
		config:   config,
		reporter: reporter,
		traceID:  uuid.New().String(),
	}, nil
}

func (t *Tracer) TraceID() string { return t.traceID }

func (t *Tracer) StartDatabaseSpan(dbSystem, dbStatement string) *Span {
	s := t.newSpan(SpanTypeDatabase, dbStatement)
	s.SetTag("db.system", dbSystem)
	return s
}

func (t *Tracer) StartChildDatabaseSpan(parent *Span, dbSystem, dbStatement string) *Span {
	s := newChildSpan(parent, SpanTypeDatabase, dbStatement)
	s.SetTag("db.system", dbSystem)
	return s
}

func (t *Tracer) StartInternalServiceSpan(serviceName, operation string) *Span {
	s := t.newSpan(SpanTypeInternalService, operation)
	s.SetTag("service.name", serviceName)
	return s
}

func (t *Tracer) StartChildInternalServiceSpan(parent *Span, serviceName, operation string) *Span {
	s := newChildSpan(parent, SpanTypeInternalService, operation)
	s.SetTag("service.name", serviceName)
	return s
}

func (t *Tracer) StartMiddlewareSpan(middlewareName string) *Span {
	return t.newSpan(SpanTypeMiddleware, middlewareName)
}

func (t *Tracer) StartChildMiddlewareSpan(parent *Span, middlewareName string) *Span {
	return newChildSpan(parent, SpanTypeMiddleware, middlewareName)
}

func (t *Tracer) StartExternalServiceSpan(serviceName, url string) *Span {
	s := t.newSpan(SpanTypeExternalService, url)
	s.SetTag("external.service", serviceName)
	s.SetTag("external.url", url)
	return s
}

func (t *Tracer) StartChildExternalServiceSpan(parent *Span, serviceName, url string) *Span {
	s := newChildSpan(parent, SpanTypeExternalService, url)
	s.SetTag("external.service", serviceName)
	s.SetTag("external.url", url)
	return s
}

func (t *Tracer) Close() error {
	return t.reporter.Close()
}

func (t *Tracer) newSpan(spanType SpanType, operation string) *Span {
	return &Span{
		traceID:   t.traceID,
		spanID:    uuid.New().String(),
		operation: operation,
		name:      operation,
		startTime: time.Now(),
		spanType:  spanType,
		tags:      make(map[string]string),
		logs:      make([]LogEntry, 0),
		reporter:  t.reporter,
	}
}
