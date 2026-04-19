package convert

import (
	"github.com/MrSametBurgazoglu/tracer/gen/tracerv1"
	"github.com/MrSametBurgazoglu/tracer/models"
)

// SpanTypeToProto converts models.SpanType to tracerv1.SpanType
func SpanTypeToProto(t models.SpanType) tracerv1.SpanType {
	switch t {
	case models.SpanTypeDatabase:
		return tracerv1.SpanType_SPAN_TYPE_DATABASE
	case models.SpanTypeInternalService:
		return tracerv1.SpanType_SPAN_TYPE_INTERNAL_SERVICE
	case models.SpanTypeMiddleware:
		return tracerv1.SpanType_SPAN_TYPE_MIDDLEWARE
	case models.SpanTypeExternalService:
		return tracerv1.SpanType_SPAN_TYPE_EXTERNAL_SERVICE
	default:
		return tracerv1.SpanType_SPAN_TYPE_INTERNAL
	}
}

// ProtoSpanTypeToString converts tracerv1.SpanType to string representation
func ProtoSpanTypeToString(t tracerv1.SpanType) string {
	switch t {
	case tracerv1.SpanType_SPAN_TYPE_DATABASE:
		return "database"
	case tracerv1.SpanType_SPAN_TYPE_INTERNAL_SERVICE:
		return "internal-service"
	case tracerv1.SpanType_SPAN_TYPE_MIDDLEWARE:
		return "middleware"
	case tracerv1.SpanType_SPAN_TYPE_EXTERNAL_SERVICE:
		return "external-service"
	default:
		return "internal"
	}
}

// StringToProtoSpanType converts string to tracerv1.SpanType
func StringToProtoSpanType(s string) tracerv1.SpanType {
	switch s {
	case "database":
		return tracerv1.SpanType_SPAN_TYPE_DATABASE
	case "internal-service":
		return tracerv1.SpanType_SPAN_TYPE_INTERNAL_SERVICE
	case "middleware":
		return tracerv1.SpanType_SPAN_TYPE_MIDDLEWARE
	case "external-service":
		return tracerv1.SpanType_SPAN_TYPE_EXTERNAL_SERVICE
	default:
		return tracerv1.SpanType_SPAN_TYPE_INTERNAL
	}
}
