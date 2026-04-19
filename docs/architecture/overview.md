# Architecture Overview

Tracer is a distributed tracing platform built with a clean three-tier architecture. The system separates ingestion, querying, and visualization into distinct layers for scalability and maintainability.

## System Components

```mermaid
graph TB
    subgraph "Client Layer"
        ClientSDK[Go Client SDK]
    end

    subgraph "Ingest Layer"
        IngestService[gRPC Ingest Service<br/>Port 4317]
    end

    subgraph "Query Layer"
        QueryService[HTTP Query Service<br/>Port 8080]
    end

    subgraph "Storage Layer"
        Cache[(In-Memory Cache<br/>7-day TTL)]
        ORM[Enterprise ORM]
        PostgreSQL[(PostgreSQL 18)]
    end

    subgraph "Visualization Layer"
        WebUI[React Web Dashboard<br/>Port 5173]
    end

    ClientSDK -->|gRPC| IngestService
    IngestService --> ORM
    ORM --> PostgreSQL
    ORM --> Cache

    QueryService --> Cache
    QueryService --> ORM

    WebUI -->|HTTP /api| QueryService
```

## Technology Stack

| Component | Technology | Purpose |
|-----------|-----------|---------|
| **Backend** | Go 1.25 | High-performance server implementation |
| **Frontend** | React 19, TypeScript 6, Vite 8, Tailwind CSS 4, Motion | Modern web dashboard with animations |
| **Database** | PostgreSQL 18 | Reliable trace data storage |
| **API** | gRPC / Protobuf | Efficient binary serialization for ingestion |
| **API** | HTTP REST | Queryable REST endpoints |
| **ORM** | [Enterprise ORM](https://github.com/MrSametBurgazoglu/enterprise) | Type-safe database operations with auto-migration |
| **Cache** | In-memory with TTL | Fast read-through caching for queries |
| **Testing** | testify (Go), Vitest (Frontend) | Comprehensive test coverage |

## Core Services

### Ingest Service

The ingest service receives trace data via gRPC on port 4317 (OTLP standard). It implements two RPCs:

- `ReportSpans` — Accepts batches of spans with optional process information
- `RegisterProcess` — Registers a new service process

The service delegates processing to the service layer, which handles validation and persistence through the ORM. Spans are written to the database and cached for fast retrieval.

### Query Service

The query service exposes RESTful HTTP endpoints on port 8080 for trace exploration:

- `GET /api/traces` — List traces with filtering and pagination
- `GET /api/traces/{traceId}` — Get all spans for a specific trace
- `GET /api/spans` — List spans with filtering and pagination
- `GET /api/spans/{spanId}` — Get a single span by ID
- `GET /api/processes` — List registered processes
- `GET /api/processes/{processId}` — Get a single process by ID

The service implements read-through caching. It first checks the in-memory cache before querying the database, and populates the cache on cache misses for subsequent requests.

### Service Layer

The service layer acts as an intermediary between the API handlers and the store. It provides:

- Unified business logic for both gRPC and HTTP paths
- Cache write-through for span ingestion
- Validation and transformation of trace data

This ensures consistent behavior across both the gRPC ingest and HTTP query APIs.

### Store Layer

The store layer abstracts database operations using the Enterprise ORM. It provides:

- Type-safe database models for spans and processes
- Query builders with filtering, pagination, and sorting
- Auto-migration on application startup

The store layer is used by both the service layer (for ingestion) and the query service (for querying), providing a unified data access path.

## Data Models

### Span

A span represents a unit of work in a distributed system. Each span contains:

- `trace_id` — Unique identifier for the entire trace
- `span_id` — Unique identifier for this span
- `parent_span_id` — Optional reference to parent span
- `operation` — Name of the operation being traced
- `type` — Span type (database, internal-service, middleware, external-service)
- `start_time` — When the operation started
- `duration_ns` — Duration in nanoseconds
- `tags` — Key-value metadata
- `logs` — Structured log entries
- `extra` — Arbitrary JSON data
- `process_id` — Reference to the creating process

### Process

A process represents a service instance or endpoint that generates spans. Each process contains:

- `id` — Unique process identifier (UUID)
- `service_name` — Name of the service
- `host` — Hostname or IP address
- `type` — Process type (endpoint or internal)
- `tags` — Key-value metadata
- `extra` — Arbitrary JSON data
- `created_at` — When the process was registered

## Span Types

Tracer supports five span types:

1. **Database** — Database queries and operations
2. **Internal Service** — Calls to internal services
3. **Middleware** — Middleware processing
4. **External Service** — Calls to external APIs
5. **Internal** — Generic internal operations

Each span type has specific builder methods and recommended tags for capturing relevant metadata.

## Process Types

Tracer supports two process types:

1. **Endpoint** — Represents an HTTP endpoint or API route
2. **Internal** — Represents an internal service or background worker

## Port Configuration

| Service | Port | Protocol |
|---------|------|----------|
| gRPC Ingest | 4317 | gRPC (OTLP standard) |
| HTTP Query | 8080 | HTTP/REST |
| Web Dashboard | 5173 | HTTP (dev) / nginx (prod) |
| PostgreSQL | 5432 | PostgreSQL protocol |
