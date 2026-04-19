package service

import (
	"context"

	"github.com/MrSametBurgazoglu/tracer/internal/models"
	postgresStore "github.com/MrSametBurgazoglu/tracer/internal/store/postgres/store"
	"github.com/MrSametBurgazoglu/tracer/pkg/common"
	"github.com/MrSametBurgazoglu/tracer/pkg/paging"
	"github.com/google/uuid"
)

func (s *service) ListTraces(ctx context.Context, req *models.ListTracesRequest) (*models.ListTracesResponse, *common.ErrorResponse) {
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 50
	}
	if pageSize > 1000 {
		pageSize = 1000
	}

	offset := paging.DecodePageToken(req.PageToken)

	sortBy := req.SortBy
	if sortBy == "" {
		sortBy = "start_time"
	}

	sortOrder := req.SortOrder
	if sortOrder == "" {
		sortOrder = "desc"
	}

	traceIDs, err := s.store.ListTraceIDs(ctx, req.ServiceName, req.OperationName, req.Type, req.StartTime, req.EndTime, sortBy, sortOrder, pageSize, offset)
	if err != nil {
		return nil, common.NewInternalError("failed to list traces")
	}

	traces := make([]models.TraceDetail, 0, len(traceIDs))
	processCache := make(map[uuid.UUID]postgresStore.ProcessModel)
	for _, traceID := range traceIDs {
		spanModels, err := s.store.GetSpansByTraceID(ctx, traceID)
		if err != nil {
			continue
		}

		spans := make([]models.TraceSpan, 0, len(spanModels))
		for _, spanModel := range spanModels {
			processID := spanModel.GetProcessID()
			var processModel postgresStore.ProcessModel
			if processID != (uuid.UUID{}) {
				if cached, ok := processCache[processID]; ok {
					processModel = cached
				} else {
					processModel, _ = s.store.GetProcessByID(ctx, processID)
					if processModel != nil {
						processCache[processID] = processModel
					}
				}
			}
			spans = append(spans, convertSpanToDTO(spanModel, processModel))
		}

		traces = append(traces, models.TraceDetail{
			TraceID: traceID,
			Spans:   spans,
		})
	}

	var nextPageToken string
	if len(traceIDs) == pageSize {
		nextPageToken = paging.EncodePageToken(offset + pageSize)
	}

	return &models.ListTracesResponse{
		Traces:        traces,
		NextPageToken: nextPageToken,
	}, nil
}

func (s *service) GetTrace(ctx context.Context, req *models.GetTraceRequest) (*models.GetTraceResponse, *common.ErrorResponse) {
	cacheKey := "read:trace:" + req.TraceID
	if cached, ok := s.cache.Get(cacheKey); ok {
		if spans, ok := cached.([]models.TraceSpan); ok {
			return &models.GetTraceResponse{Spans: spans}, nil
		}
	}

	spanModels, err := s.store.GetSpansByTraceID(ctx, req.TraceID)
	if err != nil {
		return nil, common.NewInternalError("failed to get trace")
	}

	spans := make([]models.TraceSpan, 0, len(spanModels))
	processCache := make(map[uuid.UUID]postgresStore.ProcessModel)
	for _, spanModel := range spanModels {
		processID := spanModel.GetProcessID()
		var processModel postgresStore.ProcessModel
		if processID != (uuid.UUID{}) {
			if cached, ok := processCache[processID]; ok {
				processModel = cached
			} else {
				processModel, _ = s.store.GetProcessByID(ctx, processID)
				if processModel != nil {
					processCache[processID] = processModel
				}
			}
		}
		spans = append(spans, convertSpanToDTO(spanModel, processModel))
	}

	s.cache.Set(cacheKey, spans)

	return &models.GetTraceResponse{
		Spans: spans,
	}, nil
}
