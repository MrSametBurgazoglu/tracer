# Client SDK - Spans

Spans are the core building blocks of distributed tracing. Each span represents a unit of work in your application, such as a database query, HTTP request, or function call.

## Span Types

Tracer supports five span types, each with specific builder methods and recommended tags.

### Database Spans

Database spans represent database queries and operations.

```go
// Create a database span
db := tracer.StartDatabaseSpan("postgresql", "SELECT * FROM users WHERE id = $1")

// Set database-specific attributes
db.SetTag("db.system", "postgresql")
db.SetTag("db.name", "myapp")
db.SetTag("db.statement", "SELECT * FROM users WHERE id = $1")

// Set rows affected
db.SetRowsAffected(42)

// Add logs
db.AddLog("Query executed", map[string]string{
    "duration_ms": "15",
})

db.Finish()
```

**Recommended Tags:**

| Tag | Description | Example |
|-----|-------------|---------|
| `db.system` | Database system | `postgresql`, `mysql`, `mongodb` |
| `db.name` | Database name | `myapp` |
| `db.statement` | SQL query or operation | `SELECT * FROM users` |
| `db.user` | Database user | `appuser` |
| `db.rows_affected` | Number of rows affected | `42` |

### Internal Service Spans

Internal service spans represent calls to internal services or components.

```go
// Create an internal service span
service := tracer.StartInternalServiceSpan("user-service", "GetUserProfile")

// Set service-specific attributes
service.SetTag("service.name", "user-service")
service.SetTag("service.version", "1.0.0")
service.SetTag("service.instance.id", "user-service-1")

// Set HTTP status code
service.SetStatusCode(200)

// Set request/response payloads (for debugging)
service.SetRequestPayload(`{"user_id": "42"}`)
service.SetResponsePayload(`{"name": "John", "email": "john@example.com"}`)

// Add extra metadata
service.SetExtra(map[string]interface{}{
    "response_time_ms": 23,
    "cache_hit":        false,
    "user_id":          "42",
})

service.Finish()
```

**Recommended Tags:**

| Tag | Description | Example |
|-----|-------------|---------|
| `service.name` | Service name | `user-service` |
| `service.version` | Service version | `1.0.0` |
| `service.instance.id` | Service instance ID | `user-service-1` |
| `service.status_code` | HTTP status code | `200` |
| `service.request_payload` | Request payload (debug) | `{"user_id": "42"}` |
| `service.response_payload` | Response payload (debug) | `{"name": "John"}` |

### Middleware Spans

Middleware spans represent middleware processing, such as authentication, logging, or rate limiting.

```go
// Create a middleware span
mw := tracer.StartMiddlewareSpan("auth-middleware")

// Set middleware-specific attributes
mw.SetTag("middleware.name", "auth-middleware")
mw.SetTag("middleware.layer", "security")

// Add authentication details
mw.SetExtra(map[string]interface{}{
    "auth_method": "jwt",
    "auth_user":   "john@example.com",
    "auth_roles":  []string{"user", "admin"},
})

mw.Finish()
```

**Recommended Tags:**

| Tag | Description | Example |
|-----|-------------|---------|
| `middleware.name` | Middleware name | `auth-middleware` |
| `middleware.layer` | Middleware layer | `security`, `logging`, `rate-limiting` |
| `middleware.order` | Execution order | `1`, `2`, `3` |

### External Service Spans

External service spans represent calls to external APIs or third-party services.

```go
// Create an external service span
ext := tracer.StartExternalServiceSpan("payment-api", "https://api.payment.com/charge")

// Set external service attributes
ext.SetTag("external.service", "payment-api")
ext.SetTag("external.url", "https://api.payment.com/charge")

// Set HTTP method and status code
ext.SetMethod("POST")
ext.SetStatusCode(200)

// Set request/response headers
ext.SetRequestHeaders(map[string]string{
    "Content-Type":  "application/json",
    "Authorization": "Bearer token123",
})

ext.SetResponseHeaders(map[string]string{
    "Content-Type": "application/json",
    "X-Request-Id": "abc123",
})

// Add extra metadata
ext.SetExtra(map[string]interface{}{
    "payment_amount": 99.99,
    "currency":       "USD",
    "transaction_id": "txn_123456",
})

ext.Finish()
```

**Recommended Tags:**

| Tag | Description | Example |
|-----|-------------|---------|
| `external.service` | External service name | `payment-api` |
| `external.url` | External service URL | `https://api.payment.com/charge` |
| `external.method` | HTTP method | `GET`, `POST`, `PUT` |
| `external.status_code` | HTTP status code | `200`, `404`, `500` |
| `external.host` | External host | `api.payment.com` |

### Internal Spans

Internal spans represent generic internal operations or function calls.

```go
// Create an internal span
internal := tracer.StartSpan("process-data")

// Add relevant tags
internal.SetTag("operation", "process-data")
internal.SetTag("component", "data-processor")
internal.SetTag("status", "success")

// Add logs
internal.AddLog("Processing started", map[string]string{
    "timestamp": time.Now().Format(time.RFC3339),
})

internal.AddLog("Processing complete", map[string]string{
    "records_processed": "1000",
    "duration_ms":      "150",
})

internal.Finish()
```

## Child Spans

Create hierarchical spans to show parent-child relationships:

```go
// Create parent span
parent := tracer.StartInternalServiceSpan("user-service", "ProcessRequest")

// Create child spans
db := tracer.StartChildDatabaseSpan(parent, "postgresql", "SELECT * FROM users")
db.SetRowsAffected(42)
db.Finish()

cache := tracer.StartChildExternalServiceSpan(parent, "redis", "GET user:42")
cache.SetMethod("GET")
cache.SetStatusCode(200)
cache.Finish()

parent.Finish()
```

Child spans automatically inherit:
- The same `trace_id` as the parent
- A `parent_span_id` pointing to the parent

## Span Attributes

### Tags

Tags are key-value string pairs used for indexing and filtering:

```go
span.SetTag("key", "value")

// Set multiple tags
span.SetTag("service.name", "user-service")
span.SetTag("service.version", "1.0.0")
span.SetTag("environment", "production")

// Access tags
tags := span.Tags()
fmt.Println(tags["service.name"])  // "user-service"
```

### Logs

Logs are structured entries with timestamps for debugging:

```go
// Add a simple log
span.AddLog("Processing started", nil)

// Add a log with fields
span.AddLog("Query executed", map[string]string{
    "rows":     "42",
    "duration": "15ms",
})

// Add multiple logs
span.AddLog("Step 1 complete", map[string]string{"step": "1"})
span.AddLog("Step 2 complete", map[string]string{"step": "2"})
span.AddLog("Processing complete", map[string]string{"status": "success"})
```

### Extra Data

Extra data allows arbitrary JSON for custom metadata:

```go
// Set extra data
span.SetExtra(map[string]interface{}{
    "request_id":    "abc123",
    "user_id":       "42",
    "custom_field":  "custom_value",
    "nested_data": map[string]interface{}{
        "field1": "value1",
        "field2": 42,
    },
})

// Access extra data
extra := span.Extra()
fmt.Println(extra["request_id"])  // "abc123"
```

## Span Builder Methods

### Common Methods

All span types support these methods:

```go
// Set name
span.SetName("custom-name")

// Add tags
span.SetTag("key", "value")

// Add logs
span.AddLog("message", map[string]string{"field": "value"})

// Set extra data
span.SetExtra(map[string]interface{}{"key": "value"})

// Get span properties
span.TraceID()          // Trace identifier
span.SpanID()           // Span identifier
span.ParentSpanID()     // Parent span identifier
span.Operation()        // Operation name
span.Name()             // Human-readable name
span.Type()             // Span type
span.Tags()             // All tags
span.Logs()             // All logs
span.Extra()            // Extra data
```

### Type-Specific Methods

#### Database Spans

```go
db := tracer.StartDatabaseSpan("postgresql", "SELECT * FROM users")
db.SetRowsAffected(42)  // Set number of rows affected
```

#### Internal Service Spans

```go
service := tracer.StartInternalServiceSpan("user-service", "GetUserProfile")
service.SetStatusCode(200)            // Set HTTP status code
service.SetRequestPayload(payload)   // Set request payload
service.SetResponsePayload(payload)  // Set response payload
```

#### Middleware Spans

```go
mw := tracer.StartMiddlewareSpan("auth-middleware")
mw.SetLayer("security")  // Set middleware layer
```

#### External Service Spans

```go
ext := tracer.StartExternalServiceSpan("payment-api", "https://api.payment.com/charge")
ext.SetMethod("POST")   // Set HTTP method
ext.SetStatusCode(200)  // Set HTTP status code
ext.SetRequestHeaders(headers)   // Set request headers
ext.SetResponseHeaders(headers)  // Set response headers
```

## Span Best Practices

### 1. Use Descriptive Operations

```go
// Good: Descriptive operation
db := tracer.StartDatabaseSpan("postgresql", "SELECT * FROM users WHERE id = $1")

// Avoid: Vague operation
db := tracer.StartDatabaseSpan("postgresql", "query")
```

### 2. Add Relevant Tags

```go
span := tracer.StartDatabaseSpan("postgresql", "SELECT * FROM users")

// Good: Relevant tags
span.SetTag("db.system", "postgresql")
span.SetTag("db.name", "myapp")
span.SetTag("db.user", "appuser")

// Avoid: Irrelevant tags
span.SetTag("favorite_color", "blue")
span.SetTag("lunch_choice", "sandwich")
```

### 3. Log Important Events

```go
span := tracer.StartExternalServiceSpan("api", "https://api.example.com/data")

// Log key events
span.AddLog("Request started", nil)
// ... make request ...
span.AddLog("Request completed", map[string]string{"status": "200"})
```

### 4. Handle Errors Gracefully

```go
span := tracer.StartDatabaseSpan("postgresql", "SELECT * FROM users")

if err := queryDB(); err != nil {
    span.AddLog("Query failed", map[string]string{"error": err.Error()})
    span.SetTag("error", "true")
    span.SetTag("error.message", err.Error())
    return err
}

span.SetRowsAffected(42)
span.Finish()
```

### 5. Use Child Spans Appropriately

```go
// Good: Logical parent-child relationships
parent := tracer.StartInternalServiceSpan("user-service", "ProcessRequest")
child := tracer.StartChildDatabaseSpan(parent, "postgresql", "SELECT * FROM users")
child.Finish()
parent.Finish()

// Avoid: Unnecessary nesting
root := tracer.StartSpan("root")
level1 := tracer.StartChildSpan(root, "level1")
level2 := tracer.StartChildSpan(level1, "level2")
level3 := tracer.StartChildSpan(level2, "level3")
// ... too deep!
```

## Example: Complete Request Flow

```go
func handleRequest(w http.ResponseWriter, r *http.Request) {
    // Root span for the request
    requestSpan := tracer.StartInternalServiceSpan("api", "HandleRequest")
    defer requestSpan.Finish()

    // Auth middleware
    authSpan := tracer.StartChildMiddlewareSpan(requestSpan, "auth-middleware")
    authSpan.SetLayer("security")
    if !authenticate(r) {
        authSpan.SetTag("auth.success", "false")
        http.Error(w, "Unauthorized", 401)
        authSpan.Finish()
        return
    }
    authSpan.SetTag("auth.success", "true")
    authSpan.Finish()

    // Database query
    dbSpan := tracer.StartChildDatabaseSpan(requestSpan, "postgresql",
        "SELECT * FROM users WHERE id = $1")
    user, err := db.QueryUser(extractUserID(r))
    if err != nil {
        dbSpan.AddLog("Query failed", map[string]string{"error": err.Error()})
        dbSpan.Finish()
        requestSpan.SetStatusCode(500)
        http.Error(w, "Internal error", 500)
        return
    }
    dbSpan.SetRowsAffected(1)
    dbSpan.Finish()

    // External API call
    apiSpan := tracer.StartChildExternalServiceSpan(requestSpan, "payment-api",
        "https://api.payment.com/check")
    apiSpan.SetMethod("POST")
    resp, err := http.Post("https://api.payment.com/check", "application/json", body)
    if err != nil {
        apiSpan.AddLog("API call failed", map[string]string{"error": err.Error()})
        apiSpan.Finish()
        requestSpan.SetStatusCode(500)
        http.Error(w, "Internal error", 500)
        return
    }
    apiSpan.SetStatusCode(resp.StatusCode)
    apiSpan.Finish()

    // Success
    requestSpan.SetStatusCode(200)
    requestSpan.SetExtra(map[string]interface{}{
        "user_id":    user.ID,
        "api_status": resp.StatusCode,
    })

    json.NewEncoder(w).Encode(user)
}
```
