package main

import (
	"context"

	"github.com/MrSametBurgazoglu/tracer/gen/tracerv1"
	"github.com/MrSametBurgazoglu/tracer/internal/service"
)

type IngestService struct {
	tracerv1.UnimplementedIngestServiceServer
	svc service.Service
}

func NewIngestService(svc service.Service) *IngestService {
	return &IngestService{svc: svc}
}

func (s *IngestService) ReportSpans(ctx context.Context, req *tracerv1.ReportSpansRequest) (*tracerv1.ReportSpansResponse, error) {
	accepted, err := s.svc.ReportSpans(ctx, req.Spans, req.Process)
	if err != nil {
		return nil, err
	}
	return &tracerv1.ReportSpansResponse{AcceptedCount: accepted}, nil
}

func (s *IngestService) RegisterProcess(ctx context.Context, req *tracerv1.RegisterProcessRequest) (*tracerv1.RegisterProcessResponse, error) {
	processID, err := s.svc.RegisterProcess(ctx, req.Process)
	if err != nil {
		return nil, err
	}
	return &tracerv1.RegisterProcessResponse{ProcessId: processID}, nil
}
