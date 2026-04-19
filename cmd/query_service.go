package main

import (
	"context"
	"errors"
	"time"

	"github.com/MrSametBurgazoglu/tracer/gen/tracerv1"
	"github.com/MrSametBurgazoglu/tracer/internal/models"
	"github.com/MrSametBurgazoglu/tracer/internal/service"
	"github.com/MrSametBurgazoglu/tracer/pkg/convert"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type QueryService struct {
	tracerv1.UnimplementedQueryServiceServer
	svc service.Service
}

func NewQueryService(svc service.Service) *QueryService {
	return &QueryService{svc: svc}
}

func (s *QueryService) GetTrace(ctx context.Context, req *tracerv1.GetTraceRequest) (*tracerv1.GetTraceResponse, error) {
	resp, errResp := s.svc.GetTrace(ctx, &models.GetTraceRequest{TraceID: req.TraceId})
	if errResp != nil {
		return nil, errors.New(errResp.ErrorMessage)
	}

	protoSpans := make([]*tracerv1.Span, 0, len(resp.Spans))
	for _, span := range resp.Spans {
		protoSpans = append(protoSpans, traceSpanToProto(span))
	}

	return &tracerv1.GetTraceResponse{Spans: protoSpans}, nil
}

func (s *QueryService) ListTraces(ctx context.Context, req *tracerv1.ListTracesRequest) (*tracerv1.ListTracesResponse, error) {
	var startTime, endTime string
	if req.StartTime != nil {
		startTime = req.StartTime.AsTime().Format(time.RFC3339)
	}
	if req.EndTime != nil {
		endTime = req.EndTime.AsTime().Format(time.RFC3339)
	}

	resp, errResp := s.svc.ListTraces(ctx, &models.ListTracesRequest{
		ServiceName:   req.ServiceName,
		OperationName: req.OperationName,
		StartTime:     startTime,
		EndTime:       endTime,
		PageSize:      int(req.PageSize),
		PageToken:     req.PageToken,
	})
	if errResp != nil {
		return nil, errors.New(errResp.ErrorMessage)
	}

	traceIDs := make([]string, 0, len(resp.Traces))
	for _, trace := range resp.Traces {
		traceIDs = append(traceIDs, trace.TraceID)
	}

	return &tracerv1.ListTracesResponse{
		TraceIds:      traceIDs,
		NextPageToken: resp.NextPageToken,
	}, nil
}

func (s *QueryService) GetSpan(ctx context.Context, req *tracerv1.GetSpanRequest) (*tracerv1.GetSpanResponse, error) {
	resp, errResp := s.svc.GetSpan(ctx, &models.GetSpanRequest{SpanID: req.SpanId})
	if errResp != nil {
		return nil, errors.New(errResp.ErrorMessage)
	}

	var protoProcess *tracerv1.Process
	if resp.Process != nil {
		protoProcess = processToProto(*resp.Process)
	}

	return &tracerv1.GetSpanResponse{
		Span:    traceSpanToProto(*resp.Span),
		Process: protoProcess,
	}, nil
}

func (s *QueryService) ListProcesses(ctx context.Context, req *tracerv1.ListProcessesRequest) (*tracerv1.ListProcessesResponse, error) {
	resp, errResp := s.svc.ListProcesses(ctx, &models.ListProcessesRequest{
		PageSize:  int(req.PageSize),
		PageToken: req.PageToken,
	})
	if errResp != nil {
		return nil, errors.New(errResp.ErrorMessage)
	}

	protoProcesses := make([]*tracerv1.Process, 0, len(resp.Processes))
	for _, process := range resp.Processes {
		protoProcesses = append(protoProcesses, processToProto(process))
	}

	return &tracerv1.ListProcessesResponse{
		Processes:     protoProcesses,
		NextPageToken: resp.NextPageToken,
	}, nil
}

func (s *QueryService) GetProcess(ctx context.Context, req *tracerv1.GetProcessRequest) (*tracerv1.GetProcessResponse, error) {
	resp, errResp := s.svc.GetProcess(ctx, &models.GetProcessRequest{ProcessID: req.ProcessId})
	if errResp != nil {
		return nil, errors.New(errResp.ErrorMessage)
	}

	return &tracerv1.GetProcessResponse{
		Process: processToProto(*resp.Process),
	}, nil
}

func traceSpanToProto(span models.TraceSpan) *tracerv1.Span {
	protoSpan := &tracerv1.Span{
		TraceId:    span.TraceID,
		SpanId:     span.SpanID,
		Operation:  span.Operation,
		Name:       span.Name,
		Type:       convert.StringToProtoSpanType(span.Type),
		DurationNs: span.DurationNs,
	}

	if span.ParentSpanID != "" {
		protoSpan.ParentSpanId = span.ParentSpanID
	}

	if t, err := time.Parse(time.RFC3339Nano, span.StartTime); err == nil {
		protoSpan.StartTime = timestamppb.New(t)
	}

	if len(span.Tags) > 0 {
		protoSpan.Tags = span.Tags
	}

	for _, log := range span.Logs {
		protoLog := &tracerv1.LogEntry{Message: log.Message}
		if log.Timestamp != "" {
			if t, err := time.Parse(time.RFC3339Nano, log.Timestamp); err == nil {
				protoLog.Timestamp = timestamppb.New(t)
			}
		}
		protoLog.Fields = log.Fields
		protoSpan.Logs = append(protoSpan.Logs, protoLog)
	}

	if span.Extra != "" {
		protoSpan.Extra = span.Extra
	}

	return protoSpan
}

func processToProto(p models.Process) *tracerv1.Process {
	protoProcess := &tracerv1.Process{
		Id:          p.ID,
		ServiceName: p.ServiceName,
		Host:        p.Host,
	}

	if len(p.Tags) > 0 {
		protoProcess.Tags = p.Tags
	}

	return protoProcess
}
