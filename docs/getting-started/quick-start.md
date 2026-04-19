# Quick Start

Get up and running with Tracer in 5 minutes.

## What You'll Need

- Docker and Docker Compose
- 5 minutes of your time
- A terminal or command prompt

## Step 1: Start Tracer

Clone the repository and start all services:

```bash
# Clone the repository
git clone https://github.com/MrSametBurgazoglu/tracer.git
cd tracer

# Start all services
docker compose up -d
```

This starts:
- PostgreSQL (port 5432)
- Tracer Server (gRPC: 4317, HTTP: 8080)
- Web Dashboard (port 5173)

## Step 2: Verify It's Running

Check that all services are healthy:

```bash
docker compose ps
```

You should see all services as "Up" or "healthy".

Open your browser to `http://localhost:5173` to see the web dashboard.

## Step 3: Send Your First Traces

Tracer includes a Go client SDK for instrumenting your applications.

### Create a Simple Example

Create a file named `main.go`:

```go
package main

import (
    "log"
    "time"

    "github.com/MrSametBurgazoglu/tracer/client"
)

func main() {
    // Connect to the tracer server
    tracer, err := client.NewTracer(client.NewInternalConfig("my-service"))
    if err != nil {
        log.Fatal(err)
    }
    defer tracer.Close()

    // Create a database span
    db := tracer.StartDatabaseSpan("postgresql", "SELECT * FROM users")
    time.Sleep(10 * time.Millisecond)
    db.SetRowsAffected(42)
    db.Finish()

    // Create an internal service span
    service := tracer.StartInternalServiceSpan("user-service", "GetUserProfile")
    time.Sleep(5 * time.Millisecond)

    // Create a child database span
    childDB := tracer.StartChildDatabaseSpan(service, "postgresql",
        "SELECT profile FROM users WHERE id = $1")
    time.Sleep(3 * time.Millisecond)
    childDB.SetRowsAffected(1)
    childDB.Finish()

    // Create a child external service span
    childExt := tracer.StartChildExternalServiceSpan(service, "avatar-service",
        "https://avatars.example.com/user/42")
    time.Sleep(2 * time.Millisecond)
    childExt.SetMethod("GET")
    childExt.SetStatusCode(200)
    childExt.Finish()

    // Finish the service span
    service.SetStatusCode(200)
    service.AddLog("Processing complete", map[string]string{
        "user_id": "42",
        "status":  "success",
    })
    service.Finish()

    // Wait for async flush
    time.Sleep(6 * time.Second)

    log.Println("Traces sent successfully!")
}
```

### Initialize Go Module

```bash
go mod init my-example
go get github.com/MrSametBurgazoglu/tracer/client@latest
```

### Run the Example

```bash
go run main.go
```

## Step 4: View Your Traces

1. Open `http://localhost:5173` in your browser
2. You should see a list of traces
3. Click on a trace to view its spans
4. Click on a span to see its details

## Understanding What You Just Did

### What Are Traces?

A trace represents a single request or operation as it travels through your system. It consists of multiple spans that show each step of the operation.

### What Are Spans?

Spans are the building blocks of traces. Each span represents a unit of work, such as:

- A database query
- An HTTP request
- A function call
- A middleware operation

### Span Hierarchy

Spans can be nested to show parent-child relationships:

```
Trace: GetUserProfile
├── Span: GetUserProfile (parent)
│   ├── Span: Database Query (child)
│   └── Span: External API Call (child)
```

## Next Steps

### Instrument Your Application

Now that you've seen how Tracer works, instrument your own application:

```go
package main

import (
    "net/http"
    "time"

    "github.com/MrSametBurgazoglu/tracer/client"
)

var tracer *client.Tracer

func init() {
    var err error
    tracer, err = client.NewTracer(client.NewInternalConfig("my-api"))
    if err != nil {
        panic(err)
    }
}

func handler(w http.ResponseWriter, r *http.Request) {
    // Create a span for the request
    span := tracer.StartInternalServiceSpan("my-api", r.URL.Path)
    defer span.Finish()

    // Do work
    time.Sleep(10 * time.Millisecond)

    // Create a database span
    db := tracer.StartChildDatabaseSpan(span, "postgresql", "SELECT * FROM data")
    time.Sleep(5 * time.Millisecond)
    db.SetRowsAffected(10)
    db.Finish()

    w.Write([]byte("Hello, World!"))
    span.SetStatusCode(200)
}

func main() {
    defer tracer.Close()

    http.HandleFunc("/", handler)
    http.ListenAndServe(":8080", nil)
}
```

### Explore Different Span Types

Tracer supports multiple span types:

```go
// Database span
db := tracer.StartDatabaseSpan("postgresql", "SELECT * FROM users")
db.SetRowsAffected(42)
db.Finish()

// Internal service span
service := tracer.StartInternalServiceSpan("user-service", "GetUser")
service.SetStatusCode(200)
service.Finish()

// External service span
ext := tracer.StartExternalServiceSpan("api", "https://api.example.com/data")
ext.SetMethod("GET")
ext.SetStatusCode(200)
ext.Finish()

// Middleware span
mw := tracer.StartMiddlewareSpan("auth-middleware")
mw.SetLayer("security")
mw.Finish()
```

### Add Context to Spans

Add tags and logs to provide more context:

```go
span := tracer.StartDatabaseSpan("postgresql", "SELECT * FROM users")

// Add tags for filtering
span.SetTag("db.system", "postgresql")
span.SetTag("db.name", "myapp")
span.SetTag("db.user", "appuser")

// Add logs for debugging
span.AddLog("Query started", map[string]string{
    "timestamp": time.Now().Format(time.RFC3339),
})

span.AddLog("Query completed", map[string]string{
    "rows":     "42",
    "duration": "15ms",
})

span.SetRowsAffected(42)
span.Finish()
```

## Common Use Cases

### HTTP API

```go
func handleUser(w http.ResponseWriter, r *http.Request) {
    span := tracer.StartInternalServiceSpan("user-api", r.URL.Path)
    defer span.Finish()

    // Get user from database
    user, err := getUserFromDB(r.URL.Query().Get("id"), span)
    if err != nil {
        span.SetStatusCode(500)
        span.AddLog("Error", map[string]string{"error": err.Error()})
        http.Error(w, err.Error(), 500)
        return
    }

    span.SetStatusCode(200)
    json.NewEncoder(w).Encode(user)
}

func getUserFromDB(id string, parent *client.Span) (*User, error) {
    db := tracer.StartChildDatabaseSpan(parent, "postgresql",
        "SELECT * FROM users WHERE id = $1")
    defer db.Finish()

    // Query database
    user, err := db.QueryUser(id)
    if err != nil {
        db.AddLog("Query failed", map[string]string{"error": err.Error()})
        return nil, err
    }

    db.SetRowsAffected(1)
    return user, nil
}
```

### Background Worker

```go
func processJob(job Job) {
    span := tracer.StartInternalServiceSpan("job-worker", job.Type)
    defer span.Finish()

    // Process job
    result, err := processJobLogic(job, span)
    if err != nil {
        span.SetStatusCode(500)
        span.AddLog("Job failed", map[string]string{"error": err.Error()})
        return
    }

    span.SetStatusCode(200)
    span.AddLog("Job completed", map[string]string{
        "job_id":    job.ID,
        "duration":  fmt.Sprintf("%v", time.Since(job.StartedAt)),
    })
}
```

### Microservices

Service A:

```go
func handleRequest(w http.ResponseWriter, r *http.Request) {
    parent := tracer.StartInternalServiceSpan("service-a", "ProcessRequest")
    defer parent.Finish()

    // Call service B
    resp, err := callServiceB(parent)
    if err != nil {
        parent.SetStatusCode(500)
        http.Error(w, err.Error(), 500)
        return
    }

    parent.SetStatusCode(200)
    json.NewEncoder(w).Encode(resp)
}

func callServiceB(parent *client.Span) (*Response, error) {
    ext := tracer.StartChildExternalServiceSpan(parent, "service-b",
        "http://service-b/api/data")
    defer ext.Finish()

    resp, err := http.Get("http://service-b/api/data")
    if err != nil {
        ext.SetStatusCode(500)
        return nil, err
    }

    ext.SetStatusCode(resp.StatusCode)
    ext.SetMethod("GET")

    // Parse response
    var result Response
    json.NewDecoder(resp.Body).Decode(&result)

    return &result, nil
}
```

Service B:

```go
func handleRequest(w http.ResponseWriter, r *http.Request) {
    span := tracer.StartInternalServiceSpan("service-b", "GetData")
    defer span.Finish()

    // Query database
    data, err := getDataFromDB(span)
    if err != nil {
        span.SetStatusCode(500)
        http.Error(w, err.Error(), 500)
        return
    }

    span.SetStatusCode(200)
    json.NewEncoder(w).Encode(data)
}
```

## Stopping Tracer

When you're done:

```bash
# Stop all services
docker compose down

# Stop and remove volumes (deletes data)
docker compose down -v
```

## What's Next?

- Read the [Installation](installation.md) guide for other deployment options
- Learn about [Configuration](configuration.md) options
- Explore the [Client SDK](../client-sdk/getting-started.md) in detail
- Check the [API Reference](../api/grpc.md)
- Review the [Architecture](../architecture/overview.md)
- Learn about [Deployment](../deployment/docker.md) options

## Getting Help

- Check the [documentation](https://github.com/MrSametBurgazoglu/tracer/tree/main/docs)
- Search existing [issues](https://github.com/MrSametBurgazoglu/tracer/issues)
- Join the [discussions](https://github.com/MrSametBurgazoglu/tracer/discussions)
- Create a new issue if you find a bug

Happy tracing!
