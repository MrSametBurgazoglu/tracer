package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/MrSametBurgazoglu/enterprise/client"
	"github.com/MrSametBurgazoglu/tracer/gen/tracerv1"
	"github.com/MrSametBurgazoglu/tracer/models"
	"github.com/MrSametBurgazoglu/tracer/pkg/cache"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type QueryService struct {
	tracerv1.UnimplementedQueryServiceServer
	db    models.IDatabase
	cache *cache.Cache
}

func NewQueryService(db models.IDatabase, c *cache.Cache) *QueryService {
	return &QueryService{db: db, cache: c}
}

func (s *QueryService) GetTrace(ctx context.Context, req *tracerv1.GetTraceRequest) (*tracerv1.GetTraceResponse, error) {
	traceID := req.TraceId
	var spans []*tracerv1.Span

	if cachedSpanIDs, ok := s.cache.Get("trace:" + traceID); ok {
		spanIDs := cachedSpanIDs.([]string)
		cachedSpans := make([]*tracerv1.Span, 0, len(spanIDs))
		misses := make([]string, 0)

		for _, spanID := range spanIDs {
			if cachedSpan, ok := s.cache.Get("span:" + spanID); ok {
				if protoSpan, ok := cachedSpan.(*tracerv1.Span); ok {
					cachedSpans = append(cachedSpans, protoSpan)
				}
			} else {
				misses = append(misses, spanID)
			}
		}

		if len(misses) == 0 {
			return &tracerv1.GetTraceResponse{Spans: cachedSpans}, nil
		}
	}

	spanList := models.NewspanList(ctx, s.db)
	spanList.Where(spanList.IsTraceIDEqual(traceID))
	if err := spanList.List(); err != nil {
		if errors.Is(err, client.NotFoundError) {
			return &tracerv1.GetTraceResponse{Spans: []*tracerv1.Span{}}, nil
		}
		return nil, fmt.Errorf("failed to query spans: %w", err)
	}

	spans = make([]*tracerv1.Span, 0, len(spanList.Items))
	for _, spanModel := range spanList.Items {
		protoSpan := &tracerv1.Span{
			TraceId:    spanModel.GetTraceID(),
			SpanId:     spanModel.GetSpanID(),
			Operation:  spanModel.GetOperation(),
			Name:       derefStrDefault(spanModel.GetName(), spanModel.GetOperation()),
			Type:       protoSpanType(spanModel.GetSpanType()),
			StartTime:  timestamppb.New(spanModel.GetStartTime()),
			DurationNs: int64(spanModel.GetDurationNs()),
		}

		if parentSpanID := spanModel.GetParentSpanID(); parentSpanID != nil {
			protoSpan.ParentSpanId = *parentSpanID
		}

		if tags := spanModel.GetTags(); len(tags) > 0 {
			protoTags := make(map[string]string, len(tags))
			for k, v := range tags {
				protoTags[k] = fmt.Sprintf("%v", v)
			}
			protoSpan.Tags = protoTags
		}

		if logs := spanModel.GetLogs(); len(logs) > 0 {
			protoLogs := make([]*tracerv1.LogEntry, 0)
			if entries, ok := logs["entries"].([]any); ok {
				for _, entry := range entries {
					if entryMap, ok := entry.(map[string]any); ok {
						logEntry := &tracerv1.LogEntry{}
						if msg, ok := entryMap["message"].(string); ok {
							logEntry.Message = msg
						}
						if tsStr, ok := entryMap["timestamp"].(string); ok {
							if ts, err := time.Parse(time.RFC3339Nano, tsStr); err == nil {
								logEntry.Timestamp = timestamppb.New(ts)
							}
						}
						if fields, ok := entryMap["fields"].(map[string]any); ok {
							logEntry.Fields = make(map[string]string, len(fields))
							for k, v := range fields {
								logEntry.Fields[k] = fmt.Sprintf("%v", v)
							}
						}
						protoLogs = append(protoLogs, logEntry)
					}
				}
			}
			protoSpan.Logs = protoLogs
		}

		if extra := spanModel.GetExtra(); len(extra) > 0 {
			if raw, ok := extra["raw"].(string); ok {
				protoSpan.Extra = raw
			} else {
				if bytes, err := json.Marshal(extra); err == nil {
					protoSpan.Extra = string(bytes)
				}
			}
		}

		spans = append(spans, protoSpan)
	}

	return &tracerv1.GetTraceResponse{Spans: spans}, nil
}

func (s *QueryService) ListTraces(ctx context.Context, req *tracerv1.ListTracesRequest) (*tracerv1.ListTracesResponse, error) {
	spanList := models.NewspanList(ctx, s.db)

	if req.ServiceName != "" {
		processList := models.NewprocessList(ctx, s.db)
		processList.Where(processList.IsServiceNameEqual(req.ServiceName))
		if err := processList.List(); err != nil {
			if !errors.Is(err, client.NotFoundError) {
				return nil, fmt.Errorf("failed to find process: %w", err)
			}
		}
		if len(processList.Items) > 0 {
			spanList.Where(spanList.IsProcessIDEqual(processList.Items[0].GetID()))
		}
	}

	if req.StartTime != nil {
		spanList.Where(spanList.StartTimeGreaterThan(req.StartTime.AsTime()))
	}

	if req.EndTime != nil {
		spanList.Where(spanList.StartTimeLowerThan(req.EndTime.AsTime()))
	}

	if req.OperationName != "" {
		spanList.Where(spanList.IsOperationEqual(req.OperationName))
	}

	pageSize := int(req.PageSize)
	if pageSize <= 0 {
		pageSize = 100
	}
	if pageSize > 1000 {
		pageSize = 1000
	}

	offset := decodePageToken(req.PageToken)
	spanList.Paging(offset, pageSize)
	spanList.OrderDesc("start_time")

	if err := spanList.List(); err != nil {
		if errors.Is(err, client.NotFoundError) {
			return &tracerv1.ListTracesResponse{}, nil
		}
		return nil, fmt.Errorf("failed to list spans: %w", err)
	}

	traceIDSet := make(map[string]bool)
	for _, span := range spanList.Items {
		traceIDSet[span.GetTraceID()] = true
	}

	traceIDs := make([]string, 0, len(traceIDSet))
	for traceID := range traceIDSet {
		traceIDs = append(traceIDs, traceID)
	}

	var nextPageToken string
	if len(spanList.Items) == pageSize {
		nextPageToken = encodePageToken(offset + pageSize)
	}

	return &tracerv1.ListTracesResponse{
		TraceIds:      traceIDs,
		NextPageToken: nextPageToken,
	}, nil
}

func (s *QueryService) GetSpan(ctx context.Context, req *tracerv1.GetSpanRequest) (*tracerv1.GetSpanResponse, error) {
	spanID := req.SpanId

	if cachedSpan, ok := s.cache.Get("span:" + spanID); ok {
		if protoSpan, ok := cachedSpan.(*tracerv1.Span); ok {
			var protoProcess *tracerv1.Process
			if cachedProcess, ok := s.cache.Get("process:" + protoSpan.SpanId); ok {
				if proc, ok := cachedProcess.(*tracerv1.Process); ok {
					protoProcess = proc
				}
			}
			return &tracerv1.GetSpanResponse{
				Span:    protoSpan,
				Process: protoProcess,
			}, nil
		}
	}

	span := models.Newspan(ctx, s.db)
	span.Where(span.IsSpanIDEqual(spanID))
	if err := span.Get(); err != nil {
		if errors.Is(err, client.NotFoundError) {
			return nil, fmt.Errorf("span not found")
		}
		return nil, fmt.Errorf("failed to get span: %w", err)
	}

	protoSpan := &tracerv1.Span{
		TraceId:    span.GetTraceID(),
		SpanId:     span.GetSpanID(),
		Operation:  span.GetOperation(),
		Name:       derefStrDefault(span.GetName(), span.GetOperation()),
		Type:       protoSpanType(span.GetSpanType()),
		StartTime:  timestamppb.New(span.GetStartTime()),
		DurationNs: int64(span.GetDurationNs()),
	}

	if parentSpanID := span.GetParentSpanID(); parentSpanID != nil {
		protoSpan.ParentSpanId = *parentSpanID
	}

	if tags := span.GetTags(); len(tags) > 0 {
		protoTags := make(map[string]string, len(tags))
		for k, v := range tags {
			protoTags[k] = fmt.Sprintf("%v", v)
		}
		protoSpan.Tags = protoTags
	}

	if logs := span.GetLogs(); len(logs) > 0 {
		protoLogs := make([]*tracerv1.LogEntry, 0)
		if entries, ok := logs["entries"].([]any); ok {
			for _, entry := range entries {
				if entryMap, ok := entry.(map[string]any); ok {
					logEntry := &tracerv1.LogEntry{}
					if msg, ok := entryMap["message"].(string); ok {
						logEntry.Message = msg
					}
					if tsStr, ok := entryMap["timestamp"].(string); ok {
						if ts, err := time.Parse(time.RFC3339Nano, tsStr); err == nil {
							logEntry.Timestamp = timestamppb.New(ts)
						}
					}
					if fields, ok := entryMap["fields"].(map[string]any); ok {
						logEntry.Fields = make(map[string]string, len(fields))
						for k, v := range fields {
							logEntry.Fields[k] = fmt.Sprintf("%v", v)
						}
					}
					protoLogs = append(protoLogs, logEntry)
				}
			}
		}
		protoSpan.Logs = protoLogs
	}

	if extra := span.GetExtra(); len(extra) > 0 {
		if raw, ok := extra["raw"].(string); ok {
			protoSpan.Extra = raw
		} else {
			if bytes, err := json.Marshal(extra); err == nil {
				protoSpan.Extra = string(bytes)
			}
		}
	}

	var protoProcess *tracerv1.Process
	processID := span.GetProcessID()
	if processID != uuid.Nil {
		if cachedProcess, ok := s.cache.Get("process:" + processID.String()); ok {
			if proc, ok := cachedProcess.(*tracerv1.Process); ok {
				protoProcess = proc
			}
		} else {
			process := models.Newprocess(ctx, s.db)
			process.Where(process.IsIDEqual(processID))
			if err := process.Get(); err == nil {
				protoProcess = &tracerv1.Process{
					Id:          process.GetID().String(),
					ServiceName: process.GetServiceName(),
					Host:        process.GetHost(),
				}

				if tags := process.GetTags(); len(tags) > 0 {
					protoTags := make(map[string]string, len(tags))
					for k, v := range tags {
						protoTags[k] = fmt.Sprintf("%v", v)
					}
					protoProcess.Tags = protoTags
				}

				s.cache.Set("process:"+processID.String(), protoProcess)
			}
		}
	}

	return &tracerv1.GetSpanResponse{
		Span:    protoSpan,
		Process: protoProcess,
	}, nil
}

func (s *QueryService) ListProcesses(ctx context.Context, req *tracerv1.ListProcessesRequest) (*tracerv1.ListProcessesResponse, error) {
	processList := models.NewprocessList(ctx, s.db)

	pageSize := int(req.PageSize)
	if pageSize <= 0 {
		pageSize = 100
	}
	if pageSize > 1000 {
		pageSize = 1000
	}

	offset := decodePageToken(req.PageToken)
	processList.Paging(offset, pageSize)
	processList.OrderDesc("created_at")

	if err := processList.List(); err != nil {
		if errors.Is(err, client.NotFoundError) {
			return &tracerv1.ListProcessesResponse{}, nil
		}
		return nil, fmt.Errorf("failed to list processes: %w", err)
	}

	protoProcesses := make([]*tracerv1.Process, 0, len(processList.Items))
	for _, processModel := range processList.Items {
		protoProcess := &tracerv1.Process{
			Id:          processModel.GetID().String(),
			ServiceName: processModel.GetServiceName(),
			Host:        processModel.GetHost(),
		}

		if tags := processModel.GetTags(); len(tags) > 0 {
			protoTags := make(map[string]string, len(tags))
			for k, v := range tags {
				protoTags[k] = fmt.Sprintf("%v", v)
			}
			protoProcess.Tags = protoTags
		}

		protoProcesses = append(protoProcesses, protoProcess)
	}

	var nextPageToken string
	if len(processList.Items) == pageSize {
		nextPageToken = encodePageToken(offset + pageSize)
	}

	return &tracerv1.ListProcessesResponse{
		Processes:     protoProcesses,
		NextPageToken: nextPageToken,
	}, nil
}

func (s *QueryService) GetProcess(ctx context.Context, req *tracerv1.GetProcessRequest) (*tracerv1.GetProcessResponse, error) {
	processID := req.ProcessId

	if cachedProcess, ok := s.cache.Get("process:" + processID); ok {
		if protoProcess, ok := cachedProcess.(*tracerv1.Process); ok {
			return &tracerv1.GetProcessResponse{Process: protoProcess}, nil
		}
	}

	parsedUUID, err := uuid.Parse(processID)
	if err != nil {
		return nil, fmt.Errorf("invalid process ID: %w", err)
	}

	process := models.Newprocess(ctx, s.db)
	process.Where(process.IsIDEqual(parsedUUID))
	if err := process.Get(); err != nil {
		if errors.Is(err, client.NotFoundError) {
			return nil, fmt.Errorf("process not found")
		}
		return nil, fmt.Errorf("failed to get process: %w", err)
	}

	protoProcess := &tracerv1.Process{
		Id:          process.GetID().String(),
		ServiceName: process.GetServiceName(),
		Host:        process.GetHost(),
	}

	if tags := process.GetTags(); len(tags) > 0 {
		protoTags := make(map[string]string, len(tags))
		for k, v := range tags {
			protoTags[k] = fmt.Sprintf("%v", v)
		}
		protoProcess.Tags = protoTags
	}

	return &tracerv1.GetProcessResponse{Process: protoProcess}, nil
}

func decodePageToken(token string) int {
	if token == "" {
		return 0
	}
	decoded, err := base64.StdEncoding.DecodeString(token)
	if err != nil {
		return 0
	}
	offset, err := strconv.Atoi(string(decoded))
	if err != nil {
		return 0
	}
	return offset
}

func encodePageToken(offset int) string {
	return base64.StdEncoding.EncodeToString([]byte(strconv.Itoa(offset)))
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

func protoSpanType(t models.SpanType) tracerv1.SpanType {
	switch t {
	case models.SpanTypeDatabase:
		return tracerv1.SpanType_SPAN_TYPE_DATABASE
	case models.SpanTypeInternalService:
		return tracerv1.SpanType_SPAN_TYPE_INTERNAL_SERVICE
	case models.SpanTypeMiddleware:
		return tracerv1.SpanType_SPAN_TYPE_MIDDLEWARE
	case models.SpanTypeExternalService:
		return tracerv1.SpanType_SPAN_TYPE_EXTERNAL_SERVICE
	default:
		return tracerv1.SpanType_SPAN_TYPE_INTERNAL
	}
}
