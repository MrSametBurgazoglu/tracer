package testutil

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/MrSametBurgazoglu/tracer/internal/handler"
	"github.com/MrSametBurgazoglu/tracer/internal/service"
)

func NewTestServer(t *testing.T, svc service.Service, healthCheck func(context.Context) error) *httptest.Server {
	t.Helper()
	mux := handler.SetHandlers(svc, healthCheck)
	return httptest.NewServer(mux)
}
