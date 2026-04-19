package client

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()

	assert.NotNil(t, config)
	assert.Equal(t, "localhost:4317", config.ServerAddr)
	assert.Equal(t, ProcessTypeInternal, config.ProcessType)
	assert.Equal(t, 100, config.BatchSize)
	assert.Equal(t, 5*time.Second, config.FlushInterval)
	assert.Equal(t, 10000, config.MaxBufferSize)
	assert.NotNil(t, config.Tags)
	assert.Empty(t, config.Tags)
}

func TestNewEndpointConfig(t *testing.T) {
	config := NewEndpointConfig("user-service", "/api/users", "GET")

	require.NotNil(t, config)
	assert.Equal(t, ProcessTypeEndpoint, config.ProcessType)
	assert.Equal(t, "user-service", config.ServiceName)
	assert.Equal(t, "GET /api/users", config.Name)
	assert.Equal(t, "/api/users", config.Tags["endpoint.url"])
	assert.Equal(t, "GET", config.Tags["endpoint.method"])

	assert.Equal(t, "localhost:4317", config.ServerAddr)
	assert.Equal(t, 100, config.BatchSize)
	assert.Equal(t, 5*time.Second, config.FlushInterval)
	assert.Equal(t, 10000, config.MaxBufferSize)
}

func TestNewInternalConfig(t *testing.T) {
	config := NewInternalConfig("auth-service")

	require.NotNil(t, config)
	assert.Equal(t, ProcessTypeInternal, config.ProcessType)
	assert.Equal(t, "auth-service", config.ServiceName)
	assert.Equal(t, "auth-service", config.Name)

	assert.Equal(t, "localhost:4317", config.ServerAddr)
	assert.Equal(t, 100, config.BatchSize)
	assert.Equal(t, 5*time.Second, config.FlushInterval)
	assert.Equal(t, 10000, config.MaxBufferSize)
}

func TestConfigCustomization(t *testing.T) {
	config := DefaultConfig()

	config.ServerAddr = "custom:4317"
	config.APIKey = "test-api-key"
	config.ServiceName = "test-service"
	config.Name = "test-name"
	config.Host = "test-host"
	config.BatchSize = 50
	config.FlushInterval = 2 * time.Second
	config.MaxBufferSize = 5000
	config.Tags = map[string]string{
		"env":  "test",
		"team": "backend",
	}
	config.Extra = map[string]interface{}{
		"version": "1.0.0",
	}

	assert.Equal(t, "custom:4317", config.ServerAddr)
	assert.Equal(t, "test-api-key", config.APIKey)
	assert.Equal(t, "test-service", config.ServiceName)
	assert.Equal(t, "test-name", config.Name)
	assert.Equal(t, "test-host", config.Host)
	assert.Equal(t, 50, config.BatchSize)
	assert.Equal(t, 2*time.Second, config.FlushInterval)
	assert.Equal(t, 5000, config.MaxBufferSize)
	assert.Equal(t, "test", config.Tags["env"])
	assert.Equal(t, "backend", config.Tags["team"])
	assert.Equal(t, "1.0.0", config.Extra["version"])
}

func TestProcessTypes(t *testing.T) {
	assert.Equal(t, ProcessType("endpoint"), ProcessTypeEndpoint)
	assert.Equal(t, ProcessType("internal"), ProcessTypeInternal)
}
