# Client SDK - Getting Started

The Tracer Go client SDK provides a simple, builder-pattern API for creating and reporting spans to the Tracer server. This guide will help you get started with instrumenting your Go applications.

## Installation

```bash
go get github.com/MrSametBurgazoglu/tracer/client
```

## Quick Start

### 1. Create a Tracer Client

```go
package main

import (
    "log"
    "time"

    "github.com/MrSametBurgazoglu/tracer/client"
)

func main() {
    // Create a tracer with endpoint configuration
    tracer, err := client.NewTracer(client.NewEndpointConfig(
        "my-service",              // Service name
        "http://localhost:8080",    // Server URL
        "GET",                      // HTTP method
    ))
    if err != nil {
        log.Fatal(err)
    }
    defer tracer.Close()

    // Use the tracer to create spans
    // ... (see examples below)
}
```

### 2. Create Your First Span

```go
// Create a database span
db := tracer.StartDatabaseSpan("postgresql", "SELECT * FROM users")

// Simulate work
time.Sleep(20 * time.Millisecond)

// Set span-specific attributes
db.SetRowsAffected(42)

// Finish the span (reports it to the server)
db.Finish()
```

### 3. Complete Example

```go
package main

import (
    "log"
    "time"

    "github.com/MrSametBurgazoglu/tracer/client"
)

func main() {
    // Initialize tracer
    tracer, err := client.NewTracer(client.NewEndpointConfig(
        "user-service",
        "http://localhost:8080",
        "GET",
    ))
    if err != nil {
        log.Fatal(err)
    }
    defer tracer.Close()

    // Create a root span
    root := tracer.StartInternalServiceSpan("user-service", "GetUserProfile")
    time.Sleep(10 * time.Millisecond)

    // Create child spans
    db := tracer.StartChildDatabaseSpan(root, "postgresql",
        "SELECT * FROM users WHERE id = $1")
    time.Sleep(5 * time.Millisecond)
    db.SetRowsAffected(1)
    db.Finish()

    // Add logs to the root span
    root.AddLog("Processing complete", map[string]string{
        "user_id": "42",
        "status":  "success",
    })

    // Set metadata
    root.SetStatusCode(200)
    root.SetExtra(map[string]interface{}{
        "response_time_ms": 15,
        "cache_hit":        false,
    })

    // Finish the root span
    root.Finish()

    // Wait for async flush (in production, you'd manage this differently)
    time.Sleep(6 * time.Second)

    log.Println("Traces sent successfully!")
}
```

## Configuration Options

### Endpoint Configuration

Use `NewEndpointConfig` for HTTP endpoints:

```go
tracer, err := client.NewTracer(client.NewEndpointConfig(
    "my-service",           // Service name
    "http://localhost:8080", // Server URL
    "GET",                  // HTTP method
))
```

### Internal Service Configuration

Use `NewInternalConfig` for internal services:

```go
tracer, err := client.NewTracer(client.NewInternalConfig(
    "background-worker",
))
```

### Custom Configuration

Create a custom configuration:

```go
config := &client.Config{
    ServerAddr:    "localhost:4317",      // gRPC address
    ServiceName:   "my-service",
    Name:         "custom-name",
    Host:         "localhost",
    ProcessType:  client.ProcessTypeEndpoint,
    BatchSize:    100,                    // Batch size
    FlushInterval: 5 * time.Second,      // Flush interval
    MaxBufferSize: 10000,                 // Max buffer size
    APIKey:       "your-api-key",        // Optional API key
    Tags: map[string]string{
        "version": "1.0.0",
        "env":     "production",
    },
    Extra: map[string]interface{}{
        "custom_field": "value",
    },
}

tracer, err := client.NewTracer(config)
```

## Working with Spans

### Span Lifecycle

Spans follow a simple lifecycle:

1. **Create** — Use a `Start*Span` method
2. **Configure** — Set attributes, tags, and logs
3. **Finish** — Call `Finish()` to report the span

```go
// Create
span := tracer.StartDatabaseSpan("postgresql", "SELECT * FROM users")

// Configure
span.SetRowsAffected(42)
span.SetTag("db.statement", "SELECT * FROM users")
span.AddLog("Query executed", map[string]string{"rows": "42"})

// Finish
span.Finish()
```

### Trace ID

Each tracer instance has a unique trace ID that is shared by all spans created from it:

```go
traceID := tracer.TraceID()
fmt.Println("Trace ID:", traceID)
```

### Span Context

Access span metadata:

```go
fmt.Println("Span ID:", span.SpanID())
fmt.Println("Parent Span ID:", span.ParentSpanID())
fmt.Println("Operation:", span.Operation())
fmt.Println("Type:", span.Type())
fmt.Println("Tags:", span.Tags())
```

## Best Practices

### 1. Use Deferred Finishing

Always ensure spans are finished, even on errors:

```go
span := tracer.StartDatabaseSpan("postgresql", "SELECT * FROM users")
defer span.Finish()

// Do work
if err := doQuery(); err != nil {
    span.AddLog("Query failed", map[string]string{"error": err.Error()})
    return err
}
span.SetRowsAffected(42)
```

### 2. Create Child Spans

Use child spans to show hierarchical relationships:

```go
parent := tracer.StartInternalServiceSpan("user-service", "ProcessRequest")

// Child span
db := tracer.StartChildDatabaseSpan(parent, "postgresql", "SELECT * FROM users")
db.SetRowsAffected(42)
db.Finish()

parent.Finish()
```

### 3. Add Relevant Metadata

Add meaningful tags and logs to your spans:

```go
span := tracer.StartDatabaseSpan("postgresql", "SELECT * FROM users")

// Tags for indexing and filtering
span.SetTag("db.system", "postgresql")
span.SetTag("db.name", "mydb")
span.SetTag("db.user", "appuser")

// Logs for debugging
span.AddLog("Query started", map[string]string{
    "timestamp": time.Now().Format(time.RFC3339),
})

span.Finish()
```

### 4. Handle Errors

Add error information to spans:

```go
span := tracer.StartExternalServiceSpan("api-service", "https://api.example.com/users")

if err := callAPI(); err != nil {
    span.SetStatusCode(500)
    span.AddLog("API call failed", map[string]string{
        "error": err.Error(),
        "url":   "https://api.example.com/users",
    })
} else {
    span.SetStatusCode(200)
}

span.Finish()
```

### 5. Batch Requests

The client SDK automatically batches spans for efficiency. Configure batch size based on your needs:

```go
config := &client.Config{
    ServerAddr:    "localhost:4317",
    ServiceName:   "my-service",
    BatchSize:     100,      // Send batches of 100 spans
    FlushInterval: 5 * time.Second,  // Flush every 5 seconds
}
```

## Integration Examples

### HTTP Server

```go
func handler(w http.ResponseWriter, r *http.Request) {
    span := tracer.StartMiddlewareSpan("auth-middleware")
    defer span.Finish()

    // Middleware logic
    if !authenticate(r) {
        span.SetTag("auth.success", "false")
        http.Error(w, "Unauthorized", 401)
        return
    }

    span.SetTag("auth.success", "true")
    // Continue handling request
}
```

### Database Query

```go
func getUser(id int) (*User, error) {
    span := tracer.StartDatabaseSpan("postgresql", "SELECT * FROM users WHERE id = $1")
    defer span.Finish()

    user, err := db.Query("SELECT * FROM users WHERE id = ?", id)
    if err != nil {
        span.AddLog("Query failed", map[string]string{"error": err.Error()})
        return nil, err
    }

    span.SetRowsAffected(1)
    return user, nil
}
```

### External API Call

```go
func callExternalAPI(url string) ([]byte, error) {
    span := tracer.StartExternalServiceSpan("external-api", url)
    defer span.Finish()

    resp, err := http.Get(url)
    if err != nil {
        span.SetStatusCode(500)
        span.AddLog("Request failed", map[string]string{"error": err.Error()})
        return nil, err
    }
    defer resp.Body.Close()

    span.SetStatusCode(resp.StatusCode)
    span.SetMethod("GET")

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        span.AddLog("Read failed", map[string]string{"error": err.Error()})
        return nil, err
    }

    return body, nil
}
```

## Next Steps

- Learn about different [span types](spans.md)
- Explore [configuration options](configuration.md)
- View [complete examples](https://github.com/MrSametBurgazoglu/tracer/tree/main/examples)
