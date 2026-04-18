package handler

import (
	"net/http"

	"github.com/MrSametBurgazoglu/tracer/internal/models"
	"github.com/MrSametBurgazoglu/tracer/internal/service"
	"github.com/MrSametBurgazoglu/tracer/pkg/base_handler"
	"github.com/iris-contrib/schema"
	"go.opentelemetry.io/otel/trace"
)

func NewListProcessesHandler(s service.Service, tracer trace.Tracer) http.HandlerFunc {
	decoder := schema.NewDecoder()
	decoder.IgnoreUnknownKeys(true)
	decoder.SetAliasTag("query")

	return func(res http.ResponseWriter, req *http.Request) {
		input := &models.ListProcessesRequest{}
		_ = decoder.Decode(input, req.URL.Query())

		if validateErr := input.Validate(); validateErr != nil {
			base_handler.SetJSONResponse(res, http.StatusBadRequest, base_handler.BaseResponse{ErrorMsg: validateErr.Error()})
			return
		}

		response, errResponse := s.ListProcesses(req.Context(), input)
		if errResponse != nil {
			base_handler.SetJSONResponse(res, errResponse.StatusCode, base_handler.BaseResponse{ErrorMsg: errResponse.ErrorMessage})
			return
		}

		base_handler.SetJSONResponse(res, http.StatusOK, base_handler.BaseResponse{Data: response})
	}
}

func NewGetProcessHandler(s service.Service, tracer trace.Tracer) http.HandlerFunc {
	return func(res http.ResponseWriter, req *http.Request) {
		input := &models.GetProcessRequest{}
		input.ProcessID = req.PathValue("processId")

		if validateErr := input.Validate(); validateErr != nil {
			base_handler.SetJSONResponse(res, http.StatusBadRequest, base_handler.BaseResponse{ErrorMsg: validateErr.Error()})
			return
		}

		response, errResponse := s.GetProcess(req.Context(), input)
		if errResponse != nil {
			base_handler.SetJSONResponse(res, errResponse.StatusCode, base_handler.BaseResponse{ErrorMsg: errResponse.ErrorMessage})
			return
		}

		base_handler.SetJSONResponse(res, http.StatusOK, base_handler.BaseResponse{Data: response})
	}
}
