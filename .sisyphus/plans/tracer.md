# Distributed Tracer System

## TL;DR

> **Quick Summary**: Build a distributed tracing system (mini-Jaeger) with a Go client SDK and Go server. Services use the client to manually create spans (with batched gRPC export). Server persists to PostgreSQL via enterprise ORM with an in-memory cache layer. Query API designed for AI agent tool use.
> 
> **Deliverables**:
> - Go client SDK library (manual span creation, batched export)
> - Go gRPC server (ingest + query services)
> - PostgreSQL persistence via enterprise ORM
> - In-memory cache layer (write-through)
> - gRPC API key authentication
> - Proto definitions for ingest and query services
> - Example application demonstrating usage
> 
> **Estimated Effort**: Large
> **Parallel Execution**: YES - 4 waves + final verification
> **Critical Path**: Task 1 → Task 5 → Task 9 → Task 13 → FINAL

---

## Context

### Original Request
Create a tracer from scratch — a Go client and Go server that stores processes and spans for backend services.

### Interview Summary
**Key Discussions**:
- **Data Model**: Processes (service instances) and Spans (units of work) with distributed trace support
- **Client SDK**: Manual API only (StartSpan, Finish, SetTag, SetStatus, AddLog), batched export (100 spans / 5s flush)
- **Server**: gRPC protocol, PostgreSQL permanent storage via enterprise ORM, in-memory cache layer, API key auth via env var
- **Query API**: Full CRUD for traces/spans/processes, designed for AI agent tool use
- **No context propagation**: parentSpanID is set manually by user, no W3C Trace Context

**Research Findings**:
- **Enterprise ORM**: Code-gen based, PostgreSQL-only, active record pattern, pgxpool, type-safe filters, single-query relation loading, transactions with savepoints, operation hooks. 4x faster than GORM for reads with relations.
- **gRPC Auth Pattern**: `grpc.ChainUnaryInterceptor()`, extract metadata, validate `x-api-key` header

### Metis Review
**Identified Gaps** (addressed):
- **Span size limits**: Guardrail added — max 4KB tags, max 1KB per log entry, max 64 logs per span, max 64KB JSON field
- **Cache eviction strategy**: Decided — lazy TTL (check on read) + periodic background cleanup goroutine, `map[string]cacheItem` + `sync.RWMutex`
- **Write-through order**: Write to PostgreSQL FIRST (source of truth), then update cache. Log warning on cache write failure, don't fail request.
- **Process registration**: Auto-register on first span batch from unknown service name
- **Batch send failure**: Client retries with exponential backoff (3 retries), then drops spans and logs error
- **Retention/TTL**: Default 7-day TTL for cache entries, no PostgreSQL retention for v1

---

## Work Objectives

### Core Objective
Build a complete distributed tracing system where backend services use a Go client SDK to manually create and report spans, which are collected by a gRPC server, persisted in PostgreSQL (via enterprise ORM), cached in-memory, and queryable via a gRPC API designed for AI agent tool use.

### Concrete Deliverables
- `go.mod` with module `github.com/MrSametBurgazoglu/tracer` (Go 1.25)
- `proto/` — Proto3 definitions for IngestService and QueryService
- `gen/` — Generated Go gRPC code from proto
- `db_models/` — Enterprise ORM model definitions (Process, Span)
- `models/` — Generated ORM code (via enterprise code generation)
- `server/` — gRPC server binary (ingest, query, cache, auth middleware)
- `client/` — Client SDK package (Tracer, Span, Reporter, Config)
- `examples/basic/main.go` — Working example demonstrating full flow
- `Makefile` — Build, generate, and run commands
- `.env.example` — Configuration template

### Definition of Done
- [ ] `go build ./...` compiles with zero errors
- [ ] Server starts, accepts gRPC connections with API key validation
- [ ] Client creates spans, batches them, sends to server via gRPC
- [ ] Spans persisted to PostgreSQL (verifiable via DB query)
- [ ] Query API returns traces/spans/processes by various filters
- [ ] In-memory cache serves reads without hitting PostgreSQL on repeat queries
- [ ] Example app runs end-to-end: start server → create client → report spans → query traces

### Must Have
- Manual span creation API: `StartSpan`, `Finish`, `SetTag`, `SetStatus`, `AddLog`, `SetJSON`
- Batched span export (100 spans / 5s flush / 10K max buffer)
- gRPC IngestService: `ReportSpans` (batch), `RegisterProcess`
- gRPC QueryService: `GetTrace`, `ListTraces`, `GetSpan`, `ListProcesses`, `GetProcess`
- PostgreSQL persistence via enterprise ORM (Process + Span tables)
- In-memory cache (write-through, lazy TTL eviction)
- API key auth via `TRACER_API_KEY` env var
- Span data: traceID, spanID, parentSpanID, operation, startTime, duration, tags, status, logs, jsonField
- Process data: serviceName, host, tags
- Query filters: serviceName, timeRange, operationName, status, traceID

### Must NOT Have (Guardrails)
- ❌ No React dashboard (explicitly deferred to later)
- ❌ No auto-instrumentation of HTTP/gRPC handlers
- ❌ No W3C Trace Context propagation
- ❌ No automatic context propagation (Inject/Extract carriers)
- ❌ No sampling (all spans sent)
- ❌ No unit/integration tests (agent-executed QA only)
- ❌ No span kind field (CLIENT, SERVER, etc.)
- ❌ No span links
- ❌ No WebSocket or streaming query API
- ❌ No multi-tenancy or multiple API keys
- ❌ No OpenTelemetry compatibility layer
- ❌ No excessive comments or over-abstraction (AI slop guard)

---

## Verification Strategy (MANDATORY)

> **ZERO HUMAN INTERVENTION** - ALL verification is agent-executed. No exceptions.

### Test Decision
- **Infrastructure exists**: NO
- **Automated tests**: None
- **Framework**: None

### QA Policy
Every task MUST include agent-executed QA scenarios.
Evidence saved to `.sisyphus/evidence/task-{N}-{scenario-slug}.{ext}`.

- **Server API**: Use Bash (grpcurl) — Send gRPC requests, assert status + response fields
- **Client SDK**: Use Bash (go run) — Build and run example programs, verify output
- **Database**: Use Bash (psql/queries) — Verify data persisted correctly
- **Cache**: Use Bash (grpcurl) — Query twice, verify cache hit via timing/logs

---

## Execution Strategy

### Parallel Execution Waves

```
Wave 1 (Foundation - 4 parallel tasks):
├── Task 1: Project scaffolding (go.mod, dirs, Makefile, .env) [quick]
├── Task 2: Proto definitions (common, ingest, query .proto files) [quick]
├── Task 3: DB models (enterprise ORM model definitions) [quick]
└── Task 4: gRPC auth interceptor middleware [quick]

Wave 2 (Codegen + Core - 4 parallel tasks):
├── Task 5: Proto code generation + Go types [quick]
├── Task 6: Enterprise ORM code generation [quick]
├── Task 7: In-memory cache implementation [unspecified-high]
└── Task 8: Client SDK core types + config [quick]

Wave 3 (Implementation - 4 parallel tasks):
├── Task 9: Server Ingest service (depends: 5, 6, 7) [deep]
├── Task 10: Server Query service (depends: 5, 6, 7) [deep]
├── Task 11: Client Span lifecycle implementation (depends: 5, 8) [unspecified-high]
└── Task 12: Client Batched reporter (depends: 8, 11) [unspecified-high]

Wave 4 (Wiring - 3 parallel tasks):
├── Task 13: Server main binary (depends: 4, 9, 10) [unspecified-high]
├── Task 14: Client Tracer entry point (depends: 11, 12) [unspecified-high]
└── Task 15: Example application (depends: 13, 14) [quick]

Wave FINAL (After ALL tasks — 4 parallel reviews):
├── F1: Plan compliance audit (oracle)
├── F2: Code quality review (unspecified-high)
├── F3: Real manual QA (unspecified-high)
└── F4: Scope fidelity check (deep)
-> Present results -> Get explicit user okay

Critical Path: Task 1 → Task 5 → Task 9 → Task 13 → FINAL
Parallel Speedup: ~60% faster than sequential
Max Concurrent: 4 (Waves 1-3)
```

### Dependency Matrix

| Task | Depends On | Blocks | Wave |
|------|-----------|--------|------|
| 1    | -         | 5, 6, 7, 8 | 1 |
| 2    | -         | 5    | 1 |
| 3    | -         | 6    | 1 |
| 4    | -         | 13   | 1 |
| 5    | 1, 2      | 9, 10, 11 | 2 |
| 6    | 1, 3      | 9, 10 | 2 |
| 7    | 1         | 9, 10 | 2 |
| 8    | 1, 5      | 11, 12 | 2 |
| 9    | 5, 6, 7   | 13   | 3 |
| 10   | 5, 6, 7   | 13   | 3 |
| 11   | 5, 8      | 12, 14 | 3 |
| 12   | 8, 11     | 14   | 3 |
| 13   | 4, 9, 10  | 15   | 4 |
| 14   | 11, 12    | 15   | 4 |
| 15   | 13, 14    | FINAL | 4 |

### Agent Dispatch Summary

- **Wave 1**: 4 tasks — T1-T4 → `quick`
- **Wave 2**: 4 tasks — T5, T6 → `quick`, T7 → `unspecified-high`, T8 → `quick`
- **Wave 3**: 4 tasks — T9, T10 → `deep`, T11, T12 → `unspecified-high`
- **Wave 4**: 3 tasks — T13, T14 → `unspecified-high`, T15 → `quick`
- **FINAL**: 4 tasks — F1 → `oracle`, F2 → `unspecified-high`, F3 → `unspecified-high`, F4 → `deep`

---

## TODOs

- [x] 1. Project Scaffolding

  **What to do**:
  - Create Go module: `go mod init github.com/MrSametBurgazoglu/tracer` with Go 1.25
  - Create directory structure:
    ```
    tracer/
    ├── go.mod
    ├── Makefile
    ├── .env.example
    ├── .gitignore
    ├── proto/              # Proto definitions
    ├── gen/                # Generated gRPC Go code
    ├── db_models/          # Enterprise ORM model definitions
    ├── models/             # Generated ORM code
    ├── generate/           # ORM code generation main
    ├── server/
    │   ├── main.go
    │   ├── middleware/
    │   ├── cache/
    │   └── service/
    ├── client/
    │   ├── tracer.go
    │   ├── span.go
    │   ├── reporter.go
    │   └── config.go
    └── examples/
        └── basic/
            └── main.go
    ```
  - Create `Makefile` with targets: `proto`, `orm`, `build`, `run-server`, `run-example`
  - Create `.env.example` with: `TRACER_API_KEY=your-api-key`, `DATABASE_URL=postgres://...`, `GRPC_PORT=4317`
  - Create `.gitignore` (standard Go + `/gen/` + `/models/` generated dirs)
  - Add dependencies: `google.golang.org/grpc`, `google.golang.org/protobuf`, `github.com/google/uuid`, `github.com/MrSametBurgazoglu/enterprise`

  **Must NOT do**:
  - Don't implement any business logic
  - Don't add unnecessary helper packages

  **Recommended Agent Profile**:
  - **Category**: `quick`
    - Reason: Pure scaffolding — create files and directories with boilerplate
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 1 (with Tasks 2, 3, 4)
  - **Blocks**: Tasks 5, 6, 7, 8
  - **Blocked By**: None

  **References**:
  - **Pattern References**: None (greenfield project)
  - **External References**: 
    - Go modules: `https://go.dev/ref/mod` — module initialization
    - Enterprise ORM: `https://github.com/MrSametBurgazoglu/enterprise` — dependency import path

  **Acceptance Criteria**:
  - [ ] `go.mod` exists with module `github.com/MrSametBurgazoglu/tracer` and Go 1.25
  - [ ] All directories created as specified
  - [ ] `Makefile` exists with `proto`, `orm`, `build`, `run-server`, `run-example` targets
  - [ ] `.env.example` exists with `TRACER_API_KEY`, `DATABASE_URL`, `GRPC_PORT`
  - [ ] `.gitignore` exists ignoring `/gen/`, `/models/`, standard Go artifacts

  **QA Scenarios:**

  ```
  Scenario: Verify project structure is complete
    Tool: Bash
    Preconditions: Working directory is /home/sametburgazoglu/dev/tracer
    Steps:
      1. Run: test -f go.mod && echo "go.mod exists" || echo "MISSING go.mod"
      2. Run: test -f Makefile && echo "Makefile exists" || echo "MISSING Makefile"
      3. Run: test -f .env.example && echo ".env.example exists" || echo "MISSING .env.example"
      4. Run: test -f .gitignore && echo ".gitignore exists" || echo "MISSING .gitignore"
      5. Run: for dir in proto gen db_models models generate server/middleware server/cache server/service client examples/basic; do test -d $dir && echo "$dir: OK" || echo "$dir: MISSING"; done
      6. Run: grep -q "github.com/MrSametBurgazoglu/tracer" go.mod && echo "module path correct" || echo "WRONG module path"
    Expected Result: All files and directories exist, module path matches
    Failure Indicators: Any "MISSING" or "WRONG" in output
    Evidence: .sisyphus/evidence/task-1-scaffold-verify.txt

  Scenario: Verify Makefile targets
    Tool: Bash
    Preconditions: Makefile exists
    Steps:
      1. Run: make -n proto 2>&1 | head -1 (dry run to verify target exists)
      2. Run: make -n build 2>&1 | head -1
      3. Run: grep -c "^proto:\|^orm:\|^build:\|^run-server:\|^run-example:" Makefile
    Expected Result: At least 5 make targets defined
    Failure Indicators: "No rule to make target" or count < 5
    Evidence: .sisyphus/evidence/task-1-makefile-verify.txt
  ```

  **Commit**: YES
  - Message: `feat(scaffold): initialize tracer project structure`
  - Files: `go.mod, Makefile, .env.example, .gitignore`
  - Pre-commit: `go build ./...`

- [x] 2. Proto Definitions

  **What to do**:
  - Create `proto/common.proto` — shared message types:
    - `Span` message: trace_id (string), span_id (string), parent_span_id (string, optional), operation (string), start_time (google.protobuf.Timestamp), duration_ns (int64), tags (map<string, string>), status (enum: OK=0, ERROR=1, UNSET=2), logs (repeated LogEntry), json_data (string, arbitrary JSON)
    - `LogEntry` message: timestamp (google.protobuf.Timestamp), message (string), fields (map<string, string>)
    - `Process` message: service_name (string), host (string), tags (map<string, string>), id (string, UUID)
    - `SpanStatus` enum: OK=0, ERROR=1, UNSET=2
  - Create `proto/ingest.proto` — write operations:
    - `ReportSpansRequest`: process (Process), spans (repeated Span)
    - `ReportSpansResponse`: accepted_count (int32)
    - `RegisterProcessRequest`: process (Process)
    - `RegisterProcessResponse`: process_id (string)
    - `IngestService`: rpc ReportSpans, rpc RegisterProcess
  - Create `proto/query.proto` — read operations:
    - `GetTraceRequest`: trace_id (string)
    - `GetTraceResponse`: spans (repeated Span), process (Process)
    - `ListTracesRequest`: service_name (string, optional), start_time (google.protobuf.Timestamp, optional), end_time (google.protobuf.Timestamp, optional), operation_name (string, optional), status (SpanStatus, optional), page_size (int32), page_token (string)
    - `ListTracesResponse`: trace_ids (repeated string), next_page_token (string)
    - `GetSpanRequest`: span_id (string)
    - `GetSpanResponse`: span (Span), process (Process)
    - `ListProcessesRequest`: page_size (int32), page_token (string)
    - `ListProcessesResponse`: processes (repeated Process), next_page_token (string)
    - `GetProcessRequest`: process_id (string)  
    - `GetProcessResponse`: process (Process)
    - `QueryService`: rpc GetTrace, rpc ListTraces, rpc GetSpan, rpc ListProcesses, rpc GetProcess
  - Use `package tracer.v1;` and `option go_package = "github.com/MrSametBurgazoglu/tracer/gen/tracerv1";`

  **Must NOT do**:
  - Don't add streaming RPCs
  - Don't add OpenTelemetry-compatible fields (span kind, links, trace_state)
  - Don't add mutation RPCs in QueryService (read-only)

  **Recommended Agent Profile**:
  - **Category**: `quick`
    - Reason: Proto definition is a straightforward data modeling task
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 1 (with Tasks 1, 3, 4)
  - **Blocks**: Task 5
  - **Blocked By**: None

  **References**:
  - **External References**:
    - gRPC proto3: `https://protobuf.dev/programming-guides/proto3/` — syntax, enums, maps
    - Google well-known types: `google.protobuf.Timestamp` for time fields
    - Pagination pattern: `page_size` + `page_token` + `next_page_token` (standard gRPC pagination)

  **Acceptance Criteria**:
  - [ ] `proto/common.proto` defines Span, LogEntry, Process, SpanStatus
  - [ ] `proto/ingest.proto` defines IngestService with ReportSpans and RegisterProcess RPCs
  - [ ] `proto/query.proto` defines QueryService with GetTrace, ListTraces, GetSpan, ListProcesses, GetProcess RPCs
  - [ ] All messages use `google.protobuf.Timestamp` for time fields
  - [ ] List RPCs have pagination fields (page_size, page_token, next_page_token)

  **QA Scenarios:**

  ```
  Scenario: Verify proto files are valid
    Tool: Bash
    Preconditions: protoc installed (or use protoc --version to check)
    Steps:
      1. Run: protoc --proto_path=proto --go_out=gen --go-grpc_out=gen proto/common.proto proto/ingest.proto proto/query.proto 2>&1
      2. Check exit code is 0
      3. Run: grep -c "rpc " proto/ingest.proto proto/query.proto
    Expected Result: protoc compiles successfully, 2 RPCs in ingest, 5 RPCs in query
    Failure Indicators: protoc errors, wrong RPC count
    Evidence: .sisyphus/evidence/task-2-proto-verify.txt

  Scenario: Verify Span message has all required fields
    Tool: Bash
    Preconditions: proto/common.proto exists
    Steps:
      1. Run: grep "trace_id\|span_id\|parent_span_id\|operation\|start_time\|duration_ns\|tags\|status\|logs\|json_data" proto/common.proto | wc -l
    Expected Result: At least 10 fields found in Span message
    Failure Indicators: Count < 10
    Evidence: .sisyphus/evidence/task-2-span-fields-verify.txt
  ```

  **Commit**: YES
  - Message: `feat(proto): add gRPC proto definitions`
  - Files: `proto/*.proto`

- [x] 3. DB Models (Enterprise ORM)

  **What to do**:
  - Create `db_models/process.go`:
    ```go
    package db_models

    import (
        "github.com/MrSametBurgazoglu/enterprise/models"
        "github.com/google/uuid"
    )

    const ProcessName = "process"

    func Process() *models.Table {
        idField := models.UUIDField("ID").DefaultFunc(uuid.New)
        tb := &models.Table{
            Fields: []models.FieldI{
                idField,
                models.StringField("ServiceName"),
                models.StringField("Host"),
                models.JSONField("Tags"),       // map[string]any → tags
                models.TimeField("CreatedAt").DefaultFunc(time.Now),
                models.TimeField("UpdatedAt"),
            },
            Relations: []*models.Relation{
                models.OneToMany(SpanName, "ID", "process_id"),
            },
        }
        tb.SetTableName(ProcessName)
        tb.SetIDField(idField)
        return tb
    }
    ```
  - Create `db_models/span.go`:
    ```go
    package db_models

    import (
        "github.com/MrSametBurgazoglu/enterprise/models"
        "github.com/google/uuid"
    )

    const SpanName = "span"

    func Span() *models.Table {
        idField := models.UUIDField("ID").DefaultFunc(uuid.New)
        tb := &models.Table{
            Fields: []models.FieldI{
                idField,
                models.StringField("TraceID"),           // indexed
                models.StringField("SpanID"),            // indexed
                models.StringField("ParentSpanID").SetNillable(),
                models.StringField("Operation"),
                models.TimeField("StartTime"),
                models.IntField("DurationNs"),
                models.JSONField("Tags"),                // map[string]any
                models.EnumField("Status", []string{"OK", "ERROR", "UNSET"}),
                models.JSONField("Logs"),                // []map[string]any — array of log entries
                models.JSONField("JsonData"),            // map[string]any — arbitrary JSON
                models.UUIDField("ProcessID"),           // FK to process
                models.TimeField("CreatedAt").DefaultFunc(time.Now),
            },
            Relations: []*models.Relation{
                models.ManyToOne(ProcessName, idField.DBName, "process_id"),
            },
        }
        tb.SetTableName(SpanName)
        tb.SetIDField(idField)
        tb.AddIndex("trace_id_index", "TraceID")
        tb.AddIndex("span_id_index", "SpanID")
        return tb
    }
    ```
  - Create `generate/main.go`:
    ```go
    package main

    import (
        "github.com/MrSametBurgazoglu/enterprise/generate"
        "github.com/MrSametBurgazoglu/tracer/db_models"
    )

    func main() {
        generate.Models(
            db_models.Process(),
            db_models.Span(),
        )
    }
    ```

  **Must NOT do**:
  - Don't add span kind or links fields
  - Don't create migration files (enterprise ORM handles schema from models)
  - Don't add retention/TTL fields (v1)

  **Recommended Agent Profile**:
  - **Category**: `quick`
    - Reason: Following established enterprise ORM patterns for model definition
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 1 (with Tasks 1, 2, 4)
  - **Blocks**: Task 6
  - **Blocked By**: None

  **References**:
  **Pattern References**:
  - Enterprise ORM model definition: `https://github.com/MrSametBurgazoglu/enterprise/blob/34c896a3bc009ac7dfbf418671dc9c0298c78c6e/tests/db_models/account.go` — Exact pattern for defining tables with fields, relations, indexes, and ID fields
  - Enterprise ORM code generation: `https://github.com/MrSametBurgazoglu/enterprise/blob/34c896a3bc009ac7dfbf418671dc9c0298c78c6e/generate/generate.go` — Pattern for generate.Models() call
  - Field types: UUID, String, Int, Time, JSON, Enum — all demonstrated in test models
  - Relations: `models.ManyToOne()` and `models.OneToMany()` — for Process-Span relationship
  - Indexes: `tb.AddIndex("name", "Field1", "Field2")` — for TraceID and SpanID lookups

  **Acceptance Criteria**:
  - [ ] `db_models/process.go` defines Process table with ServiceName, Host, Tags, timestamps
  - [ ] `db_models/span.go` defines Span table with all fields (traceID, spanID, parentSpanID, operation, startTime, durationNs, tags, status, logs, jsonData, processID)
  - [ ] Span has indexes on TraceID and SpanID
  - [ ] Process-SPAN has OneToMany/ManyToOne relation
  - [ ] `generate/main.go` calls `generate.Models()` with both models

  **QA Scenarios:**

  ```
  Scenario: Verify model definitions compile
    Tool: Bash
    Preconditions: go.mod exists with enterprise dependency
    Steps:
      1. Run: go build ./db_models/...
      2. Check exit code is 0
    Expected Result: Build succeeds with no errors
    Failure Indicators: Build errors, undefined types
    Evidence: .sisyphus/evidence/task-3-models-verify.txt

  Scenario: Verify Span model has all required fields
    Tool: Bash
    Preconditions: db_models/span.go exists
    Steps:
      1. Run: grep -c "StringField\|IntField\|TimeField\|JSONField\|EnumField\|UUIDField" db_models/span.go
      2. Run: grep "TraceID\|SpanID\|ParentSpanID\|Operation\|StartTime\|DurationNs\|Tags\|Status\|Logs\|JsonData\|ProcessID" db_models/span.go | wc -l
    Expected Result: At least 11 field definitions found
    Failure Indicators: Count < 11
    Evidence: .sisyphus/evidence/task-3-span-model-fields.txt
  ```

  **Commit**: YES
  - Message: `feat(models): add enterprise ORM db models`
  - Files: `db_models/*.go, generate/main.go`

- [x] 4. gRPC Auth Interceptor

  **What to do**:
  - Create `server/middleware/auth.go`:
    ```go
    package middleware

    import (
        "context"
        "os"
        
        "google.golang.org/grpc"
        "google.golang.org/grpc/codes"
        "google.golang.org/grpc/metadata"
        "google.golang.org/grpc/status"
    )

    func APIKeyInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
        expectedKey := os.Getenv("TRACER_API_KEY")
        if expectedKey == "" {
            return handler(ctx, req) // No key configured, skip auth
        }
        
        md, ok := metadata.FromIncomingContext(ctx)
        if !ok {
            return nil, status.Errorf(codes.Unauthenticated, "missing metadata")
        }
        
        keys := md.Get("x-api-key")
        if len(keys) == 0 {
            return nil, status.Errorf(codes.Unauthenticated, "missing API key")
        }
        
        if keys[0] != expectedKey {
            return nil, status.Errorf(codes.Unauthenticated, "invalid API key")
        }
        
        return handler(ctx, req)
    }
    ```

  **Must NOT do**:
  - Don't implement multiple key support or key rotation
  - Don't add rate limiting
  - Don't add TLS/mTLS (out of scope)

  **Recommended Agent Profile**:
  - **Category**: `quick`
    - Reason: Single file, straightforward gRPC interceptor pattern
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 1 (with Tasks 1, 2, 3)
  - **Blocks**: Task 13
  - **Blocked By**: None

  **References**:
  **Pattern References**:
  - gRPC interceptor pattern: `grpc.ChainUnaryInterceptor()` usage with `grpc.UnaryServerInterceptor` signature
  - Metadata extraction: `metadata.FromIncomingContext(ctx)` returns `(metadata.MD, bool)`
  - Error return: `status.Errorf(codes.Unauthenticated, "message")` for auth failures

  **Acceptance Criteria**:
  - [ ] `server/middleware/auth.go` implements `grpc.UnaryServerInterceptor`
  - [ ] Reads API key from `TRACER_API_KEY` env var
  - [ ] Validates `x-api-key` from gRPC metadata
  - [ ] Returns `codes.Unauthenticated` on missing/invalid key
  - [ ] Passes through when no env var set

  **QA Scenarios:**

  ```
  Scenario: Verify auth interceptor compiles
    Tool: Bash
    Preconditions: go.mod has grpc dependencies
    Steps:
      1. Run: go build ./server/middleware/...
      2. Check exit code is 0
    Expected Result: Build succeeds
    Failure Indicators: Compilation errors
    Evidence: .sisyphus/evidence/task-4-auth-compile.txt

  Scenario: Verify auth logic patterns
    Tool: Bash
    Preconditions: server/middleware/auth.go exists
    Steps:
      1. Run: grep -c "TRACER_API_KEY\|x-api-key\|Unauthenticated\|metadata.FromIncomingContext" server/middleware/auth.go
    Expected Result: At least 4 matches (env var, header name, error code, metadata extraction)
    Failure Indicators: Count < 4
    Evidence: .sisyphus/evidence/task-4-auth-patterns.txt
  ```

  **Commit**: YES
  - Message: `feat(server): add gRPC auth interceptor`
  - Files: `server/middleware/auth.go`

- [x] 5. Proto Code Generation

  **What to do**:
  - Install protoc plugins: `go install google.golang.org/protobuf/cmd/protoc-gen-go@latest` and `go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest`
  - Update Makefile `proto` target to run protoc with:
    ```
    protoc --proto_path=proto \
      --go_out=gen --go_opt=paths=source_relative \
      --go-grpc_out=gen --go-grpc_opt=paths=source_relative \
      proto/common.proto proto/ingest.proto proto/query.proto
    ```
  - Run `make proto` to generate Go code into `gen/` directory
  - Verify generated files: `gen/tracerv1/common.pb.go`, `gen/tracerv1/ingest.pb.go`, `gen/tracerv1/ingest_grpc.pb.go`, `gen/tracerv1/query.pb.go`, `gen/tracerv1/query_grpc.pb.go`
  - Create `gen/doc.go` with package documentation

  **Must NOT do**:
  - Don't modify generated files
  - Don't implement any server or client logic

  **Recommended Agent Profile**:
  - **Category**: `quick`
    - Reason: Running code generation tools and verifying output
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 2 (with Tasks 6, 7, 8)
  - **Blocks**: Tasks 9, 10, 11
  - **Blocked By**: Tasks 1, 2

  **References**:
  **External References**:
  - gRPC Go code generation: `https://grpc.io/docs/languages/go/quickstart/` — protoc-gen-go and protoc-gen-go-grpc installation and usage
  - Proto package: `proto/common.proto`, `proto/ingest.proto`, `proto/query.proto` — source files to generate from

  **Acceptance Criteria**:
  - [ ] `make proto` runs without errors
  - [ ] Generated files exist in `gen/tracerv1/`
  - [ ] `gen/tracerv1/ingest_grpc.pb.go` contains IngestServiceServer and IngestServiceClient interfaces
  - [ ] `gen/tracerv1/query_grpc.pb.go` contains QueryServiceServer and QueryServiceClient interfaces
  - [ ] `gen/tracerv1/common.pb.go` contains Span, Process, LogEntry, SpanStatus types

  **QA Scenarios:**

  ```
  Scenario: Verify proto generation succeeds
    Tool: Bash
    Preconditions: Tasks 1 and 2 complete, protoc and plugins installed
    Steps:
      1. Run: make proto 2>&1
      2. Check exit code is 0
      3. Run: ls gen/tracerv1/*.go | wc -l
    Expected Result: At least 5 generated .go files (common.pb.go, ingest.pb.go, ingest_grpc.pb.go, query.pb.go, query_grpc.pb.go)
    Failure Indicators: protoc errors, fewer than 5 files
    Evidence: .sisyphus/evidence/task-5-proto-gen-verify.txt

  Scenario: Verify generated gRPC interfaces
    Tool: Bash
    Preconditions: Generated files exist
    Steps:
      1. Run: grep -c "IngestServiceServer\|IngestServiceClient\|ReportSpans\|RegisterProcess" gen/tracerv1/ingest_grpc.pb.go
      2. Run: grep -c "QueryServiceServer\|QueryServiceClient\|GetTrace\|ListTraces\|GetSpan\|ListProcesses\|GetProcess" gen/tracerv1/query_grpc.pb.go
    Expected Result: IngestService has 2 RPCs, QueryService has 5 RPCs
    Failure Indicators: Missing interface definitions
    Evidence: .sisyphus/evidence/task-5-grpc-interfaces.txt
  ```

  **Commit**: YES
  - Message: `feat(proto): generate Go gRPC code`
  - Files: `gen/*.go, Makefile`

- [x] 6. Enterprise ORM Code Generation

  **What to do**:
  - Run `go run generate/main.go` to trigger enterprise ORM code generation
  - Verify generated files in `models/`:
    - `models/process.go` — Process model with CRUD methods
    - `models/process_predicates.go` — Filter/predicate methods for Process
    - `models/span.go` — Span model with CRUD methods
    - `models/span_predicates.go` — Filter/predicate methods for Span
    - `models/client.go` — Database client with connection setup
  - Verify the generated code compiles: `go build ./models/...`

  **Must NOT do**:
  - Don't modify generated files manually
  - Don't implement custom query methods (use generated predicates)

  **Recommended Agent Profile**:
  - **Category**: `quick`
    - Reason: Running code generation and verifying output
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 2 (with Tasks 5, 7, 8)
  - **Blocks**: Tasks 9, 10
  - **Blocked By**: Tasks 1, 3

  **References**:
  **Pattern References**:
  - Enterprise ORM generation: `https://github.com/MrSametBurgazoglu/enterprise/blob/34c896a3bc009ac7dfbf418671dc9c0298c78c6e/tests/models/client.go` — Expected output structure and client initialization pattern
  - Generated model pattern: `https://github.com/MrSametBurgazoglu/enterprise/blob/34c896a3bc009ac7dfbf418671dc9c0298c78c6e/tests/models/account.go` — Active record methods (Create, Get, Update, Delete, Set*, Get*)
  - Generated predicates: `https://github.com/MrSametBurgazoglu/enterprise/blob/34c896a3bc009ac7dfbf418671dc9c0298c78c6e/tests/models/account_predicates.go` — Filter methods (Is*Equal, Is*NotEqual, *GreaterThan, etc.)

  **Acceptance Criteria**:
  - [ ] `models/process.go` exists with Process CRUD methods
  - [ ] `models/span.go` exists with Span CRUD methods
  - [ ] `models/client.go` exists with database client and connection setup
  - [ ] `go build ./models/...` succeeds

  **QA Scenarios:**

  ```
  Scenario: Verify ORM code generation succeeds
    Tool: Bash
    Preconditions: Tasks 1 and 3 complete, enterprise dependency available
    Steps:
      1. Run: go run generate/main.go 2>&1
      2. Check exit code is 0
      3. Run: ls models/*.go | wc -l
      4. Run: go build ./models/...
    Expected Result: Generation succeeds, at least 5 .go files in models/, build passes
    Failure Indicators: Generation error, build failure
    Evidence: .sisyphus/evidence/task-6-orm-gen-verify.txt

  Scenario: Verify generated Span model has expected methods
    Tool: Bash
    Preconditions: models/span.go exists
    Steps:
      1. Run: grep -c "func.*SetTraceID\|func.*SetSpanID\|func.*SetOperation\|func.*Create\|func.*Get\|func.*Where" models/span.go
    Expected Result: At least 6 key methods found
    Failure Indicators: Missing critical methods
    Evidence: .sisyphus/evidence/task-6-span-methods.txt
  ```

  **Commit**: YES
  - Message: `feat(models): generate enterprise ORM models`
  - Files: `models/*.go`

- [x] 7. In-Memory Cache Implementation

  **What to do**:
  - Create `server/cache/cache.go` with a thread-safe in-memory cache:
    ```go
    package cache

    type CacheItem struct {
        Value      interface{}
        ExpireAt   time.Time
    }

    type Cache struct {
        mu       sync.RWMutex
        items    map[string]CacheItem
        ttl      time.Duration
        maxItems int
    }
    ```
  - Implement methods:
    - `NewCache(ttl time.Duration, maxItems int) *Cache` — constructor with 7-day TTL, 100K max items
    - `Set(key string, value interface{})` — store item with TTL
    - `Get(key string) (interface{}, bool)` — retrieve item, check expiration on read (lazy TTL)
    - `Delete(key string)` — remove item
    - `GetByPrefix(prefix string) []interface{}` — retrieve all items matching a key prefix (e.g., `trace:` prefix for all spans in a trace)
    - `StartCleanup(interval time.Duration)` — background goroutine that periodically removes expired items
    - `Stop()` — stop cleanup goroutine
  - Key conventions:
    - Span by ID: `span:{spanID}`
    - Spans by traceID: `trace:{traceID}` → stores `[]string` of span IDs
    - Process by ID: `process:{processID}`
    - Process by serviceName: `service:{serviceName}` → stores process ID
  - Create `server/cache/cache_test_manual.go` if needed for manual verification (but NO unit tests per requirements)

  **Must NOT do**:
  - Don't use `sync.Map` (use `map[string]CacheItem` + `sync.RWMutex` for better write performance control)
  - Don't implement LRU eviction (use max-items with random eviction or reject new items when full)
  - Don't add Redis or external cache dependencies

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
    - Reason: Concurrent data structure with background goroutines, needs careful implementation
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 2 (with Tasks 5, 6, 8)
  - **Blocks**: Tasks 9, 10
  - **Blocked By**: Task 1

  **References**:
  **Pattern References**:
  - Go sync.RWMutex pattern: Standard Go concurrency pattern for read-heavy caches
  - Context cancellation: Use `context.WithCancel` for cleanup goroutine shutdown

  **Acceptance Criteria**:
  - [ ] `server/cache/cache.go` implements all listed methods
  - [ ] Thread-safe (uses `sync.RWMutex`)
  - [ ] Lazy TTL checking on `Get`
  - [ ] Background cleanup goroutine with stop mechanism
  - [ ] `go build ./server/cache/...` succeeds

  **QA Scenarios:**

  ```
  Scenario: Verify cache compiles and basic operations work
    Tool: Bash
    Preconditions: server/cache/cache.go exists
    Steps:
      1. Run: go build ./server/cache/...
      2. Create a small Go program that: creates cache, sets item, gets item, deletes item
      3. Run: cat > /tmp/cache_verify.go << 'EOF'
         package main
         import (
             "fmt"
             "time"
             "github.com/MrSametBurgazoglu/tracer/server/cache"
         )
         func main() {
             c := cache.NewCache(7*24*time.Hour, 100000)
             c.Set("test-key", "test-value")
             val, ok := c.Get("test-key")
             fmt.Printf("Set/Get: ok=%v val=%v\n", ok, val)
             c.Delete("test-key")
             _, ok = c.Get("test-key")
             fmt.Printf("After Delete: ok=%v (expected false)\n", ok)
         }
         EOF
      4. Run: go run /tmp/cache_verify.go
    Expected Result: "Set/Get: ok=true val=test-value" and "After Delete: ok=false"
    Failure Indicators: Compilation error, wrong values, panic
    Evidence: .sisyphus/evidence/task-7-cache-verify.txt

  Scenario: Verify TTL expiration works
    Tool: Bash
    Preconditions: cache compiles
    Steps:
      1. Create a Go program that sets item with 1ms TTL, waits 10ms, tries to get
      2. Run and verify Get returns false after expiration
    Expected Result: Item expired and not found
    Failure Indicators: Item still present after TTL
    Evidence: .sisyphus/evidence/task-7-cache-ttl.txt
  ```

  **Commit**: YES
  - Message: `feat(server): implement in-memory cache`
  - Files: `server/cache/*.go`

- [x] 8. Client SDK Core Types and Config

  **What to do**:
  - Create `client/config.go`:
    ```go
    package client

    type Config struct {
        ServerAddr    string        // e.g., "localhost:4317"
        APIKey        string        // API key for authentication
        ServiceName   string        // Name of the service using this client
        Host          string        // Hostname of the service
        BatchSize     int           // Max spans per batch (default: 100)
        FlushInterval time.Duration // Flush interval (default: 5s)
        MaxBufferSize int           // Max spans in buffer before dropping (default: 10000)
        Tags          map[string]string // Default tags added to all spans
    }

    func DefaultConfig() *Config {
        return &Config{
            ServerAddr:    "localhost:4317",
            BatchSize:     100,
            FlushInterval: 5 * time.Second,
            MaxBufferSize: 10000,
            Tags:          make(map[string]string),
        }
    }
    ```
  - Create `client/span.go` — Span interface and types:
    ```go
    type SpanStatus int

    const (
        StatusUnset SpanStatus = iota
        StatusOK
        StatusError
    )

    type LogEntry struct {
        Timestamp time.Time
        Message   string
        Fields    map[string]string
    }

    type Span struct {
        traceID      string
        spanID       string
        parentSpanID string
        operation    string
        startTime    time.Time
        duration     time.Duration
        tags         map[string]string
        status       SpanStatus
        logs         []LogEntry
        jsonData     map[string]interface{}
        finished     bool
    }
    ```
  - Span methods (stubs for now, implemented in Task 11):
    - `TraceID()`, `SpanID()`, `Operation()`, `Status()`, `Tags()`, `Logs()`, `JSONData()`
    - `SetTag(key, value string)`, `SetStatus(status SpanStatus)`, `AddLog(message string, fields map[string]string)`, `SetJSON(data map[string]interface{})`, `Finish()`

  **Must NOT do**:
  - Don't implement the gRPC reporter (Task 12)
  - Don't implement context propagation or Inject/Extract
  - Don't auto-instrument anything

  **Recommended Agent Profile**:
  - **Category**: `quick`
    - Reason: Data types and configuration structs, straightforward
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 2 (with Tasks 5, 6, 7)
  - **Blocks**: Tasks 11, 12
  - **Blocked By**: Tasks 1, 5 (needs proto types for conversion)

  **References**:
  **External References**:
  - Proto Span type: `gen/tracerv1/common.pb.go` — Target proto Span for conversion, field names must match

  **Acceptance Criteria**:
  - [ ] `client/config.go` defines Config struct with all fields and DefaultConfig()
  - [ ] `client/span.go` defines Span struct with all fields and accessor methods
  - [ ] `go build ./client/...` succeeds
  - [ ] Span has methods: TraceID, SpanID, Operation, SetTag, SetStatus, AddLog, SetJSON, Finish

  **QA Scenarios:**

  ```
  Scenario: Verify client types compile
    Tool: Bash
    Preconditions: client/config.go and client/span.go exist
    Steps:
      1. Run: go build ./client/...
    Expected Result: Build succeeds
    Failure Indicators: Compilation errors
    Evidence: .sisyphus/evidence/task-8-client-types-verify.txt

  Scenario: Verify Config defaults
    Tool: Bash
    Preconditions: client package compiles
    Steps:
      1. Create a Go program that calls DefaultConfig() and prints values
      2. Verify BatchSize=100, FlushInterval=5s, MaxBufferSize=10000
    Expected Result: All defaults match specification
    Failure Indicators: Wrong default values
    Evidence: .sisyphus/evidence/task-8-config-defaults.txt
  ```

  **Commit**: YES
  - Message: `feat(client): add core types and config`
  - Files: `client/config.go, client/span.go`

- [x] 9. Server Ingest Service

  **What to do**:
  - Create `server/service/ingest.go` implementing `IngestServiceServer` from generated proto:
    ```go
    type IngestService struct {
        tracerv1.UnimplementedIngestServiceServer
        db    models.IDatabase   // Enterprise ORM client
        cache *cache.Cache       // In-memory cache
    }
    ```
  - Implement `ReportSpans(ctx, *tracerv1.ReportSpansRequest)`:
    1. Extract process from request
    2. For each span in request:
       a. Create Span model via enterprise ORM: `models.NewSpan(ctx, db)`
       b. Set fields: TraceID, SpanID, ParentSpanID, Operation, StartTime, DurationNs, Tags (JSON), Status, Logs (JSON), JsonData (JSON), ProcessID
       c. Call `span.Create()` to persist to PostgreSQL
       d. Update cache: `cache.Set("span:{spanID}", spanData)`, add to `cache:{trace:{traceID}}` list
    3. Auto-register process if not seen before (check cache first, then DB, then create)
    4. Return `ReportSpansResponse{AcceptedCount: len(spans)}`
    5. Write to PostgreSQL first, then update cache. Log warning on cache failure, don't fail request.
  - Implement `RegisterProcess(ctx, *tracerv1.RegisterProcessRequest)`:
    1. Create Process model via enterprise ORM
    2. Set fields: ServiceName, Host, Tags
    3. Call `process.Create()` to persist
    4. Update cache: `cache.Set("process:{id}", processData)`, `cache.Set("service:{serviceName}", id)`
    5. Return `RegisterProcessResponse{ProcessId: id}`

  **Must NOT do**:
  - Don't validate span size limits (v1, keep it simple)
  - Don't implement batching at DB level (one insert per span for now)
  - Don't add span deduplication

  **Recommended Agent Profile**:
  - **Category**: `deep`
    - Reason: Core business logic — spans are the heart of the system, needs careful implementation with ORM and cache interaction
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 3 (with Tasks 10, 11, 12)
  - **Blocks**: Task 13
  - **Blocked By**: Tasks 5, 6, 7

  **References**:
  **Pattern References**:
  - Enterprise ORM Create: `https://github.com/MrSametBurgazoglu/enterprise/blob/34c896a3bc009ac7dfbf418671dc9c0298c78c6e/tests/create_test.go` — Pattern: `model.SetDefaults().SetField(value)` then `model.Create()`
  - Enterprise ORM Get with filter: `https://github.com/MrSametBurgazoglu/enterprise/blob/34c896a3bc009ac7dfbf418671dc9c0298c78c6e/tests/get_test.go` — Pattern: `model.Where(model.IsFieldEqual(value))` then `model.Get()`
  - Enterprise ORM List: `https://github.com/MrSametBurgazoglu/enterprise/blob/34c896a3bc009ac7dfbf418671dc9c0298c78c6e/tests/models/account.go` L609-620 — Pattern: `list.Where(...)`, `list.List()`, iterate `list.Items`
  - Enterprise ORM NotFoundError: `client.NotFoundError` — check with `errors.Is(err, client.NotFoundError)`
  
  **API/Type References**:
  - Generated proto types: `gen/tracerv1/common.pb.go` (Span, Process, LogEntry, SpanStatus)
  - Generated gRPC interfaces: `gen/tracerv1/ingest_grpc.pb.go` (IngestServiceServer)
  - Generated ORM models: `models/span.go`, `models/process.go` — CRUD methods
  - Cache interface: `server/cache/cache.go` — Set, Get, Delete methods

  **Acceptance Criteria**:
  - [ ] `IngestService` implements `tracerv1.IngestServiceServer`
  - [ ] `ReportSpans` persists spans to PostgreSQL via enterprise ORM
  - [ ] `ReportSpans` updates in-memory cache after DB write
  - [ ] `ReportSpans` auto-registers unknown processes
  - [ ] `RegisterProcess` creates and persists process
  - [ ] `go build ./server/...` succeeds

  **QA Scenarios:**

  ```
  Scenario: Report spans and verify persistence
    Tool: Bash (grpcurl)
    Preconditions: PostgreSQL running, server started with valid DATABASE_URL and TRACER_API_KEY
    Steps:
      1. Start server: TRACER_API_KEY=testkey DATABASE_URL=postgres://... go run server/main.go &
      2. Wait 2 seconds for startup
      3. Register process via grpcurl:
         grpcurl -plaintext -H "x-api-key: testkey" -d '{"process": {"service_name": "test-svc", "host": "localhost"}}' localhost:4317 tracerv1.IngestService/RegisterProcess
      4. Report spans via grpcurl:
         grpcurl -plaintext -H "x-api-key: testkey" -d '{"process": {"service_name": "test-svc", "host": "localhost"}, "spans": [{"trace_id": "trace-1", "span_id": "span-1", "operation": "GET /api", "start_time": "2026-01-01T00:00:00Z", "duration_ns": 1000000, "status": "OK"}]}' localhost:4317 tracerv1.IngestService/ReportSpans
      5. Verify response contains accepted_count: 1
      6. Query PostgreSQL: psql $DATABASE_URL -c "SELECT trace_id, operation FROM span WHERE trace_id='trace-1';"
    Expected Result: Span persisted in PostgreSQL with correct trace_id and operation
    Failure Indicators: gRPC error, no rows in DB, wrong field values
    Evidence: .sisyphus/evidence/task-9-ingest-persist.txt

  Scenario: Report spans with invalid API key
    Tool: Bash (grpcurl)
    Preconditions: Server running with TRACER_API_KEY=testkey
    Steps:
      1. grpcurl -plaintext -H "x-api-key: wrongkey" -d '{"process": {"service_name": "test"}, "spans": []}' localhost:4317 tracerv1.IngestService/ReportSpans
    Expected Result: gRPC error with code Unauthenticated
    Failure Indicators: Request succeeds with wrong key
    Evidence: .sisyphus/evidence/task-9-auth-reject.txt
  ```

  **Commit**: YES
  - Message: `feat(server): implement ingest service`
  - Files: `server/service/ingest.go`

- [x] 10. Server Query Service

  **What to do**:
  - Create `server/service/query.go` implementing `QueryServiceServer` from generated proto:
    ```go
    type QueryService struct {
        tracerv1.UnimplementedQueryServiceServer
        db    models.IDatabase
        cache *cache.Cache
    }
    ```
  - Implement query methods — check cache first, fallback to PostgreSQL:
    - `GetTrace(ctx, *tracerv1.GetTraceRequest)`:
      1. Check cache for `trace:{traceID}` → get span IDs
      2. For each span ID, check cache `span:{spanID}`
      3. For cache misses, query PostgreSQL: `spanList.Where(spanList.IsTraceIDEqual(traceID))`, `spanList.List()`
      4. Return all spans for trace
    - `ListTraces(ctx, *tracerv1.ListTracesRequest)`:
      1. Build query with optional filters: service_name (via Process join), time range (StartTime filters), operation_name, status
      2. Use enterprise ORM predicates: `spanList.Where(...)`, `spanList.Paging(offset, pageSize)`
      3. Return distinct traceIDs with pagination
    - `GetSpan(ctx, *tracerv1.GetSpanRequest)`:
      1. Check cache `span:{spanID}` first
      2. Cache miss → PostgreSQL: `span.Where(span.IsSpanIDEqual(spanID))`, `span.Get()`
      3. Return span + associated process
    - `ListProcesses(ctx, *tracerv1.ListProcessesRequest)`:
      1. Check cache for `process:*` prefix
      2. Fallback to PostgreSQL: `processList.List()` with pagination
    - `GetProcess(ctx, *tracerv1.GetProcessRequest)`:
      1. Check cache `process:{processID}`
      2. Fallback to PostgreSQL: `process.Where(process.IsIDEqual(processID))`, `process.Get()`
  - For all methods: convert enterprise ORM models to proto types before returning
  - Implement pagination using `page_size` + `page_token` (token = base64 encoded offset)

  **Must NOT do**:
  - Don't implement streaming responses
  - Don't add mutation operations (read-only service)
  - Don't implement complex aggregations (v1)

  **Recommended Agent Profile**:
  - **Category**: `deep`
    - Reason: Multiple query patterns with cache/DB fallback, pagination, and type conversion — needs careful orchestration
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 3 (with Tasks 9, 11, 12)
  - **Blocks**: Task 13
  - **Blocked By**: Tasks 5, 6, 7

  **References**:
  **Pattern References**:
  - Enterprise ORM List with filter: `https://github.com/MrSametBurgazoglu/enterprise/blob/34c896a3bc009ac7dfbf418671dc9c0298c78c6e/tests/get_test.go` — Pattern: `list.Where(...)`, `list.Paging(offset, limit)`, `list.List()`, iterate `list.Items`
  - Enterprise ORM relation loading: `https://github.com/MrSametBurgazoglu/enterprise/blob/34c896a3bc009ac7dfbf418671dc9c0298c78c6e/tests/get_test.go` L44-71 — Pattern: `test.WithSpanList(func(spanList) { ... })` for loading relations in single query
  - Enterprise ORM predicates: `models/span_predicates.go` — Use generated `IsTraceIDEqual()`, `IsSpanIDEqual()`, etc.
  - Enterprise ORM paging: `list.Paging(offset, limit)` — offset/limit pagination
  - Enterprise ORM ordering: `list.Order("field")`, `list.OrderDesc("field")`
  - Cache interface: `server/cache/cache.go` — Get, GetByPrefix methods

  **API/Type References**:
  - Generated gRPC interfaces: `gen/tracerv1/query_grpc.pb.go` (QueryServiceServer)
  - Generated proto types: `gen/tracerv1/common.pb.go` (response types)
  - Generated ORM models: `models/span.go`, `models/process.go` — Get, List, Where methods

  **Acceptance Criteria**:
  - [ ] `QueryService` implements `tracerv1.QueryServiceServer`
  - [ ] All 5 RPCs implemented: GetTrace, ListTraces, GetSpan, ListProcesses, GetProcess
  - [ ] Cache-first read strategy (check cache, fallback to PostgreSQL)
  - [ ] Pagination implemented for list operations
  - [ ] `go build ./server/...` succeeds

  **QA Scenarios:**

  ```
  Scenario: Query trace by ID after ingestion
    Tool: Bash (grpcurl)
    Preconditions: Server running, at least one trace ingested (from Task 9 QA)
    Steps:
      1. grpcurl -plaintext -H "x-api-key: testkey" -d '{"trace_id": "trace-1"}' localhost:4317 tracerv1.QueryService/GetTrace
      2. Verify response contains spans with trace_id "trace-1"
    Expected Result: Returns span with correct trace_id, operation, status
    Failure Indicators: Empty response, wrong data, gRPC error
    Evidence: .sisyphus/evidence/task-10-query-trace.txt

  Scenario: List traces with filter
    Tool: Bash (grpcurl)
    Preconditions: Server running with ingested data
    Steps:
      1. grpcurl -plaintext -H "x-api-key: testkey" -d '{"service_name": "test-svc", "page_size": 10}' localhost:4317 tracerv1.QueryService/ListTraces
      2. Verify response contains trace_ids
    Expected Result: Returns list of trace IDs matching the service name filter
    Failure Indicators: Empty list or gRPC error
    Evidence: .sisyphus/evidence/task-10-list-traces.txt

  Scenario: Query non-existent trace
    Tool: Bash (grpcurl)
    Preconditions: Server running
    Steps:
      1. grpcurl -plaintext -H "x-api-key: testkey" -d '{"trace_id": "nonexistent"}' localhost:4317 tracerv1.QueryService/GetTrace
    Expected Result: Returns empty spans list (not an error)
    Failure Indicators: gRPC internal error
    Evidence: .sisyphus/evidence/task-10-query-notfound.txt
  ```

  **Commit**: YES
  - Message: `feat(server): implement query service`
  - Files: `server/service/query.go`

- [x] 11. Client Span Lifecycle

  **What to do**:
  - Implement full Span lifecycle in `client/span.go`:
    ```go
    func NewSpan(operation string, config *Config) *Span {
        return &Span{
            traceID:   uuid.New().String(),
            spanID:    uuid.New().String(),
            operation: operation,
            startTime: time.Now(),
            status:    StatusUnset,
            tags:      make(map[string]string),
            logs:      make([]LogEntry, 0),
        }
    }

    func NewChildSpan(parent *Span, operation string, config *Config) *Span {
        return &Span{
            traceID:      parent.traceID,
            spanID:       uuid.New().String(),
            parentSpanID: parent.spanID,
            operation:    operation,
            startTime:    time.Now(),
            status:       StatusUnset,
            tags:         make(map[string]string),
            logs:         make([]LogEntry, 0),
        }
    }
    ```
  - Implement methods:
    - `SetTag(key, value string) *Span` — add/update tag (returns self for chaining)
    - `SetStatus(status SpanStatus) *Span` — set span status
    - `AddLog(message string, fields map[string]string) *Span` — add timestamped log entry
    - `SetJSON(data map[string]interface{}) *Span` — set arbitrary JSON data
    - `Finish() error` — record duration, mark finished, add to reporter buffer
    - `ToProto() *tracerv1.Span` — convert to proto Span for gRPC transmission
  - Implement `ToProto()` conversion:
    - Map Span fields to `tracerv1.Span` proto message
    - Convert `time.Time` to `timestamppb.Timestamp`
    - Convert tags to `map<string, string>`
    - Convert logs to `[]*tracerv1.LogEntry`
    - Convert status enum
    - Convert jsonData to JSON string

  **Must NOT do**:
  - Don't auto-propagate context
  - Don't auto-instrument HTTP/gRPC calls
  - Don't add span kind or links

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
    - Reason: Core client API that developers interact with — needs clean ergonomics and correct proto conversion
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 3 (with Tasks 9, 10, 12)
  - **Blocks**: Tasks 12, 14
  - **Blocked By**: Tasks 5, 8

  **References**:
  **API/Type References**:
  - Proto Span type: `gen/tracerv1/common.pb.go` — Target proto type for `ToProto()` conversion. Fields: TraceId, SpanId, ParentSpanId, Operation, StartTime (timestamppb), DurationNs, Tags (map), Status (enum), Logs ([]LogEntry), JsonData (string)
  - Proto LogEntry: `gen/tracerv1/common.pb.go` — Timestamp, Message, Fields
  - Client types: `client/config.go`, `client/span.go` — Config and Span struct definitions from Task 8

  **Acceptance Criteria**:
  - [ ] `NewSpan()` creates span with UUID traceID and spanID
  - [ ] `NewChildSpan()` creates span with parent's traceID and parentSpanID set
  - [ ] `SetTag`, `SetStatus`, `AddLog`, `SetJSON` all work with method chaining
  - [ ] `Finish()` records duration and marks span as finished
  - [ ] `ToProto()` converts all fields to proto format correctly
  - [ ] `go build ./client/...` succeeds

  **QA Scenarios:**

  ```
  Scenario: Verify span creation and field setting
    Tool: Bash
    Preconditions: client package compiles
    Steps:
      1. Create a Go program:
         - Create span: NewSpan("GET /api", config)
         - Set tags: span.SetTag("http.method", "GET").SetTag("http.url", "/api")
         - Set status: span.SetStatus(StatusOK)
         - Add log: span.AddLog("cache miss", map[string]string{"key": "user-1"})
         - Finish: span.Finish()
         - Print: traceID, spanID, operation, status, tags, duration
      2. Run: go run /tmp/span_verify.go
    Expected Result: All fields set correctly, duration > 0, status is OK
    Failure Indicators: Missing fields, zero duration, wrong status
    Evidence: .sisyphus/evidence/task-11-span-lifecycle.txt

  Scenario: Verify child span has correct parent reference
    Tool: Bash
    Preconditions: client package compiles
    Steps:
      1. Create parent span and child span with NewChildSpan()
      2. Verify child.traceID == parent.traceID
      3. Verify child.parentSpanID == parent.spanID
      4. Verify child.spanID != parent.spanID
    Expected Result: Child correctly references parent
    Failure Indicators: Wrong trace ID, missing parent reference
    Evidence: .sisyphus/evidence/task-11-child-span.txt
  ```

  **Commit**: YES
  - Message: `feat(client): implement span lifecycle`
  - Files: `client/span.go`

- [x] 12. Client Batched Reporter

  **What to do**:
  - Create `client/reporter.go` — batched span reporter:
    ```go
    type Reporter struct {
        config     *Config
        client     tracerv1.IngestServiceClient
        buffer     []*Span
        mu         sync.Mutex
        done       chan struct{}
        wg         sync.WaitGroup
    }
    ```
  - Implement:
    - `NewReporter(config *Config) (*Reporter, error)`:
      1. Create gRPC connection: `grpc.NewClient(config.ServerAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))`
      2. Create IngestServiceClient
      3. Start background flush goroutine
    - `Add(span *Span)`:
      1. Lock mutex
      2. If buffer full (len >= MaxBufferSize): drop oldest span, log warning
      3. Append span to buffer
      4. If buffer >= BatchSize: trigger immediate flush
      5. Unlock mutex
    - `Flush() error`:
      1. Lock mutex, swap buffer with empty slice, unlock
      2. If no spans to send, return nil
      3. Convert spans to proto: collect into `ReportSpansRequest`
      4. Create Process proto from config (ServiceName, Host, Tags)
      5. Call `client.ReportSpans(ctx, req)` with gRPC metadata `x-api-key`
      6. On failure: retry with exponential backoff (3 retries: 1s, 2s, 4s)
      7. On all retries failed: log error, drop spans
    - `Close()`:
      1. Signal done channel
      2. Final flush
      3. Close gRPC connection
      4. Wait for goroutines
    - Background goroutine:
      1. Ticker at `config.FlushInterval`
      2. On tick: call `Flush()`
      3. On `done` channel: return

  **Must NOT do**:
  - Don't implement persistent buffer (spans lost on crash is acceptable for v1)
  - Don't add compression
  - Don't implement backpressure to caller (drop strategy is fine)

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
    - Reason: Concurrent goroutine management, retry logic, gRPC client interaction
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 3 (with Tasks 9, 10, 11)
  - **Blocks**: Task 14
  - **Blocked By**: Tasks 8, 11

  **References**:
  **API/Type References**:
  - gRPC client interface: `gen/tracerv1/ingest_grpc.pb.go` — IngestServiceClient, ReportSpans method
  - Proto types: `gen/tracerv1/common.pb.go` — Span, Process types for request construction
  - Client types: `client/config.go` — Config struct with ServerAddr, APIKey, BatchSize, etc.
  - Client Span: `client/span.go` — Span.ToProto() for conversion

  **Acceptance Criteria**:
  - [ ] `NewReporter` creates gRPC connection and starts flush goroutine
  - [ ] `Add` buffers spans and triggers flush at BatchSize
  - [ ] `Flush` sends batched spans via gRPC with retry logic
  - [ ] `Close` performs final flush and cleans up
  - [ ] Spans dropped with warning when buffer exceeds MaxBufferSize
  - [ ] gRPC metadata includes `x-api-key` header
  - [ ] `go build ./client/...` succeeds

  **QA Scenarios:**

  ```
  Scenario: Verify reporter batches and sends spans
    Tool: Bash
    Preconditions: Server running, client compiles
    Steps:
      1. Create a Go program:
         - Create config with ServerAddr=localhost:4317, APIKey=testkey, BatchSize=2
         - Create reporter
         - Create 5 spans, add to reporter
         - Close reporter (triggers final flush)
      2. Run and verify no errors
      3. Query server to verify all 5 spans received
    Expected Result: All 5 spans persisted on server
    Failure Indicators: gRPC errors, missing spans
    Evidence: .sisyphus/evidence/task-12-reporter-batch.txt

  Scenario: Verify retry on server unavailable
    Tool: Bash
    Preconditions: Server NOT running
    Steps:
      1. Create reporter pointing to unavailable server
      2. Add a span, trigger flush
      3. Verify retry attempts happen (log output)
      4. Verify program doesn't hang (drops after retries)
    Expected Result: Error logged, spans dropped, program exits cleanly
    Failure Indicators: Program hangs, panic
    Evidence: .sisyphus/evidence/task-12-reporter-retry.txt
  ```

  **Commit**: YES
  - Message: `feat(client): implement batched reporter`
  - Files: `client/reporter.go`

- [x] 13. Server Main Binary

  **What to do**:
  - Create `server/main.go`:
    ```go
    func main() {
        // 1. Load config from env
        apiKey := os.Getenv("TRACER_API_KEY")
        dbURL := os.Getenv("DATABASE_URL")
        grpcPort := os.Getenv("GRPC_PORT")
        if grpcPort == "" { grpcPort = "4317" }
        
        // 2. Initialize PostgreSQL connection via enterprise ORM
        db, err := models.NewDB(&models.Options{Url: dbURL})
        if err != nil { log.Fatal(err) }
        defer db.Exit()
        
        // 3. Initialize in-memory cache
        cache := cache.NewCache(7*24*time.Hour, 100000)
        cache.StartCleanup(time.Hour)
        defer cache.Stop()
        
        // 4. Create gRPC server with auth interceptor
        srv := grpc.NewServer(
            grpc.ChainUnaryInterceptor(middleware.APIKeyInterceptor),
        )
        
        // 5. Register services
        tracerv1.RegisterIngestServiceServer(srv, service.NewIngestService(db, cache))
        tracerv1.RegisterQueryServiceServer(srv, service.NewQueryService(db, cache))
        
        // 6. Start listening
        lis, err := net.Listen("tcp", ":"+grpcPort)
        if err != nil { log.Fatal(err) }
        log.Printf("Tracer server listening on :%s", grpcPort)
        if err := srv.Serve(lis); err != nil { log.Fatal(err) }
    }
    ```
  - Create `server/service/factory.go` or constructors:
    - `NewIngestService(db models.IDatabase, cache *cache.Cache) *IngestService`
    - `NewQueryService(db models.IDatabase, cache *cache.Cache) *QueryService`

  **Must NOT do**:
  - Don't add TLS configuration (v1 is plaintext)
  - Don't add graceful shutdown (v1, just stop)
  - Don't add health check endpoints

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
    - Reason: Wiring together all components, env config, gRPC server setup
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 4 (with Tasks 14, 15)
  - **Blocks**: Task 15
  - **Blocked By**: Tasks 4, 9, 10

  **References**:
  **Pattern References**:
  - Enterprise ORM DB init: `https://github.com/MrSametBurgazoglu/enterprise/blob/34c896a3bc009ac7dfbf418671dc9c0298c78c6e/tests/models/client.go` — Pattern: `models.NewDB(&models.Options{Url: dbURL})`, `defer db.Exit()`
  - gRPC server setup: `grpc.NewServer(grpc.ChainUnaryInterceptor(...))` — Standard gRPC Go server pattern
  - Auth interceptor: `server/middleware/auth.go` — APIKeyInterceptor function

  **API/Type References**:
  - Ingest service: `server/service/ingest.go` — IngestService struct
  - Query service: `server/service/query.go` — QueryService struct
  - Cache: `server/cache/cache.go` — NewCache, StartCleanup, Stop
  - Generated gRPC registration: `gen/tracerv1/ingest_grpc.pb.go`, `gen/tracerv1/query_grpc.pb.go` — Register*Server functions

  **Acceptance Criteria**:
  - [ ] `server/main.go` reads config from env vars (TRACER_API_KEY, DATABASE_URL, GRPC_PORT)
  - [ ] Initializes PostgreSQL via enterprise ORM
  - [ ] Initializes in-memory cache with cleanup goroutine
  - [ ] Creates gRPC server with auth interceptor
  - [ ] Registers both IngestService and QueryService
  - [ ] Listens on configurable port (default 4317)
  - [ ] `go build ./server/...` succeeds

  **QA Scenarios:**

  ```
  Scenario: Server starts and accepts connections
    Tool: Bash
    Preconditions: PostgreSQL running, DATABASE_URL and TRACER_API_KEY set
    Steps:
      1. Run: TRACER_API_KEY=testkey DATABASE_URL=postgres://user:pass@localhost:5432/tracer go run server/main.go &
      2. Wait 3 seconds
      3. Run: grpcurl -plaintext -H "x-api-key: testkey" localhost:4317 list
      4. Verify both services listed: tracerv1.IngestService, tracerv1.QueryService
      5. Kill server process
    Expected Result: Server starts, both gRPC services discoverable via reflection
    Failure Indicators: Server crash, connection refused, services not listed
    Evidence: .sisyphus/evidence/task-13-server-start.txt

  Scenario: Server rejects connections without API key
    Tool: Bash
    Preconditions: Server running with TRACER_API_KEY=testkey
    Steps:
      1. grpcurl -plaintext -d '{"trace_id": "test"}' localhost:4317 tracerv1.QueryService/GetTrace
    Expected Result: gRPC error Unauthenticated
    Failure Indicators: Request succeeds without key
    Evidence: .sisyphus/evidence/task-13-auth-enforced.txt
  ```

  **Commit**: YES
  - Message: `feat(server): wire server main binary`
  - Files: `server/main.go`

- [x] 14. Client Tracer Entry Point

  **What to do**:
  - Create `client/tracer.go` — main entry point for the client SDK:
    ```go
    type Tracer struct {
        config   *Config
        reporter *Reporter
    }

    func NewTracer(config *Config) (*Tracer, error) {
        reporter, err := NewReporter(config)
        if err != nil {
            return nil, fmt.Errorf("failed to create reporter: %w", err)
        }
        return &Tracer{config: config, reporter: reporter}, nil
    }

    func (t *Tracer) StartSpan(operation string) *Span {
        return NewSpan(operation, t.config)
    }

    func (t *Tracer) StartChildSpan(parent *Span, operation string) *Span {
        return NewChildSpan(parent, operation, t.config)
    }

    func (t *Tracer) Close() error {
        return t.reporter.Close()
    }
    ```
  - Ensure `Span.Finish()` adds itself to the reporter buffer:
    - Span needs a reference to reporter (set when created via Tracer)
    - `Finish()` calls `reporter.Add(span)` after recording duration
  - Update `NewSpan` and `NewChildSpan` to accept reporter reference

  **Must NOT do**:
  - Don't add global singleton tracer
  - Don't add context.Context propagation
  - Don't add OpenTelemetry bridge

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
    - Reason: Public API surface — needs clean ergonomics, correct lifecycle management
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 4 (with Tasks 13, 15)
  - **Blocks**: Task 15
  - **Blocked By**: Tasks 11, 12

  **References**:
  **API/Type References**:
  - Client Span: `client/span.go` — NewSpan, NewChildSpan, Span struct (needs reporter reference update)
  - Client Reporter: `client/reporter.go` — Reporter.Add(), Reporter.Close()
  - Client Config: `client/config.go` — Config struct

  **Acceptance Criteria**:
  - [ ] `NewTracer(config)` creates tracer with reporter
  - [ ] `tracer.StartSpan(operation)` returns new span with reporter reference
  - [ ] `tracer.StartChildSpan(parent, operation)` returns child span
  - [ ] `span.Finish()` adds span to reporter buffer
  - [ ] `tracer.Close()` flushes and closes reporter
  - [ ] `go build ./client/...` succeeds

  **QA Scenarios:**

  ```
  Scenario: Verify tracer creates and reports spans
    Tool: Bash
    Preconditions: Server running
    Steps:
      1. Create a Go program:
         - tracer := NewTracer(&Config{ServerAddr: "localhost:4317", APIKey: "testkey", ServiceName: "my-service"})
         - span := tracer.StartSpan("operation-1")
         - span.SetTag("key", "value")
         - span.Finish()
         - tracer.Close()
      2. Run and verify no errors
    Expected Result: Program runs without errors, span sent to server
    Failure Indicators: gRPC errors, panic
    Evidence: .sisyphus/evidence/task-14-tracer-verify.txt

  Scenario: Verify distributed trace (parent-child spans)
    Tool: Bash
    Preconditions: Server running
    Steps:
      1. Create tracer, parent span, child span
      2. Finish both spans, close tracer
      3. Query server for the trace
      4. Verify both spans share same traceID, child has parent's spanID as parentSpanID
    Expected Result: Both spans in same trace, linked by parentSpanID
    Failure Indicators: Different trace IDs, missing parent reference
    Evidence: .sisyphus/evidence/task-14-distributed-trace.txt
  ```

  **Commit**: YES
  - Message: `feat(client): wire tracer entry point`
  - Files: `client/tracer.go, client/span.go` (updated)

- [x] 15. Example Application

  **What to do**:
  - Create `examples/basic/main.go` demonstrating full tracer usage:
    ```go
    package main

    import (
        "time"
        "github.com/MrSametBurgazoglu/tracer/client"
    )

    func main() {
        // Create tracer
        tracer, err := client.NewTracer(&client.Config{
            ServerAddr:  "localhost:4317",
            APIKey:      "test-key",
            ServiceName: "example-service",
            Host:        "localhost",
            Tags:        map[string]string{"env": "dev", "version": "1.0.0"},
        })
        if err != nil {
            panic(err)
        }
        defer tracer.Close()

        // Create a parent span (simulating an HTTP request)
        parent := tracer.StartSpan("GET /api/users")
        parent.SetTag("http.method", "GET")
        parent.SetTag("http.url", "/api/users")

        // Simulate some work
        time.Sleep(50 * time.Millisecond)

        // Create a child span (simulating a DB query)
        child := tracer.StartChildSpan(parent, "SELECT users")
        child.SetTag("db.system", "postgresql")
        child.SetTag("db.statement", "SELECT * FROM users")

        time.Sleep(20 * time.Millisecond)
        child.SetStatus(client.StatusOK)
        child.Finish()

        // Add a log entry
        parent.AddLog("Processing complete", map[string]string{"user_count": "42"})

        // Set custom JSON data
        parent.SetJSON(map[string]interface{}{
            "response_time_ms": 70,
            "cache_hit":        false,
        })

        parent.SetStatus(client.StatusOK)
        parent.Finish()

        // Allow time for batch flush
        time.Sleep(6 * time.Second)

        println("Traces sent successfully!")
    }
    ```
  - Update `Makefile` `run-example` target to build and run this example
  - Verify the example works end-to-end with a running server

  **Must NOT do**:
  - Don't add complex multi-service examples (keep it simple)
  - Don't demonstrate features that don't exist (auto-instrumentation, sampling, etc.)

  **Recommended Agent Profile**:
  - **Category**: `quick`
    - Reason: Straightforward example code using already-implemented APIs
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 4 (with Tasks 13, 14)
  - **Blocks**: FINAL
  - **Blocked By**: Tasks 13, 14

  **References**:
  **API/Type References**:
  - Client Tracer: `client/tracer.go` — NewTracer, StartSpan, StartChildSpan, Close
  - Client Span: `client/span.go` — SetTag, SetStatus, AddLog, SetJSON, Finish
  - Client Config: `client/config.go` — Config struct with all fields

  **Acceptance Criteria**:
  - [ ] `examples/basic/main.go` demonstrates: create tracer, parent span, child span, tags, status, logs, JSON, finish, close
  - [ ] `go build ./examples/basic/...` succeeds
  - [ ] Example runs without errors when server is available
  - [ ] Example handles server unavailable gracefully (no panic)

  **QA Scenarios:**

  ```
  Scenario: Full end-to-end flow
    Tool: Bash
    Preconditions: PostgreSQL running, server started with TRACER_API_KEY=test-key
    Steps:
      1. Start server: TRACER_API_KEY=test-key DATABASE_URL=postgres://... go run server/main.go &
      2. Wait 2 seconds
      3. Run example: go run examples/basic/main.go
      4. Wait for batch flush (6 seconds)
      5. Query trace: grpcurl -plaintext -H "x-api-key: test-key" -d '{}' localhost:4317 tracerv1.QueryService/ListTraces
      6. Query specific trace: grpcurl -plaintext -H "x-api-key: test-key" -d '{"trace_id": "<trace_id>"}' localhost:4317 tracerv1.QueryService/GetTrace
    Expected Result: Two spans in trace, parent-child relationship, tags, status, logs all present
    Failure Indicators: Missing spans, wrong data, connection errors
    Evidence: .sisyphus/evidence/task-15-e2e-flow.txt

  Scenario: Example handles server unavailable
    Tool: Bash
    Preconditions: Server NOT running
    Steps:
      1. Run example: go run examples/basic/main.go
      2. Wait for completion
    Expected Result: Program exits without panic, errors logged to stderr
    Failure Indicators: Panic, hang, crash
    Evidence: .sisyphus/evidence/task-15-no-server.txt
  ```

  **Commit**: YES
  - Message: `feat(examples): add basic usage example`
  - Files: `examples/basic/main.go`

- [ ] F1. **Plan Compliance Audit** — `oracle`
  Read the plan end-to-end. For each "Must Have": verify implementation exists (read file, grpcurl endpoint, run command). For each "Must NOT Have": search codebase for forbidden patterns — reject with file:line if found. Check evidence files exist in .sisyphus/evidence/. Compare deliverables against plan.
  Output: `Must Have [N/N] | Must NOT Have [N/N] | Tasks [N/N] | VERDICT: APPROVE/REJECT`

- [ ] F2. **Code Quality Review** — `unspecified-high`
  Run `go build ./...` + `go vet ./...`. Review all changed files for: `any` type misuse, empty error handling, fmt.Println in prod, commented-out code, unused imports. Check AI slop: excessive comments, over-abstraction, generic names. Verify gRPC proto and Go code follow standard patterns.
  Output: `Build [PASS/FAIL] | Vet [PASS/FAIL] | Files [N clean/N issues] | VERDICT`

- [ ] F3. **Real Manual QA** — `unspecified-high`
  Start from clean state. Execute EVERY QA scenario from EVERY task — follow exact steps, capture evidence. Test cross-task integration: start server → run client → report spans → query traces → verify cache. Test edge cases: invalid API key, empty batches, large payloads. Save to `.sisyphus/evidence/final-qa/`.
  Output: `Scenarios [N/N pass] | Integration [N/N] | Edge Cases [N tested] | VERDICT`

- [ ] F4. **Scope Fidelity Check** — `deep`
  For each task: read "What to do", read actual diff (git log/diff). Verify 1:1 — everything in spec was built (no missing), nothing beyond spec was built (no creep). Check "Must NOT do" compliance. Detect cross-task contamination. Flag unaccounted changes.
  Output: `Tasks [N/N compliant] | Contamination [CLEAN/N issues] | Unaccounted [CLEAN/N files] | VERDICT`

---

## Commit Strategy

| After Tasks | Commit Message | Files | Pre-commit Check |
|------------|---------------|-------|-----------------|
| 1 | `feat(scaffold): initialize tracer project structure` | `go.mod, Makefile, .env.example, .gitignore` | `go build ./...` |
| 2 | `feat(proto): add gRPC proto definitions` | `proto/*.proto` | — |
| 3 | `feat(models): add enterprise ORM db models` | `db_models/*.go` | — |
| 4 | `feat(server): add gRPC auth interceptor` | `server/middleware/auth.go` | `go build ./server/...` |
| 5 | `feat(proto): generate Go gRPC code` | `gen/*.go` | `go build ./gen/...` |
| 6 | `feat(models): generate enterprise ORM models` | `models/*.go, generate/main.go` | `go build ./models/...` |
| 7 | `feat(server): implement in-memory cache` | `server/cache/*.go` | `go build ./server/cache/...` |
| 8 | `feat(client): add core types and config` | `client/config.go, client/types.go` | `go build ./client/...` |
| 9 | `feat(server): implement ingest service` | `server/service/ingest.go` | `go build ./server/...` |
| 10 | `feat(server): implement query service` | `server/service/query.go` | `go build ./server/...` |
| 11 | `feat(client): implement span lifecycle` | `client/span.go` | `go build ./client/...` |
| 12 | `feat(client): implement batched reporter` | `client/reporter.go` | `go build ./client/...` |
| 13 | `feat(server): wire server main binary` | `server/main.go` | `go build ./server/...` |
| 14 | `feat(client): wire tracer entry point` | `client/tracer.go` | `go build ./client/...` |
| 15 | `feat(examples): add basic usage example` | `examples/basic/main.go` | `go build ./examples/...` |

---

## Success Criteria

### Verification Commands
```bash
go build ./...                                          # Expected: success, no errors
go vet ./...                                            # Expected: no issues
# Start server with TRACER_API_KEY=test-key
# Run example app
# Query traces via grpcurl
```

### Final Checklist
- [ ] All "Must Have" present
- [ ] All "Must NOT Have" absent
- [ ] Server starts and accepts authenticated gRPC connections
- [ ] Client creates spans and reports them in batches
- [ ] Spans persisted to PostgreSQL via enterprise ORM
- [ ] In-memory cache serves repeated reads
- [ ] Query API returns filtered results for AI agent use
- [ ] Example app demonstrates complete end-to-end flow
