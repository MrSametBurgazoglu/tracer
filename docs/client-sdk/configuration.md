# Client SDK - Configuration

The Tracer client SDK provides flexible configuration options to adapt to different deployment scenarios and use cases.

## Configuration Options

### Full Configuration

```go
config := &client.Config{
    // Connection
    ServerAddr:    "localhost:4317",      // gRPC server address

    // Service Identity
    ServiceName:   "my-service",          // Service name
    Name:          "My Service",          // Human-readable name
    Host:          "localhost",           // Hostname or IP
    ProcessType:   client.ProcessTypeEndpoint,  // Process type

    // Batching
    BatchSize:     100,                   // Batch size for span reporting
    FlushInterval: 5 * time.Second,      // Automatic flush interval
    MaxBufferSize: 10000,                 // Maximum buffer size

    // Authentication
    APIKey:        "your-api-key",       // Optional API key

    // Metadata
    Tags: map[string]string{
        "version": "1.0.0",
        "env":     "production",
    },

    // Custom Data
    Extra: map[string]interface{}{
        "deployment": "kubernetes",
        "region":     "us-east-1",
    },
}

tracer, err := client.NewTracer(config)
```

## Predefined Configurations

### Endpoint Configuration

Use `NewEndpointConfig` for HTTP endpoints or API handlers:

```go
config := client.NewEndpointConfig(
    "user-service",           // Service name
    "http://localhost:8080",  // Server URL
    "GET",                    // HTTP method
)

// This creates a config with:
// - ProcessType: ProcessTypeEndpoint
// - Name: "GET http://localhost:8080"
// - Tags: endpoint.url and endpoint.method
```

**Generated Tags:**

```go
{
    "endpoint.url": "http://localhost:8080",
    "endpoint.method": "GET"
}
```

### Internal Service Configuration

Use `NewInternalConfig` for background workers, cron jobs, or internal services:

```go
config := client.NewInternalConfig(
    "background-worker",  // Service name
)

// This creates a config with:
// - ProcessType: ProcessTypeInternal
// - Name: "background-worker"
// - ServerAddr: "localhost:4317" (default)
```

### Default Configuration

Use `DefaultConfig()` to get a base configuration:

```go
config := client.DefaultConfig()
// Then customize as needed
config.ServiceName = "my-service"
config.BatchSize = 50

tracer, err := client.NewTracer(config)
```

**Default Values:**

| Option | Default |
|--------|---------|
| `ServerAddr` | `localhost:4317` |
| `ProcessType` | `ProcessTypeInternal` |
| `BatchSize` | `100` |
| `FlushInterval` | `5 * time.Second` |
| `MaxBufferSize` | `10000` |

## Configuration Parameters

### Connection Settings

#### ServerAddr

The gRPC server address for reporting spans.

```go
config.ServerAddr = "localhost:4317"  // Default
config.ServerAddr = "tracer.example.com:4317"
config.ServerAddr = "10.0.0.1:4317"
```

**Format:** `host:port`

### Service Identity

#### ServiceName

The name of your service. This is used for filtering and grouping traces.

```go
config.ServiceName = "user-service"
config.ServiceName = "payment-processor"
config.ServiceName = "api-gateway"
```

#### Name

A human-readable name for the service or endpoint.

```go
config.Name = "User Service"
config.Name = "GET /api/users/{id}"
config.Name = "Background Worker"
```

#### Host

The hostname or IP address where the service is running.

```go
config.Host = "localhost"
config.Host = "api-server-1"
config.Host = "10.0.1.5"
config.Host, _ = os.Hostname()  // Use actual hostname
```

### Process Type

The type of process generating the spans.

#### ProcessTypeEndpoint

For HTTP endpoints, API handlers, or request-response services.

```go
config.ProcessType = client.ProcessTypeEndpoint
```

#### ProcessTypeInternal

For background workers, cron jobs, or internal services.

```go
config.ProcessType = client.ProcessTypeInternal
```

### Batching Settings

#### BatchSize

The number of spans to batch before sending to the server.

```go
config.BatchSize = 100   // Default
config.BatchSize = 50    // Send smaller batches
config.BatchSize = 500   // Send larger batches
```

**Trade-offs:**
- Smaller batches: Lower latency, more network overhead
- Larger batches: Higher latency, less network overhead

#### FlushInterval

The maximum time to wait before flushing pending spans.

```go
config.FlushInterval = 5 * time.Second   // Default
config.FlushInterval = 1 * time.Second   // More frequent flushes
config.FlushInterval = 30 * time.Second  // Less frequent flushes
```

#### MaxBufferSize

The maximum number of spans to buffer before dropping new spans.

```go
config.MaxBufferSize = 10000   // Default
config.MaxBufferSize = 1000    // Lower memory usage
config.MaxBufferSize = 100000  // Higher memory usage
```

**Behavior:** When the buffer is full, new spans are dropped until space is available.

### Authentication

#### APIKey

Optional API key for authenticating with the tracer server.

```go
config.APIKey = "your-api-key-here"
config.APIKey = os.Getenv("TRACER_API_KEY")
```

### Metadata

#### Tags

Key-value string pairs that are attached to all spans created by this tracer.

```go
config.Tags = map[string]string{
    "version": "1.0.0",
    "env":     "production",
    "region":  "us-east-1",
    "team":    "platform",
}
```

**Common Tags:**

| Tag | Description | Example |
|-----|-------------|---------|
| `version` | Service version | `1.0.0` |
| `env` | Environment | `production`, `staging`, `development` |
| `region` | Deployment region | `us-east-1`, `eu-west-1` |
| `team` | Owner team | `platform`, `product` |
| `language` | Programming language | `go`, `python`, `java` |
| `runtime` | Runtime version | `go1.25`, `node18` |

#### Extra

Arbitrary JSON data for custom metadata.

```go
config.Extra = map[string]interface{}{
    "deployment": "kubernetes",
    "namespace":  "production",
    "pod":        "my-service-abc123",
    "node":       "node-1",
    "git_commit": "abc123def456",
    "build_time": "2026-04-19T10:00:00Z",
}
```

## Environment-Based Configuration

Load configuration from environment variables:

```go
func loadConfigFromEnv() *client.Config {
    config := client.DefaultConfig()

    // Connection
    if addr := os.Getenv("TRACER_SERVER"); addr != "" {
        config.ServerAddr = addr
    }

    // Service identity
    config.ServiceName = os.Getenv("SERVICE_NAME")
    config.Name = os.Getenv("SERVICE_NAME")
    config.Host, _ = os.Hostname()

    // Process type
    if os.Getenv("PROCESS_TYPE") == "endpoint" {
        config.ProcessType = client.ProcessTypeEndpoint
    }

    // Batching
    if batchSize := os.Getenv("BATCH_SIZE"); batchSize != "" {
        if size, err := strconv.Atoi(batchSize); err == nil {
            config.BatchSize = size
        }
    }

    if flushInterval := os.Getenv("FLUSH_INTERVAL"); flushInterval != "" {
        if duration, err := time.ParseDuration(flushInterval); err == nil {
            config.FlushInterval = duration
        }
    }

    // Authentication
    config.APIKey = os.Getenv("TRACER_API_KEY")

    // Metadata
    config.Tags = map[string]string{
        "version": os.Getenv("SERVICE_VERSION"),
        "env":     os.Getenv("ENVIRONMENT"),
        "region":  os.Getenv("REGION"),
    }

    config.Extra = map[string]interface{}{
        "pod":       os.Getenv("POD_NAME"),
        "namespace": os.Getenv("NAMESPACE"),
    }

    return config
}

config := loadConfigFromEnv()
tracer, err := client.NewTracer(config)
```

## Configuration Examples

### Development Environment

```go
config := client.DefaultConfig()
config.ServiceName = "user-service"
config.Host, _ = os.Hostname()
config.BatchSize = 10  // Smaller batches for faster feedback
config.FlushInterval = 1 * time.Second
config.Tags = map[string]string{
    "env":     "development",
    "version": "dev-" + gitCommit(),
}
```

### Production Environment

```go
config := client.DefaultConfig()
config.ServerAddr = "tracer.production.example.com:4317"
config.ServiceName = "user-service"
config.Host, _ = os.Hostname()
config.ProcessType = client.ProcessTypeEndpoint
config.BatchSize = 100  // Larger batches for efficiency
config.FlushInterval = 5 * time.Second
config.APIKey = os.Getenv("TRACER_API_KEY")
config.Tags = map[string]string{
    "version": "1.0.0",
    "env":     "production",
    "region":  os.Getenv("REGION"),
}
config.Extra = map[string]interface{}{
    "deployment": "kubernetes",
    "namespace":  os.Getenv("NAMESPACE"),
    "pod":        os.Getenv("POD_NAME"),
    "git_commit": os.Getenv("GIT_COMMIT"),
}
```

### Background Worker

```go
config := client.NewInternalConfig("background-worker")
config.ServerAddr = "tracer.example.com:4317"
config.BatchSize = 200  // Larger batches for batch jobs
config.FlushInterval = 30 * time.Second  // Less frequent flushes
config.Tags = map[string]string{
    "type":    "worker",
    "queue":   "jobs",
    "version": "1.0.0",
}
```

### Kubernetes Deployment

```go
config := client.DefaultConfig()
config.ServerAddr = "tracer-service.tracing.svc.cluster.local:4317"
config.ServiceName = os.Getenv("SERVICE_NAME")
config.Host = os.Getenv("HOSTNAME")
config.ProcessType = client.ProcessTypeEndpoint
config.APIKey = os.Getenv("TRACER_API_KEY")
config.Tags = map[string]string{
    "version":    os.Getenv("VERSION"),
    "env":        os.Getenv("ENVIRONMENT"),
    "namespace":  os.Getenv("NAMESPACE"),
}
config.Extra = map[string]interface{}{
    "pod":       os.Getenv("POD_NAME"),
    "namespace":  os.Getenv("NAMESPACE"),
    "node":      os.Getenv("NODE_NAME"),
    "pod_ip":    os.Getenv("POD_IP"),
}
```

## Configuration Validation

The client validates configuration on initialization:

```go
config := &client.Config{
    ServiceName: "",  // Empty service name
}

tracer, err := client.NewTracer(config)
if err != nil {
    log.Fatalf("Invalid configuration: %v", err)
    // Error: service name is required
}
```

**Validations:**

- `ServiceName` must not be empty
- `ServerAddr` must be a valid `host:port` format
- `BatchSize` must be greater than 0
- `FlushInterval` must be greater than 0
- `MaxBufferSize` must be greater than `BatchSize`

## Configuration Best Practices

### 1. Use Environment Variables

```go
// Good: Configurable via environment
config.ServiceName = os.Getenv("SERVICE_NAME")
config.ServerAddr = os.Getenv("TRACER_SERVER")

// Avoid: Hardcoded values
config.ServiceName = "user-service"
config.ServerAddr = "localhost:4317"
```

### 2. Set Meaningful Tags

```go
// Good: Useful for filtering
config.Tags = map[string]string{
    "version": "1.0.0",
    "env":     "production",
    "team":    "platform",
}

// Avoid: Useless tags
config.Tags = map[string]string{
    "favorite_color": "blue",
    "lunch_choice":   "sandwich",
}
```

### 3. Adjust Batching for Your Use Case

```go
// Low-latency requirements
config.BatchSize = 10
config.FlushInterval = 1 * time.Second

// High-throughput requirements
config.BatchSize = 500
config.FlushInterval = 10 * time.Second
```

### 4. Use Appropriate Process Types

```go
// HTTP API
config.ProcessType = client.ProcessTypeEndpoint

// Background job
config.ProcessType = client.ProcessTypeInternal
```

### 5. Include Deployment Metadata

```go
config.Extra = map[string]interface{}{
    "git_commit":   os.Getenv("GIT_COMMIT"),
    "build_time":   os.Getenv("BUILD_TIME"),
    "deployment":   "kubernetes",
    "namespace":    os.Getenv("NAMESPACE"),
}
```

## Troubleshooting

### Spans Not Appearing

Check your configuration:

```go
fmt.Printf("ServerAddr: %s\n", config.ServerAddr)
fmt.Printf("ServiceName: %s\n", config.ServiceName)
fmt.Printf("BatchSize: %d\n", config.BatchSize)
fmt.Printf("FlushInterval: %v\n", config.FlushInterval)
```

### High Memory Usage

Reduce buffer sizes:

```go
config.MaxBufferSize = 1000  // Reduce from default 10000
config.BatchSize = 50       // Reduce from default 100
```

### Slow Spans Appearing

Reduce flush interval:

```go
config.FlushInterval = 1 * time.Second  // Reduce from default 5s
```
