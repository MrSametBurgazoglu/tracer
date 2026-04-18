package service

import (
	"encoding/json"
	"fmt"

	"github.com/MrSametBurgazoglu/tracer/internal/models"
	postgresStore "github.com/MrSametBurgazoglu/tracer/internal/store/postgres/store"
)

func convertSpanToDTO(spanModel postgresStore.SpanModel, processModel postgresStore.ProcessModel) models.TraceSpan {
	span := models.TraceSpan{
		TraceID:    spanModel.GetTraceID(),
		SpanID:     spanModel.GetSpanID(),
		Operation:  spanModel.GetOperation(),
		Name:       derefStrDefault(spanModel.GetName(), spanModel.GetOperation()),
		Type:       string(spanModel.GetSpanType()),
		StartTime:  spanModel.GetStartTime().Format("2006-01-02T15:04:05.999999999Z07:00"),
		DurationNs: int64(spanModel.GetDurationNs()),
		Tags:       map[string]string{},
		Logs:       []models.LogEntry{},
	}

	if parentSpanID := spanModel.GetParentSpanID(); parentSpanID != nil {
		span.ParentSpanID = *parentSpanID
	}

	if tags := spanModel.GetTags(); len(tags) > 0 {
		for k, v := range tags {
			span.Tags[k] = fmt.Sprintf("%v", v)
		}
	}

	if logs := spanModel.GetLogs(); len(logs) > 0 {
		span.Logs = convertLogsToDTO(logs)
	}

	if extra := spanModel.GetExtra(); len(extra) > 0 {
		if raw, ok := extra["raw"].(string); ok {
			span.Extra = raw
		} else {
			if bytes, err := json.Marshal(extra); err == nil {
				span.Extra = string(bytes)
			}
		}
	}

	if processModel != nil {
		span.Process = convertProcessToDTO(processModel)
	}

	return span
}

func convertProcessToDTO(processModel postgresStore.ProcessModel) *models.Process {
	name := derefStr(processModel.GetName())
	if name == "" {
		tags := processModel.GetTags()
		if method, ok := tags["endpoint.method"].(string); ok {
			if url, ok := tags["endpoint.url"].(string); ok {
				name = method + " " + url
			} else {
				name = processModel.GetServiceName()
			}
		} else {
			name = processModel.GetServiceName()
		}
	}

	process := &models.Process{
		ID:          processModel.GetID().String(),
		ServiceName: processModel.GetServiceName(),
		Name:        name,
		Host:        processModel.GetHost(),
		Type:        string(processModel.GetProcessType()),
		CreatedAt:   processModel.GetCreatedAt().Format("2006-01-02T15:04:05.999999999Z07:00"),
		Tags:        map[string]string{},
	}

	if tags := processModel.GetTags(); len(tags) > 0 {
		for k, v := range tags {
			process.Tags[k] = fmt.Sprintf("%v", v)
		}
	}

	if extra := processModel.GetExtra(); len(extra) > 0 {
		if bytes, err := json.Marshal(extra); err == nil {
			process.Extra = string(bytes)
		}
	}

	return process
}

func convertLogsToDTO(logs map[string]any) []models.LogEntry {
	entries := []models.LogEntry{}
	if logsEntries, ok := logs["entries"].([]any); ok {
		for _, entry := range logsEntries {
			if entryMap, ok := entry.(map[string]any); ok {
				logEntry := models.LogEntry{}
				if msg, ok := entryMap["message"].(string); ok {
					logEntry.Message = msg
				}
				if tsStr, ok := entryMap["timestamp"].(string); ok {
					logEntry.Timestamp = tsStr
				}
				if fields, ok := entryMap["fields"].(map[string]any); ok {
					logEntry.Fields = make(map[string]string, len(fields))
					for k, v := range fields {
						logEntry.Fields[k] = fmt.Sprintf("%v", v)
					}
				}
				entries = append(entries, logEntry)
			}
		}
	}
	return entries
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func derefStrDefault(s *string, fallback string) string {
	if s != nil && *s != "" {
		return *s
	}
	return fallback
}
