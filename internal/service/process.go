package service

import (
	"context"
	"errors"

	"github.com/MrSametBurgazoglu/tracer/internal/models"
	"github.com/MrSametBurgazoglu/tracer/pkg/common"
	"github.com/MrSametBurgazoglu/tracer/pkg/paging"
	"github.com/MrSametBurgazoglu/enterprise/client"
	"github.com/google/uuid"
)

func (s *service) ListProcesses(ctx context.Context, req *models.ListProcessesRequest) (*models.ListProcessesResponse, *common.ErrorResponse) {
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 50
	}
	if pageSize > 1000 {
		pageSize = 1000
	}

	offset := paging.DecodePageToken(req.PageToken)

	processModels, err := s.store.ListProcesses(ctx, pageSize, offset)
	if err != nil {
		return nil, common.NewInternalError("failed to list processes")
	}

	processes := make([]models.Process, 0, len(processModels))
	for _, processModel := range processModels {
		processes = append(processes, *convertProcessToDTO(processModel))
	}

	var nextPageToken string
	if len(processModels) == pageSize {
		nextPageToken = paging.EncodePageToken(offset + pageSize)
	}

	return &models.ListProcessesResponse{
		Processes:     processes,
		NextPageToken: nextPageToken,
	}, nil
}

func (s *service) GetProcess(ctx context.Context, req *models.GetProcessRequest) (*models.GetProcessResponse, *common.ErrorResponse) {
	processID, err := uuid.Parse(req.ProcessID)
	if err != nil {
		return nil, common.NewBadRequest("invalid process ID")
	}

	cacheKey := "read:process:" + req.ProcessID
	if cached, ok := s.cache.Get(cacheKey); ok {
		if p, ok := cached.(*models.Process); ok {
			return &models.GetProcessResponse{Process: p}, nil
		}
	}

	processModel, err := s.store.GetProcessByID(ctx, processID)
	if err != nil {
		if errors.Is(err, client.NotFoundError) {
			return nil, common.NewNotFound("process not found")
		}
		return nil, common.NewInternalError("failed to get process")
	}

	process := convertProcessToDTO(processModel)

	s.cache.Set(cacheKey, process)

	return &models.GetProcessResponse{
		Process: process,
	}, nil
}
