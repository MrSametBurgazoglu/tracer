# Tracer

A distributed tracing platform built with Go and React. Collect, store, and visualize trace data from your microservices with a gRPC-based ingest pipeline, HTTP query API, and real-time web dashboard.

[![CI](https://github.com/MrSametBurgazoglu/tracer/actions/workflows/ci.yml/badge.svg)](https://github.com/MrSametBurgazoglu/tracer/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-Apache%202.0-blue.svg)](LICENSE)
[![Go Report](https://goreportcard.com/badge/github.com/MrSametBurgazoglu/tracer)](https://goreportcard.com/report/github.com/MrSametBurgazoglu/tracer)

## Features

- **gRPC Ingest Service** — Accept spans and register processes via protobuf-based RPC on port 4317 (OTLP-compatible)
- **HTTP Query API** — RESTful endpoints for traces, spans, and processes on port 8080
- **React Web Dashboard** — Real-time trace visualization with React 19, Tailwind CSS 4, and Motion animations on port 5173
- **Go Client SDK** — Builder-pattern spans with automatic batching and async reporting via the `client/` package
- **Typed Span Models** — Database, internal-service, middleware, and external-service span types with structured metadata
- **Parent-Child Tracing** — Hierarchical span trees with full parent-child relationship support

## Architecture

Tracer follows a three-tier architecture:

```
┌──────────────┐     gRPC (4317)     ┌──────────────┐    PostgreSQL     ┌──────────┐
│  Client SDK  │ ──────────────────► │  Ingest Svc  │ ────────────────► │ Database │
│  (Go)        │                     │  (Go)        │                   │          │
└──────────────┘                     └──────┬───────┘                   └────┬─────┘
                                            │                                │
                                     HTTP (8080)                        ┌──┴───┐
                                            │                           │ ORM  │
                                     ┌──────┴───────┐                   └──────┘
                                     │  Query Svc   │
                                     │  (Go)        │
                                     └──────┬───────┘
                                            │ HTTP
                                     ┌──────┴───────┐
                                     │  Web UI      │
                                     │  (React 19)  │
                                     └──────────────┘
```

- **Ingest Service** — Receives `ReportSpans` and `RegisterProcess` RPCs, validates and persists trace data via the enterprise ORM layer
- **Query Service** — Exposes paginated HTTP endpoints for browsing traces, spans, and processes
- **Web Dashboard** — Single-page app that proxies `/api` requests to the query service and renders interactive trace timelines

## Quick Start

**Prerequisites:** Docker and Docker Compose.

```bash
# Clone the repository
git clone https://github.com/MrSametBurgazoglu/tracer.git
cd tracer

# Start all services (PostgreSQL, server, web UI)
docker compose up

# Open the dashboard
open http://localhost:5173
```

This starts:
- PostgreSQL on `localhost:5432`
- gRPC ingest on `localhost:4317`
- HTTP query API on `localhost:8080`
- Web dashboard on `localhost:5173`

For local development without Docker, copy `.env.example` to `.env` and run the server directly:

```bash
cp .env.example .env
go run ./cmd
```

## Configuration

All configuration is handled via environment variables:

| Variable | Default | Description |
|---|---|---|
| `SERVICE_NAME` | `tracer` | Service identifier for this tracer instance |
| `POSTGRES_SERVER` | `localhost` | PostgreSQL host |
| `POSTGRES_PORT` | `5432` | PostgreSQL port |
| `POSTGRES_USER` | `tracer` | PostgreSQL user |
| `POSTGRES_PASSWORD` | `tracer` | PostgreSQL password |
| `POSTGRES_DB` | `tracer` | PostgreSQL database name |
| `GRPC_PORT` | `4317` | gRPC ingest service port (OTLP standard) |
| `HTTP_PORT` | `8080` | HTTP query API port |

## API Overview

### gRPC Services (port 4317)

Defined in `proto/ingest.proto`:

| RPC | Request | Response | Description |
|---|---|---|---|
| `ReportSpans` | `ReportSpansRequest` | `ReportSpansResponse` | Submit one or more spans |
| `RegisterProcess` | `RegisterProcessRequest` | `RegisterProcessResponse` | Register a service process |

### HTTP Endpoints (port 8080)

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/traces` | List traces with filtering and pagination |
| `GET` | `/api/traces/{traceId}` | Get all spans for a specific trace |
| `GET` | `/api/spans` | List spans with filtering and pagination |
| `GET` | `/api/spans/{spanId}` | Get a single span by ID |
| `GET` | `/api/processes` | List registered processes |
| `GET` | `/api/processes/{processId}` | Get a single process by ID |

## Client SDK

The Go client SDK (`client/` package) provides a builder-pattern API for creating and reporting spans:

```go
package main

import (
    "time"

    "github.com/MrSametBurgazoglu/tracer/client"
)

func main() {
    // Connect to the tracer server
    tracer, err := client.NewTracer(client.NewEndpointConfig(
        "example-service",
        "http://localhost:8080",
        "GET",
    ))
    if err != nil {
        panic(err)
    }
    defer tracer.Close()

    // Database span
    db := tracer.StartDatabaseSpan("postgresql", "SELECT * FROM users")
    time.Sleep(20 * time.Millisecond)
    db.SetRowsAffected(42)
    db.Finish()

    // Internal service span with child spans
    internal := tracer.StartInternalServiceSpan("user-service", "GetUserProfile")
    time.Sleep(10 * time.Millisecond)

    // Child database span
    childDB := tracer.StartChildDatabaseSpan(internal, "postgresql",
        "SELECT profile FROM users WHERE id = $1")
    time.Sleep(5 * time.Millisecond)
    childDB.SetRowsAffected(1)
    childDB.Finish()

    // Child external service span
    childExt := tracer.StartChildExternalServiceSpan(internal, "avatar-service",
        "https://avatars.example.com/user/42")
    time.Sleep(8 * time.Millisecond)
    childExt.SetMethod("GET")
    childExt.SetStatusCode(200)
    childExt.Finish()

    internal.SetStatusCode(200)
    internal.SetExtra(map[string]interface{}{
        "response_time_ms": 23,
        "cache_hit":        false,
    })
    internal.AddLog("Processing complete", map[string]string{"user_count": "42"})
    internal.Finish()

    // Middleware span
    mw := tracer.StartMiddlewareSpan("auth-middleware")
    time.Sleep(5 * time.Millisecond)
    mw.SetLayer("security")
    mw.Finish()

    time.Sleep(6 * time.Second) // Wait for async flush
    println("Traces sent successfully!")
}
```

See [`examples/basic/main.go`](examples/basic/main.go) for the complete working example.

## Tech Stack

| Layer | Technology |
|---|---|
| **Backend** | Go 1.25 |
| **Frontend** | React 19, TypeScript 6, Vite 8, Tailwind CSS 4, Motion |
| **Database** | PostgreSQL 18 |
| **API** | gRPC / protobuf, HTTP REST |
| **ORM** | [Enterprise ORM](https://github.com/MrSametBurgazoglu/enterprise) |

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for development guidelines.

## License

This project is licensed under the [Apache License 2.0](LICENSE).

Copyright 2026 MrSametBurgazoglu
