package handler

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/MrSametBurgazoglu/tracer/internal/service"
)

func SetHandlers(s service.Service, healthCheck func(context.Context) error) *http.ServeMux {
	mux := http.NewServeMux()

	mux.Handle("GET /health", NewHealthHandler(healthCheck))
	mux.Handle("GET /api/traces", NewListTracesHandler(s))
	mux.Handle("GET /api/traces/{traceId}", NewGetTraceHandler(s))
	mux.Handle("GET /api/spans", NewListSpansHandler(s))
	mux.Handle("GET /api/spans/{spanId}", NewGetSpanHandler(s))
	mux.Handle("GET /api/processes", NewListProcessesHandler(s))
	mux.Handle("GET /api/processes/{processId}", NewGetProcessHandler(s))

	return mux
}

func NewHealthHandler(healthCheck func(context.Context) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := healthCheck(r.Context()); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]string{
				"status": "unhealthy",
				"error":  err.Error(),
			})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status": "ok",
		})
	}
}
