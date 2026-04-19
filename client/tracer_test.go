package client

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTracerCreation(t *testing.T) {
	config := DefaultConfig()
	config.ServiceName = "test-service"
	config.Name = "test-name"

	tracer, err := NewTracer(config)

	if err != nil {
		t.Skip("Skipping tracer test: gRPC server not available")
		return
	}

	require.NotNil(t, tracer)
	require.NotNil(t, tracer.config)
	require.NotNil(t, tracer.reporter)
	assert.NotEmpty(t, tracer.traceID)
	assert.Equal(t, config, tracer.config)

	err = tracer.Close()
	assert.NoError(t, err)
}

func TestTracerClose(t *testing.T) {
	config := DefaultConfig()
	config.ServiceName = "test-service"

	tracer, err := NewTracer(config)
	if err != nil {
		t.Skip("Skipping tracer test: gRPC server not available")
		return
	}

	require.NotNil(t, tracer)

	err = tracer.Close()
	assert.NoError(t, err)
}

func TestTracerTraceID(t *testing.T) {
	config := DefaultConfig()
	config.ServiceName = "test-service"

	tracer, err := NewTracer(config)
	if err != nil {
		t.Skip("Skipping tracer test: gRPC server not available")
		return
	}

	require.NotNil(t, tracer)
	traceID := tracer.TraceID()

	assert.NotEmpty(t, traceID)

	traceID2 := tracer.TraceID()
	assert.Equal(t, traceID, traceID2)

	tracer.Close()
}

func TestTracerStartDatabaseSpan(t *testing.T) {
	config := DefaultConfig()
	config.ServiceName = "test-service"

	tracer, err := NewTracer(config)
	if err != nil {
		t.Skip("Skipping tracer test: gRPC server not available")
		return
	}

	require.NotNil(t, tracer)

	span := tracer.StartDatabaseSpan("postgresql", "SELECT * FROM users")
	require.NotNil(t, span)
	assert.Equal(t, tracer.TraceID(), span.TraceID())
	assert.Equal(t, "SELECT * FROM users", span.Operation())
	assert.Equal(t, SpanTypeDatabase, span.Type())
	assert.Equal(t, "postgresql", span.Tags()["db.system"])

	span.Finish()
	tracer.Close()
}

func TestTracerStartChildDatabaseSpan(t *testing.T) {
	config := DefaultConfig()
	config.ServiceName = "test-service"

	tracer, err := NewTracer(config)
	if err != nil {
		t.Skip("Skipping tracer test: gRPC server not available")
		return
	}

	require.NotNil(t, tracer)

	parent := tracer.StartDatabaseSpan("postgresql", "SELECT * FROM users")
	require.NotNil(t, parent)

	child := tracer.StartChildDatabaseSpan(parent, "postgresql", "SELECT * FROM orders")
	require.NotNil(t, child)
	assert.Equal(t, tracer.TraceID(), child.TraceID())
	assert.Equal(t, parent.SpanID(), child.ParentSpanID())
	assert.NotEqual(t, parent.SpanID(), child.SpanID())
	assert.Equal(t, "SELECT * FROM orders", child.Operation())
	assert.Equal(t, SpanTypeDatabase, child.Type())
	assert.Equal(t, "postgresql", child.Tags()["db.system"])

	child.Finish()
	parent.Finish()
	tracer.Close()
}

func TestTracerStartInternalServiceSpan(t *testing.T) {
	config := DefaultConfig()
	config.ServiceName = "test-service"

	tracer, err := NewTracer(config)
	if err != nil {
		t.Skip("Skipping tracer test: gRPC server not available")
		return
	}

	require.NotNil(t, tracer)

	span := tracer.StartInternalServiceSpan("user-service", "GetUserProfile")
	require.NotNil(t, span)
	assert.Equal(t, tracer.TraceID(), span.TraceID())
	assert.Equal(t, "GetUserProfile", span.Operation())
	assert.Equal(t, SpanTypeInternalService, span.Type())
	assert.Equal(t, "user-service", span.Tags()["service.name"])

	span.Finish()
	tracer.Close()
}

func TestTracerStartChildInternalServiceSpan(t *testing.T) {
	config := DefaultConfig()
	config.ServiceName = "test-service"

	tracer, err := NewTracer(config)
	if err != nil {
		t.Skip("Skipping tracer test: gRPC server not available")
		return
	}

	require.NotNil(t, tracer)

	parent := tracer.StartInternalServiceSpan("user-service", "GetUserProfile")
	require.NotNil(t, parent)

	child := tracer.StartChildInternalServiceSpan(parent, "database-service", "QueryUser")
	require.NotNil(t, child)
	assert.Equal(t, tracer.TraceID(), child.TraceID())
	assert.Equal(t, parent.SpanID(), child.ParentSpanID())
	assert.NotEqual(t, parent.SpanID(), child.SpanID())
	assert.Equal(t, "QueryUser", child.Operation())
	assert.Equal(t, SpanTypeInternalService, child.Type())
	assert.Equal(t, "database-service", child.Tags()["service.name"])

	child.Finish()
	parent.Finish()
	tracer.Close()
}

func TestTracerStartMiddlewareSpan(t *testing.T) {
	config := DefaultConfig()
	config.ServiceName = "test-service"

	tracer, err := NewTracer(config)
	if err != nil {
		t.Skip("Skipping tracer test: gRPC server not available")
		return
	}

	require.NotNil(t, tracer)

	span := tracer.StartMiddlewareSpan("auth-middleware")
	require.NotNil(t, span)
	assert.Equal(t, tracer.TraceID(), span.TraceID())
	assert.Equal(t, "auth-middleware", span.Operation())
	assert.Equal(t, SpanTypeMiddleware, span.Type())

	span.Finish()
	tracer.Close()
}

func TestTracerStartChildMiddlewareSpan(t *testing.T) {
	config := DefaultConfig()
	config.ServiceName = "test-service"

	tracer, err := NewTracer(config)
	if err != nil {
		t.Skip("Skipping tracer test: gRPC server not available")
		return
	}

	require.NotNil(t, tracer)

	parent := tracer.StartMiddlewareSpan("auth-middleware")
	require.NotNil(t, parent)

	child := tracer.StartChildMiddlewareSpan(parent, "rate-limit-middleware")
	require.NotNil(t, child)
	assert.Equal(t, tracer.TraceID(), child.TraceID())
	assert.Equal(t, parent.SpanID(), child.ParentSpanID())
	assert.NotEqual(t, parent.SpanID(), child.SpanID())
	assert.Equal(t, "rate-limit-middleware", child.Operation())
	assert.Equal(t, SpanTypeMiddleware, child.Type())

	child.Finish()
	parent.Finish()
	tracer.Close()
}

func TestTracerStartExternalServiceSpan(t *testing.T) {
	config := DefaultConfig()
	config.ServiceName = "test-service"

	tracer, err := NewTracer(config)
	if err != nil {
		t.Skip("Skipping tracer test: gRPC server not available")
		return
	}

	require.NotNil(t, tracer)

	span := tracer.StartExternalServiceSpan("avatar-service", "https://avatars.example.com/user/42")
	require.NotNil(t, span)
	assert.Equal(t, tracer.TraceID(), span.TraceID())
	assert.Equal(t, "https://avatars.example.com/user/42", span.Operation())
	assert.Equal(t, SpanTypeExternalService, span.Type())
	assert.Equal(t, "avatar-service", span.Tags()["external.service"])
	assert.Equal(t, "https://avatars.example.com/user/42", span.Tags()["external.url"])

	span.Finish()
	tracer.Close()
}

func TestTracerStartChildExternalServiceSpan(t *testing.T) {
	config := DefaultConfig()
	config.ServiceName = "test-service"

	tracer, err := NewTracer(config)
	if err != nil {
		t.Skip("Skipping tracer test: gRPC server not available")
		return
	}

	require.NotNil(t, tracer)

	parent := tracer.StartExternalServiceSpan("user-service", "https://api.example.com/users/42")
	require.NotNil(t, parent)

	child := tracer.StartChildExternalServiceSpan(parent, "avatar-service", "https://avatars.example.com/user/42")
	require.NotNil(t, child)
	assert.Equal(t, tracer.TraceID(), child.TraceID())
	assert.Equal(t, parent.SpanID(), child.ParentSpanID())
	assert.NotEqual(t, parent.SpanID(), child.SpanID())
	assert.Equal(t, "https://avatars.example.com/user/42", child.Operation())
	assert.Equal(t, SpanTypeExternalService, child.Type())
	assert.Equal(t, "avatar-service", child.Tags()["external.service"])
	assert.Equal(t, "https://avatars.example.com/user/42", child.Tags()["external.url"])

	child.Finish()
	parent.Finish()
	tracer.Close()
}

func TestTracerWithEndpointConfig(t *testing.T) {
	config := NewEndpointConfig("user-service", "/api/users", "GET")

	tracer, err := NewTracer(config)
	if err != nil {
		t.Skip("Skipping tracer test: gRPC server not available")
		return
	}

	require.NotNil(t, tracer)
	assert.Equal(t, config, tracer.config)

	span := tracer.StartInternalServiceSpan("user-service", "GetUsers")
	require.NotNil(t, span)

	span.Finish()
	tracer.Close()
}

func TestTracerWithInternalConfig(t *testing.T) {
	config := NewInternalConfig("auth-service")

	tracer, err := NewTracer(config)
	if err != nil {
		t.Skip("Skipping tracer test: gRPC server not available")
		return
	}

	require.NotNil(t, tracer)
	assert.Equal(t, config, tracer.config)

	span := tracer.StartInternalServiceSpan("auth-service", "Authenticate")
	require.NotNil(t, span)

	span.Finish()
	tracer.Close()
}
