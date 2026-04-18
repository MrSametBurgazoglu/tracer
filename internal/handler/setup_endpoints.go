package handler

import (
	"net/http"

	"github.com/MrSametBurgazoglu/tracer/internal/service"
	"go.opentelemetry.io/otel/trace"
)

func SetHandlers(s service.Service, tracer trace.Tracer) *http.ServeMux {
	mux := http.NewServeMux()

	mux.Handle("GET /api/traces", NewListTracesHandler(s, tracer))
	mux.Handle("GET /api/traces/{traceId}", NewGetTraceHandler(s, tracer))
	mux.Handle("GET /api/spans", NewListSpansHandler(s, tracer))
	mux.Handle("GET /api/spans/{spanId}", NewGetSpanHandler(s, tracer))
	mux.Handle("GET /api/processes", NewListProcessesHandler(s, tracer))
	mux.Handle("GET /api/processes/{processId}", NewGetProcessHandler(s, tracer))

	return mux
}
