# HTTP API

The HTTP API provides RESTful endpoints for querying trace data. It runs on port 8080 and is primarily used by the web dashboard, but can also be used directly for custom integrations.

## Base URL

```
http://localhost:8080
```

## Common Response Format

All endpoints return JSON responses.

### Success Response

```json
{
  "status": "ok"
}
```

### Error Response

```json
{
  "status": "error",
  "message": "Error description"
}
```

## Endpoints

### Health Check

Check if the service is healthy and connected to the database.

```
GET /health
```

**Response (200 OK)**

```json
{
  "status": "ok"
}
```

**Response (503 Service Unavailable)**

```json
{
  "status": "unhealthy",
  "error": "connection refused"
}
```

### List Traces

List traces with filtering and pagination.

```
GET /api/traces?service={serviceName}&start={startTime}&end={endTime}&operation={operationName}&type={spanType}&page={page}&size={pageSize}
```

#### Query Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `service` | string | No | Filter by service name |
| `start` | string | No | Start time (ISO 8601 format) |
| `end` | string | No | End time (ISO 8601 format) |
| `operation` | string | No | Filter by operation name |
| `type` | string | No | Filter by span type (internal, database, internal-service, middleware, external-service) |
| `page` | integer | No | Page number (default: 0) |
| `size` | integer | No | Page size (default: 100, max: 1000) |
| `sort` | string | No | Sort field (start_time, duration) |
| `order` | string | No | Sort order (asc, desc, default: desc) |

**Response (200 OK)**

```json
{
  "trace_ids": ["trace-123", "trace-456", "trace-789"],
  "total_count": 3,
  "page": 0,
  "page_size": 100
}
```

**Example**

```bash
curl "http://localhost:8080/api/traces?service=user-service&start=2026-04-01T00:00:00Z&end=2026-04-19T23:59:59Z&size=50"
```

### Get Trace

Get all spans for a specific trace.

```
GET /api/traces/{traceId}
```

#### Path Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `traceId` | string | Yes | Trace identifier |

**Response (200 OK)**

```json
{
  "spans": [
    {
      "trace_id": "trace-123",
      "span_id": "span-456",
      "parent_span_id": null,
      "operation": "GetUserProfile",
      "name": "GetUserProfile",
      "type": "internal-service",
      "start_time": "2026-04-19T10:30:00Z",
      "duration_ns": 5000000,
      "tags": {
        "service.name": "user-service",
        "user.id": "42"
      },
      "logs": [],
      "extra": "{}",
      "process_id": "process-abc"
    }
  ],
  "process": {
    "id": "process-abc",
    "service_name": "user-service",
    "host": "localhost",
    "type": "endpoint",
    "tags": {
      "version": "1.0.0"
    },
    "extra": "{}"
  }
}
```

**Response (404 Not Found)**

```json
{
  "error": "trace not found"
}
```

**Example**

```bash
curl "http://localhost:8080/api/traces/trace-123"
```

### List Spans

List spans with filtering and pagination.

```
GET /api/spans?service={serviceName}&type={spanType}&operation={operation}&page={page}&size={size}&sort={sort}&order={order}
```

#### Query Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `service` | string | No | Filter by service name |
| `type` | string | No | Filter by span type (internal, database, internal-service, middleware, external-service) |
| `operation` | string | No | Filter by operation name |
| `page` | integer | No | Page number (default: 0) |
| `size` | integer | No | Page size (default: 100, max: 1000) |
| `sort` | string | No | Sort field (start_time, duration) |
| `order` | string | No | Sort order (asc, desc, default: desc) |

**Response (200 OK)**

```json
{
  "spans": [
    {
      "trace_id": "trace-123",
      "span_id": "span-456",
      "parent_span_id": null,
      "operation": "GetUserProfile",
      "name": "GetUserProfile",
      "type": "internal-service",
      "start_time": "2026-04-19T10:30:00Z",
      "duration_ns": 5000000,
      "tags": {
        "service.name": "user-service"
      },
      "logs": [],
      "extra": "{}"
    }
  ],
  "total_count": 1,
  "page": 0,
  "page_size": 100
}
```

**Example**

```bash
curl "http://localhost:8080/api/spans?service=user-service&type=database&size=50"
```

### Get Span

Get a single span by ID.

```
GET /api/spans/{spanId}
```

#### Path Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `spanId` | string | Yes | Span identifier |

**Response (200 OK)**

```json
{
  "span": {
    "trace_id": "trace-123",
    "span_id": "span-456",
    "parent_span_id": null,
    "operation": "GetUserProfile",
    "name": "GetUserProfile",
    "type": "internal-service",
    "start_time": "2026-04-19T10:30:00Z",
    "duration_ns": 5000000,
    "tags": {
      "service.name": "user-service",
      "user.id": "42"
    },
    "logs": [
      {
        "timestamp": "2026-04-19T10:30:01Z",
        "message": "Processing complete",
        "fields": {
          "user_count": "42"
        }
      }
    ],
    "extra": "{\"response_time_ms\": 23}"
  },
  "process": {
    "id": "process-abc",
    "service_name": "user-service",
    "host": "localhost",
    "type": "endpoint",
    "tags": {
      "version": "1.0.0"
    },
    "extra": "{}"
  }
}
```

**Response (404 Not Found)**

```json
{
  "error": "span not found"
}
```

**Example**

```bash
curl "http://localhost:8080/api/spans/span-456"
```

### List Processes

List all registered processes with pagination.

```
GET /api/processes?page={page}&size={size}
```

#### Query Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `page` | integer | No | Page number (default: 0) |
| `size` | integer | No | Page size (default: 100, max: 1000) |

**Response (200 OK)**

```json
{
  "processes": [
    {
      "id": "process-abc",
      "service_name": "user-service",
      "host": "localhost",
      "type": "endpoint",
      "tags": {
        "version": "1.0.0",
        "env": "production"
      },
      "extra": "{}",
      "created_at": "2026-04-19T10:00:00Z"
    }
  ],
  "total_count": 1,
  "page": 0,
  "page_size": 100
}
```

**Example**

```bash
curl "http://localhost:8080/api/processes?page=0&size=50"
```

### Get Process

Get a single process by ID.

```
GET /api/processes/{processId}
```

#### Path Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `processId` | string | Yes | Process identifier (UUID) |

**Response (200 OK)**

```json
{
  "process": {
    "id": "process-abc",
    "service_name": "user-service",
    "host": "localhost",
    "type": "endpoint",
    "tags": {
      "version": "1.0.0",
      "env": "production"
    },
    "extra": "{}",
    "created_at": "2026-04-19T10:00:00Z"
  }
}
```

**Response (404 Not Found)**

```json
{
  "error": "process not found"
}
```

**Example**

```bash
curl "http://localhost:8080/api/processes/process-abc"
```

## Span Types

When filtering by span type, use one of the following values:

- `internal` — Generic internal operations
- `database` — Database queries and operations
- `internal-service` — Calls to internal services
- `middleware` — Middleware processing
- `external-service` — Calls to external APIs

## Error Codes

| Status Code | Description |
|-------------|-------------|
| 200 | Success |
| 400 | Bad request (invalid parameters) |
| 404 | Resource not found |
| 500 | Internal server error |
| 503 | Service unavailable (database connection error) |

## Pagination

All list endpoints support pagination using `page` and `size` parameters.

### Pagination Parameters

- `page` — Page number (0-indexed)
- `size` — Number of items per page (max: 1000)

### Pagination Response

List endpoints return:

- `items` — Array of items
- `total_count` — Total number of items (optional)
- `page` — Current page number
- `page_size` — Items per page

### Example

```bash
# Get first page with 50 items
curl "http://localhost:8080/api/traces?page=0&size=50"

# Get second page
curl "http://localhost:8080/api/traces?page=1&size=50"
```

## Filtering

### Service Filter

Filter traces or spans by service name:

```bash
curl "http://localhost:8080/api/traces?service=user-service"
curl "http://localhost:8080/api/spans?service=user-service"
```

### Time Range Filter

Filter traces by time range (ISO 8601 format):

```bash
curl "http://localhost:8080/api/traces?start=2026-04-01T00:00:00Z&end=2026-04-19T23:59:59Z"
```

### Operation Filter

Filter traces or spans by operation name:

```bash
curl "http://localhost:8080/api/traces?operation=GetUserProfile"
curl "http://localhost:8080/api/spans?operation=SELECT"
```

### Span Type Filter

Filter spans by type:

```bash
curl "http://localhost:8080/api/spans?type=database"
curl "http://localhost:8080/api/spans?type=internal-service"
```

### Combined Filters

Combine multiple filters:

```bash
curl "http://localhost:8080/api/traces?service=user-service&operation=GetUserProfile&start=2026-04-01T00:00:00Z"
```

## Sorting

List endpoints support sorting using `sort` and `order` parameters.

### Sorting Parameters

- `sort` — Sort field (start_time, duration)
- `order` — Sort order (asc, desc, default: desc)

### Examples

```bash
# Sort by start time descending (default)
curl "http://localhost:8080/api/traces?sort=start_time&order=desc"

# Sort by start time ascending
curl "http://localhost:8080/api/traces?sort=start_time&order=asc"

# Sort by duration descending
curl "http://localhost:8080/api/spans?sort=duration&order=desc"
```

## Rate Limiting

The HTTP API does not currently implement rate limiting. Consider implementing rate limiting in production deployments using a reverse proxy or API gateway.

## CORS

The HTTP API allows CORS from all origins. This is suitable for development but should be restricted in production.

## Authentication

The HTTP API does not currently require authentication. Consider implementing authentication in production deployments using:
- API keys
- JWT tokens
- OAuth 2.0

## WebSocket Support

WebSocket support is not currently implemented. Consider adding WebSocket support for real-time trace updates in future versions.
