package models

import (
	"fmt"
)

type ListProcessesRequest struct {
	BaseRequest
	PageSize  int    `query:"page_size"`
	PageToken string `query:"page_token"`
}

func (r ListProcessesRequest) Validate() error {
	return validatePageSize(r.PageSize)
}

type Process struct {
	ID          string            `json:"id"`
	ServiceName string            `json:"service_name"`
	Name        string            `json:"name"`
	Host        string            `json:"host"`
	Type        string            `json:"type"`
	Tags        map[string]string `json:"tags"`
	Extra       string            `json:"extra,omitempty"`
	CreatedAt   string            `json:"created_at"`
}

type ListProcessesResponse struct {
	BaseResponse
	Processes     []Process `json:"processes"`
	NextPageToken string    `json:"next_page_token"`
}

type GetProcessRequest struct {
	BaseRequest
	ProcessID string `query:"process_id"`
}

func (r GetProcessRequest) Validate() error {
	if r.ProcessID == "" {
		return fmt.Errorf("process_id is required")
	}
	return nil
}

type GetProcessResponse struct {
	BaseResponse
	Process *Process `json:"process"`
}
