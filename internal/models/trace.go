package models

import (
	"fmt"
)

type ListTracesRequest struct {
	BaseRequest
	ServiceName  string `query:"service_name"`
	OperationName string `query:"operation_name"`
	Type          string `query:"type"`
	StartTime     string `query:"start_time"`
	EndTime       string `query:"end_time"`
	SortBy        string `query:"sort_by"`
	SortOrder     string `query:"sort_order"`
	PageSize      int    `query:"page_size"`
	PageToken     string `query:"page_token"`
}

func (r ListTracesRequest) Validate() error {
	return validatePageSize(r.PageSize)
}

type TraceSpan struct {
	TraceID      string                 `json:"trace_id"`
	SpanID       string                 `json:"span_id"`
	ParentSpanID string                 `json:"parent_span_id"`
	Operation    string                 `json:"operation"`
	Name         string                 `json:"name"`
	Type         string                 `json:"type"`
	StartTime    string                 `json:"start_time"`
	DurationNs   int64                  `json:"duration_ns"`
	Tags         map[string]string      `json:"tags"`
	Logs         []LogEntry             `json:"logs"`
	Extra        string                 `json:"extra"`
	Process      *Process               `json:"process,omitempty"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
}

type LogEntry struct {
	Message   string            `json:"message"`
	Timestamp string            `json:"timestamp"`
	Fields    map[string]string `json:"fields"`
}

type ListTracesResponse struct {
	BaseResponse
	Traces         []TraceDetail `json:"traces"`
	NextPageToken  string        `json:"next_page_token"`
}

type TraceDetail struct {
	TraceID string     `json:"trace_id"`
	Spans   []TraceSpan `json:"spans"`
}

type GetTraceRequest struct {
	BaseRequest
	TraceID string `query:"trace_id"`
}

func (r GetTraceRequest) Validate() error {
	if r.TraceID == "" {
		return fmt.Errorf("trace_id is required")
	}
	return nil
}

type GetTraceResponse struct {
	BaseResponse
	Spans []TraceSpan `json:"spans"`
}
