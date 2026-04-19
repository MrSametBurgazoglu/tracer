package handler

import (
	"net/http"

	"github.com/MrSametBurgazoglu/tracer/internal/service"
)

func SetHandlers(s service.Service) *http.ServeMux {
	mux := http.NewServeMux()

	mux.Handle("GET /api/traces", NewListTracesHandler(s))
	mux.Handle("GET /api/traces/{traceId}", NewGetTraceHandler(s))
	mux.Handle("GET /api/spans", NewListSpansHandler(s))
	mux.Handle("GET /api/spans/{spanId}", NewGetSpanHandler(s))
	mux.Handle("GET /api/processes", NewListProcessesHandler(s))
	mux.Handle("GET /api/processes/{processId}", NewGetProcessHandler(s))

	return mux
}
