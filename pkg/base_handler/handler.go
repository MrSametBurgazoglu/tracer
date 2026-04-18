package base_handler

import (
	"net/http"

	"github.com/iris-contrib/schema"
	"go.opentelemetry.io/otel/trace"
)

type BaseHandler struct {
	QueryDecoder *schema.Decoder
	Mux          *http.ServeMux
	Tracer       trace.Tracer
}

func NewBaseHandler(
	mux *http.ServeMux,
	tracer trace.Tracer,
) *BaseHandler {
	queryDecoder := schema.NewDecoder()
	queryDecoder.IgnoreUnknownKeys(true)
	queryDecoder.SetAliasTag("query")

	return &BaseHandler{
		QueryDecoder: queryDecoder,
		Mux:          mux,
		Tracer:       tracer,
	}
}
