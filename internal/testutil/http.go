package testutil

import (
	"net/http/httptest"
	"testing"

	"github.com/MrSametBurgazoglu/tracer/internal/handler"
	"github.com/MrSametBurgazoglu/tracer/internal/service"
	"github.com/MrSametBurgazoglu/tracer/models"
)

func NewTestServer(t *testing.T, svc service.Service, db models.IDatabase) *httptest.Server {
	t.Helper()
	mux := handler.SetHandlers(svc, db)
	return httptest.NewServer(mux)
}
