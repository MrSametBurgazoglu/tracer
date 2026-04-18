package common

import (
	"net/http"
)

type ErrorResponse struct {
	StatusCode   int
	ErrorCode    int
	ErrorMessage string
}

// NewBadRequest creates a 400 Bad Request error response
func NewBadRequest(msg string) *ErrorResponse {
	return &ErrorResponse{
		StatusCode:   http.StatusBadRequest,
		ErrorCode:    http.StatusBadRequest,
		ErrorMessage: msg,
	}
}

// NewUnauthorized creates a 401 Unauthorized error response
func NewUnauthorized(msg string) *ErrorResponse {
	return &ErrorResponse{
		StatusCode:   http.StatusUnauthorized,
		ErrorCode:    http.StatusUnauthorized,
		ErrorMessage: msg,
	}
}

// NewForbidden creates a 403 Forbidden error response
func NewForbidden(msg string) *ErrorResponse {
	return &ErrorResponse{
		StatusCode:   http.StatusForbidden,
		ErrorCode:    http.StatusForbidden,
		ErrorMessage: msg,
	}
}

// NewNotFound creates a 404 Not Found error response
func NewNotFound(msg string) *ErrorResponse {
	return &ErrorResponse{
		StatusCode:   http.StatusNotFound,
		ErrorCode:    http.StatusNotFound,
		ErrorMessage: msg,
	}
}

// NewInternalError creates a 500 Internal Server Error response
func NewInternalError(msg string) *ErrorResponse {
	return &ErrorResponse{
		StatusCode:   http.StatusInternalServerError,
		ErrorCode:    http.StatusInternalServerError,
		ErrorMessage: msg,
	}
}
