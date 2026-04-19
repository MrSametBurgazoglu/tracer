# Data Flow

This document describes how data flows through Tracer, from span ingestion through storage and querying.

## Span Ingestion Flow

```mermaid
sequenceDiagram
    participant Client as Client SDK
    participant gRPC as gRPC Ingest Service
    participant Service as Service Layer
    participant Store as Store Layer
    participant Cache as In-Memory Cache
    participant DB as PostgreSQL

    Client->>gRPC: ReportSpans RPC
    gRPC->>Service: ReportSpans()
    Service->>Store: Insert spans
    Store->>DB: INSERT INTO spans
    DB-->>Store: Success
    Service->>Cache: Cache span data
    Cache-->>Service: Success
    Service-->>gRPC: Accepted count
    gRPC-->>Client: ReportSpansResponse
```

### Detailed Steps

1. **Client Submission** — The Go client SDK batches spans and sends them via `ReportSpans` RPC to the gRPC ingest service on port 4317.

2. **Validation** — The ingest service receives the request and delegates to the service layer for validation. The service layer checks:
   - Required fields (trace_id, span_id, operation)
   - Valid span types and process types
   - Timestamp formats

3. **Persistence** — Validated spans are persisted to PostgreSQL through the store layer using the Enterprise ORM.

4. **Cache Write-Through** — After successful database writes, the service layer writes span data to the in-memory cache with a 7-day TTL. This ensures subsequent reads are fast.

5. **Response** — The service returns the count of accepted spans, which the gRPC service sends back to the client.

## Process Registration Flow

```mermaid
sequenceDiagram
    participant Client as Client SDK
    participant gRPC as gRPC Ingest Service
    participant Service as Service Layer
    participant Store as Store Layer
    participant DB as PostgreSQL

    Client->>gRPC: RegisterProcess RPC
    gRPC->>Service: RegisterProcess()
    Service->>Store: Get process by service name
    Store->>DB: SELECT FROM processes
    alt Process exists
        DB-->>Store: Existing process
        Store-->>Service: Process data
        Service-->>gRPC: Existing process ID
    else Process doesn't exist
        Store->>DB: INSERT INTO processes
        DB-->>Store: New process ID
        Store-->>Service: New process ID
        Service-->>gRPC: New process ID
    end
    gRPC-->>Client: RegisterProcessResponse
```

The client SDK automatically registers processes on first use. If a process with the same service name already exists, the existing process ID is returned.

## Trace Query Flow

```mermaid
sequenceDiagram
    participant WebUI as Web Dashboard
    participant HTTP as HTTP Query Service
    participant Cache as In-Memory Cache
    participant DB as PostgreSQL

    WebUI->>HTTP: GET /api/traces/{traceId}
    HTTP->>Cache: Get trace from cache
    alt Cache hit
        Cache-->>HTTP: Cached span data
        HTTP-->>WebUI: Span array
    else Cache miss
        HTTP->>DB: SELECT * FROM spans WHERE trace_id = ?
        DB-->>HTTP: Span rows
        HTTP->>Cache: Cache span data
        Cache-->>HTTP: Success
        HTTP-->>WebUI: Span array
    end
```

### Detailed Steps

1. **Request** — The web dashboard sends a GET request to `/api/traces/{traceId}`.

2. **Cache Check** — The query service first checks the in-memory cache for the trace. It looks up:
   - `trace:{traceId}` — List of span IDs in the trace
   - `span:{spanId}` — Individual span data for each span ID

3. **Cache Hit** — If all span data is found in the cache, it's returned immediately without database access.

4. **Cache Miss** — If cache data is incomplete or missing, the service queries PostgreSQL for all spans with the matching `trace_id`.

5. **Cache Population** — After database retrieval, span data is written to the cache for future requests.

6. **Response** — The complete span array is returned to the web dashboard.

## List Traces Flow

```mermaid
sequenceDiagram
    participant WebUI as Web Dashboard
    participant HTTP as HTTP Query Service
    participant DB as PostgreSQL

    WebUI->>HTTP: GET /api/traces?service=...&start=...
    HTTP->>DB: Query spans with filters
    Note over HTTP,DB: Apply filters:<br/>- service_name (via process_id)<br/>- time range<br/>- operation_name
    DB-->>HTTP: Span rows
    HTTP->>HTTP: Extract unique trace_ids
    HTTP-->>WebUI: Trace ID list
```

When listing traces, the query service:

1. Applies filters from query parameters
2. Queries spans matching the filters
3. Extracts unique `trace_id` values from the results
4. Returns paginated trace IDs

## List Spans Flow

```mermaid
sequenceDiagram
    participant WebUI as Web Dashboard
    participant HTTP as HTTP Query Service
    participant DB as PostgreSQL

    WebUI->>HTTP: GET /api/spans?service=...&type=...
    HTTP->>DB: Query spans with filters
    Note over HTTP,DB: Apply filters:<br/>- service_name (via process_id)<br/>- span_type<br/>- operation
    Note over HTTP,DB: Apply sorting:<br/>- start_time (default)<br/>- duration_ns
    DB-->>HTTP: Span rows
    HTTP-->>WebUI: Paginated span array
```

When listing spans, the query service supports:

- Filtering by service name, span type, and operation
- Sorting by start time (default) or duration
- Pagination with page tokens

## Cache Strategy

Tracer uses a read-through cache with write-through for ingestion:

### Cache Keys

- `trace:{traceId}` — Array of span IDs in the trace
- `span:{spanId}` — Complete span proto object
- `process:{processId}` — Complete process proto object

### Cache Expiration

- Default TTL: 7 days
- Background cleanup: Runs hourly to remove expired entries
- Maximum cache size: 100,000 entries

### Write-Through

When spans are ingested:

1. Data is written to PostgreSQL first (source of truth)
2. On successful write, data is written to cache
3. If cache write fails, the operation still succeeds (cache is best-effort)

### Read-Through

When data is queried:

1. Cache is checked first
2. On cache miss, database is queried
3. Results are written to cache for future queries

## Unified Data Path

Both gRPC ingestion and HTTP querying use a unified data path through the service and store layers:

```mermaid
graph LR
    subgraph "Ingest Path"
        A[Client SDK] --> B[gRPC Handler]
        B --> C[Service Layer]
        C --> D[Store Layer]
        D --> E[PostgreSQL]
        C --> F[Cache]
    end

    subgraph "Query Path"
        G[HTTP Handler] --> H[Query Service]
        H --> F
        H --> D
        D --> E
    end
```

This unified path ensures:

- Consistent data validation and transformation
- Single source of truth (PostgreSQL)
- Coherent caching strategy
- Reduced code duplication
