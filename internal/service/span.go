package service

import (
	"context"
	"errors"

	"github.com/MrSametBurgazoglu/tracer/internal/models"
	"github.com/MrSametBurgazoglu/tracer/pkg/common"
	"github.com/MrSametBurgazoglu/tracer/pkg/paging"
	postgresStore "github.com/MrSametBurgazoglu/tracer/internal/store/postgres/store"
	"github.com/MrSametBurgazoglu/enterprise/client"
	"github.com/google/uuid"
)

func (s *service) GetSpan(ctx context.Context, req *models.GetSpanRequest) (*models.GetSpanResponse, *common.ErrorResponse) {
	spanModel, err := s.store.GetSpanBySpanID(ctx, req.SpanID)
	if err != nil {
		if errors.Is(err, client.NotFoundError) {
			return nil, common.NewNotFound("span not found")
		}
		return nil, common.NewInternalError("failed to get span")
	}

	var processModel postgresStore.ProcessModel
	if processID := spanModel.GetProcessID(); processID != (uuid.UUID{}) {
		processModel, _ = s.store.GetProcessByID(ctx, processID)
	}

	span := convertSpanToDTO(spanModel, processModel)

	return &models.GetSpanResponse{
		Span: &span,
	}, nil
}

func (s *service) ListSpans(ctx context.Context, req *models.ListSpansRequest) (*models.ListSpansResponse, *common.ErrorResponse) {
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

	spanModels, err := s.store.ListSpans(ctx, req.ServiceName, req.Type, req.Operation, sortBy, sortOrder, pageSize, offset)
	if err != nil {
		return nil, common.NewInternalError("failed to list spans")
	}

	processCache := make(map[uuid.UUID]postgresStore.ProcessModel)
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

	var nextPageToken string
	if len(spanModels) == pageSize {
		nextPageToken = paging.EncodePageToken(offset + pageSize)
	}

	return &models.ListSpansResponse{
		Spans:         spans,
		NextPageToken: nextPageToken,
	}, nil
}
