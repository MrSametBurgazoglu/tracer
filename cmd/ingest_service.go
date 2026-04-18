package main

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/MrSametBurgazoglu/enterprise/client"
	"github.com/MrSametBurgazoglu/tracer/gen/tracerv1"
	"github.com/MrSametBurgazoglu/tracer/models"
	"github.com/MrSametBurgazoglu/tracer/pkg/cache"
	"github.com/google/uuid"
)

type IngestService struct {
	tracerv1.UnimplementedIngestServiceServer
	db    models.IDatabase
	cache *cache.Cache
}

func NewIngestService(db models.IDatabase, c *cache.Cache) *IngestService {
	return &IngestService{db: db, cache: c}
}

func (s *IngestService) ReportSpans(ctx context.Context, req *tracerv1.ReportSpansRequest) (*tracerv1.ReportSpansResponse, error) {
	// Auto-register process if needed
	var processID uuid.UUID
	if req.Process != nil {
		var err error
		processID, err = s.ensureProcess(ctx, req.Process)
		if err != nil {
			return nil, err
		}
	}

	accepted := int32(0)
	for _, protoSpan := range req.Spans {
		span := models.Newspan(ctx, s.db)
		span.SetTraceID(protoSpan.TraceId)
		span.SetSpanID(protoSpan.SpanId)
		if protoSpan.ParentSpanId != "" {
			span.SetParentSpanIDValue(protoSpan.ParentSpanId)
		}
		span.SetOperation(protoSpan.Operation)
		if protoSpan.Name != "" {
			span.SetName(strPtr(protoSpan.Name))
		} else {
			span.SetName(strPtr(protoSpan.Operation))
		}
		span.SetSpanType(models.SpanType(spanTypeToString(protoSpan.Type)))
		if protoSpan.StartTime != nil {
			span.SetStartTime(protoSpan.StartTime.AsTime())
		}
		span.SetDurationNs(int(protoSpan.DurationNs))

		// Convert tags
		tags := make(map[string]any)
		for k, v := range protoSpan.Tags {
			tags[k] = v
		}
		span.SetTags(tags)

		// Convert logs
		logEntries := make([]any, 0)
		for _, logEntry := range protoSpan.Logs {
			entry := map[string]any{
				"message": logEntry.Message,
			}
			if logEntry.Timestamp != nil {
				entry["timestamp"] = logEntry.Timestamp.AsTime().Format(time.RFC3339Nano)
			}
			if len(logEntry.Fields) > 0 {
				fields := make(map[string]any)
				for k, v := range logEntry.Fields {
					fields[k] = v
				}
				entry["fields"] = fields
			}
			logEntries = append(logEntries, entry)
		}
		span.SetLogs(map[string]any{"entries": logEntries})

		if protoSpan.Extra != "" {
			span.SetExtra(map[string]any{"raw": protoSpan.Extra})
		} else {
			span.SetExtra(map[string]any{})
		}

		span.SetProcessID(processID)

		// Write to PostgreSQL first
		if err := span.Create(); err != nil {
			log.Printf("Failed to create span: %v", err)
			continue
		}
		accepted++

		// Then update cache (don't fail on cache error)
		s.updateSpanCache(protoSpan)
	}

	return &tracerv1.ReportSpansResponse{AcceptedCount: accepted}, nil
}

func (s *IngestService) RegisterProcess(ctx context.Context, req *tracerv1.RegisterProcessRequest) (*tracerv1.RegisterProcessResponse, error) {
	protoProcess := req.Process

	process := models.Newprocess(ctx, s.db)
	process.SetServiceName(protoProcess.ServiceName)
	process.SetHost(protoProcess.Host)
	process.SetProcessType(models.ProcessType(processTypeToString(protoProcess.Type)))
	process.SetUpdatedAt(time.Now())

	if protoProcess.Name != "" {
		process.SetName(strPtr(protoProcess.Name))
	} else if method, ok := protoProcess.Tags["endpoint.method"]; ok {
		if url, ok := protoProcess.Tags["endpoint.url"]; ok {
			process.SetName(strPtr(method + " " + url))
		} else {
			process.SetName(strPtr(protoProcess.ServiceName))
		}
	} else {
		process.SetName(strPtr(protoProcess.ServiceName))
	}

	if len(protoProcess.Tags) > 0 {
		tags := make(map[string]any)
		for k, v := range protoProcess.Tags {
			tags[k] = v
		}
		process.SetTags(tags)
	}

	if protoProcess.Extra != "" {
		process.SetExtra(map[string]any{"raw": protoProcess.Extra})
	}

	if err := process.Create(); err != nil {
		return nil, err
	}

	processID := process.GetID().String()

	s.cache.Set("process:"+processID, protoProcess)
	s.cache.Set("service:"+protoProcess.ServiceName, processID)

	return &tracerv1.RegisterProcessResponse{ProcessId: processID}, nil
}

func (s *IngestService) ensureProcess(ctx context.Context, protoProcess *tracerv1.Process) (uuid.UUID, error) {
	if cachedID, ok := s.cache.Get("service:" + protoProcess.ServiceName); ok {
		if id, err := uuid.Parse(cachedID.(string)); err == nil {
			return id, nil
		}
	}

	processList := models.NewprocessList(ctx, s.db)
	processList.Where(processList.IsServiceNameEqual(protoProcess.ServiceName))
	if err := processList.List(); err != nil {
		if !errors.Is(err, client.NotFoundError) {
			return uuid.Nil, err
		}
	}
	if len(processList.Items) > 0 {
		id := processList.Items[0].GetID()
		s.cache.Set("process:"+id.String(), protoProcess)
		s.cache.Set("service:"+protoProcess.ServiceName, id.String())
		return id, nil
	}

	process := models.Newprocess(ctx, s.db)
	process.SetServiceName(protoProcess.ServiceName)
	process.SetHost(protoProcess.Host)
	process.SetProcessType(models.ProcessType(processTypeToString(protoProcess.Type)))
	process.SetUpdatedAt(time.Now())

	if protoProcess.Name != "" {
		process.SetName(strPtr(protoProcess.Name))
	} else if method, ok := protoProcess.Tags["endpoint.method"]; ok {
		if url, ok := protoProcess.Tags["endpoint.url"]; ok {
			process.SetName(strPtr(method + " " + url))
		} else {
			process.SetName(strPtr(protoProcess.ServiceName))
		}
	} else {
		process.SetName(strPtr(protoProcess.ServiceName))
	}

	if len(protoProcess.Tags) > 0 {
		tags := make(map[string]any)
		for k, v := range protoProcess.Tags {
			tags[k] = v
		}
		process.SetTags(tags)
	}

	if protoProcess.Extra != "" {
		process.SetExtra(map[string]any{"raw": protoProcess.Extra})
	}

	if err := process.Create(); err != nil {
		return uuid.Nil, err
	}

	id := process.GetID()
	s.cache.Set("process:"+id.String(), protoProcess)
	s.cache.Set("service:"+protoProcess.ServiceName, id.String())
	return id, nil
}

func (s *IngestService) updateSpanCache(protoSpan *tracerv1.Span) {
	s.cache.Set("span:"+protoSpan.SpanId, protoSpan)

	key := "trace:" + protoSpan.TraceId
	var spanIDs []string
	if cached, ok := s.cache.Get(key); ok {
		spanIDs = cached.([]string)
	}
	spanIDs = append(spanIDs, protoSpan.SpanId)
	s.cache.Set(key, spanIDs)
}

func spanTypeToString(t tracerv1.SpanType) string {
	switch t {
	case tracerv1.SpanType_SPAN_TYPE_DATABASE:
		return "database"
	case tracerv1.SpanType_SPAN_TYPE_INTERNAL_SERVICE:
		return "internal-service"
	case tracerv1.SpanType_SPAN_TYPE_MIDDLEWARE:
		return "middleware"
	case tracerv1.SpanType_SPAN_TYPE_EXTERNAL_SERVICE:
		return "external-service"
	default:
		return "internal"
	}
}

func processTypeToString(t tracerv1.ProcessType) string {
	switch t {
	case tracerv1.ProcessType_PROCESS_TYPE_ENDPOINT:
		return "endpoint"
	default:
		return "internal"
	}
}

func strPtr(s string) *string { return &s }
