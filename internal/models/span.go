package models

import (
	"fmt"
)

type GetSpanRequest struct {
	BaseRequest
	SpanID string `query:"span_id"`
}

func (r GetSpanRequest) Validate() error {
	if r.SpanID == "" {
		return fmt.Errorf("span_id is required")
	}
	return nil
}

type GetSpanResponse struct {
	BaseResponse
	Span    *TraceSpan `json:"span"`
	Process *Process   `json:"process,omitempty"`
}

type ListSpansRequest struct {
	BaseRequest
	ServiceName string `query:"service_name"`
	Type        string `query:"type"`
	Operation   string `query:"operation"`
	SortBy      string `query:"sort_by"`
	SortOrder   string `query:"sort_order"`
	PageSize    int    `query:"page_size"`
	PageToken   string `query:"page_token"`
}

func (r ListSpansRequest) Validate() error {
	return validatePageSize(r.PageSize)
}

type ListSpansResponse struct {
	BaseResponse
	Spans         []TraceSpan `json:"spans"`
	NextPageToken string      `json:"next_page_token"`
}
