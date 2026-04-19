package models

import (
	"fmt"
)

type BaseRequest struct{}

func (r BaseRequest) Validate() error {
	return nil
}

type BaseResponse struct {
	StatusCode int `json:"-"`
}

func (r BaseResponse) GetStatusCode() int {
	return r.StatusCode
}

func validatePageSize(pageSize int) error {
	if pageSize != 0 && (pageSize < 1 || pageSize > 1000) {
		return fmt.Errorf("page_size must be between 1 and 1000, got %d", pageSize)
	}
	return nil
}
