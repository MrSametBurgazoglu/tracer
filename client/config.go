package client

import "time"

type ProcessType string

const (
	ProcessTypeEndpoint ProcessType = "endpoint"
	ProcessTypeInternal ProcessType = "internal"
)

type Config struct {
	ServerAddr    string
	APIKey        string
	ServiceName   string
	Name          string
	Host          string
	ProcessType   ProcessType
	BatchSize     int
	FlushInterval time.Duration
	MaxBufferSize int
	Tags          map[string]string
	Extra         map[string]interface{}
}

func DefaultConfig() *Config {
	return &Config{
		ServerAddr:    "localhost:4317",
		ProcessType:   ProcessTypeInternal,
		BatchSize:     100,
		FlushInterval: 5 * time.Second,
		MaxBufferSize: 10000,
		Tags:          make(map[string]string),
	}
}

func NewEndpointConfig(serviceName, url, method string) *Config {
	c := DefaultConfig()
	c.ProcessType = ProcessTypeEndpoint
	c.ServiceName = serviceName
	c.Name = method + " " + url
	c.Tags = map[string]string{
		"endpoint.url":    url,
		"endpoint.method": method,
	}
	return c
}

func NewInternalConfig(serviceName string) *Config {
	c := DefaultConfig()
	c.ProcessType = ProcessTypeInternal
	c.ServiceName = serviceName
	c.Name = serviceName
	return c
}
