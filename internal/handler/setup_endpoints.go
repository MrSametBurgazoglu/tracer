package handler

import (
	"encoding/json"
	"net/http"

	"github.com/MrSametBurgazoglu/tracer/internal/service"
	"github.com/MrSametBurgazoglu/tracer/models"
)

func SetHandlers(s service.Service, db models.IDatabase) *http.ServeMux {
	mux := http.NewServeMux()

	mux.Handle("GET /health", NewHealthHandler(db))
	mux.Handle("GET /api/traces", NewListTracesHandler(s))
	mux.Handle("GET /api/traces/{traceId}", NewGetTraceHandler(s))
	mux.Handle("GET /api/spans", NewListSpansHandler(s))
	mux.Handle("GET /api/spans/{spanId}", NewGetSpanHandler(s))
	mux.Handle("GET /api/processes", NewListProcessesHandler(s))
	mux.Handle("GET /api/processes/{processId}", NewGetProcessHandler(s))

	return mux
}

func NewHealthHandler(db models.IDatabase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := db.Ping(r.Context()); err != nil {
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
