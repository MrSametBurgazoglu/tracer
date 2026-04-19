package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/MrSametBurgazoglu/enterprise/client"
	"github.com/MrSametBurgazoglu/tracer/gen/tracerv1"
	"github.com/MrSametBurgazoglu/tracer/internal/buffer"
	"github.com/MrSametBurgazoglu/tracer/models"
	"github.com/MrSametBurgazoglu/tracer/pkg/convert"
	"github.com/MrSametBurgazoglu/tracer/pkg/strutil"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s *service) ReportSpans(ctx context.Context, protoSpans []*tracerv1.Span, process *tracerv1.Process) (int32, error) {
	var processID uuid.UUID
	if process != nil {
		var err error
		processID, err = s.ensureProcess(ctx, process)
		if err != nil {
			return 0, err
		}
	}

	db := s.store.GetClient()
	accepted := int32(0)

	for _, protoSpan := range protoSpans {
		span := models.Newspan(ctx, db)
		span.SetTraceID(protoSpan.TraceId)
		span.SetSpanID(protoSpan.SpanId)
		if protoSpan.ParentSpanId != "" {
			span.SetParentSpanIDValue(protoSpan.ParentSpanId)
		}
		span.SetOperation(protoSpan.Operation)
		if protoSpan.Name != "" {
			span.SetName(strutil.StrPtr(protoSpan.Name))
		} else {
			span.SetName(strutil.StrPtr(protoSpan.Operation))
		}
		span.SetSpanType(models.SpanType(convert.ProtoSpanTypeToString(protoSpan.Type)))
		if protoSpan.StartTime != nil {
			span.SetStartTime(protoSpan.StartTime.AsTime())
		}
		span.SetDurationNs(int(protoSpan.DurationNs))

		tags := make(map[string]any)
		for k, v := range protoSpan.Tags {
			tags[k] = v
		}
		span.SetTags(tags)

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

		span.SetDefaults()
		s.buffer.Add(span, processID)
		accepted++

		s.updateSpanCache(protoSpan)
	}

	return accepted, nil
}

func (s *service) RegisterProcess(ctx context.Context, protoProcess *tracerv1.Process) (string, error) {
	db := s.store.GetClient()
	process := models.Newprocess(ctx, db)
	process.SetServiceName(protoProcess.ServiceName)
	process.SetHost(protoProcess.Host)
	process.SetProcessType(models.ProcessType(processTypeToString(protoProcess.Type)))
	process.SetUpdatedAt(time.Now())

	if protoProcess.Name != "" {
		process.SetName(strutil.StrPtr(protoProcess.Name))
	} else if method, ok := protoProcess.Tags["endpoint.method"]; ok {
		if url, ok := protoProcess.Tags["endpoint.url"]; ok {
			process.SetName(strutil.StrPtr(method + " " + url))
		} else {
			process.SetName(strutil.StrPtr(protoProcess.ServiceName))
		}
	} else {
		process.SetName(strutil.StrPtr(protoProcess.ServiceName))
	}

	tags := make(map[string]any)
	for k, v := range protoProcess.Tags {
		tags[k] = v
	}
	process.SetTags(tags)

	if protoProcess.Extra != "" {
		process.SetExtra(map[string]any{"raw": protoProcess.Extra})
	} else {
		process.SetExtra(map[string]any{})
	}

	if err := process.Create(); err != nil {
		return "", err
	}

	processID := process.GetID().String()

	s.cache.Set("process:"+processID, protoProcess)
	s.cache.Set("service:"+protoProcess.ServiceName, processID)

	return processID, nil
}

func (s *service) ensureProcess(ctx context.Context, protoProcess *tracerv1.Process) (uuid.UUID, error) {
	if cachedID, ok := s.cache.Get("service:" + protoProcess.ServiceName); ok {
		if id, err := uuid.Parse(cachedID.(string)); err == nil {
			return id, nil
		}
	}

	db := s.store.GetClient()
	processList := models.NewprocessList(ctx, db)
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

	process := models.Newprocess(ctx, db)
	process.SetServiceName(protoProcess.ServiceName)
	process.SetHost(protoProcess.Host)
	process.SetProcessType(models.ProcessType(processTypeToString(protoProcess.Type)))
	process.SetUpdatedAt(time.Now())

	if protoProcess.Name != "" {
		process.SetName(strutil.StrPtr(protoProcess.Name))
	} else if method, ok := protoProcess.Tags["endpoint.method"]; ok {
		if url, ok := protoProcess.Tags["endpoint.url"]; ok {
			process.SetName(strutil.StrPtr(method + " " + url))
		} else {
			process.SetName(strutil.StrPtr(protoProcess.ServiceName))
		}
	} else {
		process.SetName(strutil.StrPtr(protoProcess.ServiceName))
	}

	tags := make(map[string]any)
	for k, v := range protoProcess.Tags {
		tags[k] = v
	}
	process.SetTags(tags)

	if protoProcess.Extra != "" {
		process.SetExtra(map[string]any{"raw": protoProcess.Extra})
	} else {
		process.SetExtra(map[string]any{})
	}

	if err := process.Create(); err != nil {
		return uuid.Nil, err
	}

	id := process.GetID()
	s.cache.Set("process:"+id.String(), protoProcess)
	s.cache.Set("service:"+protoProcess.ServiceName, id.String())
	return id, nil
}

func (s *service) updateSpanCache(protoSpan *tracerv1.Span) {
	s.cache.Set("span:"+protoSpan.SpanId, protoSpan)

	key := "trace:" + protoSpan.TraceId
	var spanIDs []string
	if cached, ok := s.cache.Get(key); ok {
		spanIDs = cached.([]string)
	}
	spanIDs = append(spanIDs, protoSpan.SpanId)
	s.cache.Set(key, spanIDs)
}

func processTypeToString(t tracerv1.ProcessType) string {
	switch t {
	case tracerv1.ProcessType_PROCESS_TYPE_ENDPOINT:
		return "endpoint"
	default:
		return "internal"
	}
}

type spanWithChangedFields interface {
	GetChangedFields() map[string]any
}

func (s *service) bulkCreateSpans(entries []buffer.BufferEntry) error {
	if len(entries) == 0 {
		return nil
	}

	ctx := context.Background()
	db := s.store.GetClient().(models.IDatabase)

	if len(entries) == 1 {
		entry := entries[0]
		sf, ok := entry.Span.(spanWithChangedFields)
		if !ok {
			return fmt.Errorf("span does not implement GetChangedFields")
		}
		fields := sf.GetChangedFields()
		args := pgx.NamedArgs{}
		for k, v := range fields {
			args[k] = v
		}

		columns := make([]string, 0, len(fields))
		placeholders := make([]string, 0, len(fields))
		for col := range fields {
			columns = append(columns, col)
			placeholders = append(placeholders, "@"+col)
		}

		sql := fmt.Sprintf("INSERT INTO span (%s) VALUES (%s)",
			strings.Join(columns, ", "), strings.Join(placeholders, ", "))
		_, err := db.Exec(ctx, sql, args)
		if err != nil {
			return err
		}

		if traceID := entry.Span.GetTraceID(); traceID != "" {
			s.cache.Delete("read:trace:" + traceID)
		}

		return nil
	}

	firstEntry := entries[0]
	sf, ok := firstEntry.Span.(spanWithChangedFields)
	if !ok {
		return fmt.Errorf("span does not implement GetChangedFields")
	}
	firstFields := sf.GetChangedFields()

	columns := make([]string, 0, len(firstFields))
	for col := range firstFields {
		columns = append(columns, col)
	}

	args := pgx.NamedArgs{}
	valueGroups := make([]string, 0, len(entries))

	for i, entry := range entries {
		sf, ok := entry.Span.(spanWithChangedFields)
		if !ok {
			return fmt.Errorf("span at index %d does not implement GetChangedFields", i)
		}
		fields := sf.GetChangedFields()

		placeholders := make([]string, 0, len(columns))
		for _, col := range columns {
			paramName := fmt.Sprintf("%s_%d", col, i)
			args[paramName] = fields[col]
			placeholders = append(placeholders, "@"+paramName)
		}
		valueGroups = append(valueGroups, fmt.Sprintf("(%s)", strings.Join(placeholders, ", ")))
	}

	sql := fmt.Sprintf("INSERT INTO span (%s) VALUES %s",
		strings.Join(columns, ", "), strings.Join(valueGroups, ", "))

	_, err := db.Exec(ctx, sql, args)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if traceID := entry.Span.GetTraceID(); traceID != "" {
			s.cache.Delete("read:trace:" + traceID)
		}
	}

	return nil
}
