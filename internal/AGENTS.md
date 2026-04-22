# INTERNAL — Backend Core

## OVERVIEW
Layered Go backend: handler → service → store, with async SpanBuffer on write path and TTL cache on read path.

## STRUCTURE
```
internal/
├── handler/       # HTTP adapters (Go 1.22+ ServeMux, http.HandlerFunc factories)
├── service/       # Business logic layer (Service interface, 8 methods)
├── store/         # Data access (postgres/store/ — hybrid enterprise ORM + raw SQL)
├── buffer/        # SpanBuffer: mutex-protected batch queue with time/size flush
├── configs/       # Env var loading (envconfig struct tags with prefixes)
├── models/        # API DTOs (request/response structs with Validate())
└── testutil/      # Test helpers (NewTestDB/Store/Cache/Service/Server, TruncateTables)
```

## WHERE TO LOOK
| Concern | File | Notes |
|---------|------|-------|
| Route registration | `handler/setup_endpoints.go` | `SetHandlers(svc, healthCheck)` returns mux |
| Trace endpoints | `handler/trace.go` | ListTraces, GetTrace |
| Span endpoints | `handler/span.go` | ListSpans, GetSpan |
| Process endpoints | `handler/process.go` | ListProcesses, GetProcess |
| Write logic | `service/ingest.go` | ReportSpans (buffer), RegisterProcess (direct DB) |
| Read logic | `service/trace.go`, `service/span.go`, `service/process.go` | Cache-through reads |
| Store queries | `store/postgres/store/store.go` | SpanModel/ProcessModel interfaces + Store interface |
| Batch insert | `service/ingest.go:bulkCreateSpans()` | Raw multi-row INSERT from ORM changedFields |
| Buffer impl | `buffer/span_buffer.go` | Add/Flush/Start/Stop, re-queues on flush error |
| Proto→ORM conversion | `service/ingest.go` + `pkg/convert/` | Proto span → enterprise ORM model |
| Store→DTO conversion | `service/conversion.go` | SpanModel → TraceSpan DTO |
| DTO definitions | `models/common.go`, `models/trace.go`, `models/span.go`, `models/process.go` | Request/Response with Validate() |
| Env config structs | `configs/models.go` | EnvVars{Service, Postgres, GRPC, HTTP, Batch} |

## DATA FLOW
**Write path** (async): gRPC → `service.ReportSpans()` → `buffer.Add()` → background flush → `bulkCreateSpans()` (raw SQL)
**Read path** (sync): HTTP → handler → `service.*()` → cache check → store → enterprise ORM / raw SQL → DTO conversion

## CONVENTIONS
- **Handler factory**: `NewListTracesHandler(svc Service) http.HandlerFunc` — closures over service
- **Service interface**: public `Service` interface, private `service` struct, `InitService()` constructor
- **Dual error returns**: query methods return `(*Response, *ErrorResponse)`, ingest returns `(result, error)`
- **Error types**: `common.NewBadRequest/NotFound/InternalError/Unauthorized/Forbidden(msg)`
- **Store interfaces**: `SpanModel`, `ProcessModel` abstract generated ORM structs from service layer
- **Per-request process cache**: local `processCache map[uuid.UUID]ProcessModel` in ListTraces/GetTrace

## ANTI-PATTERNS
- **Unchecked type assertions** in `ingest.go:141,207,232`, `service.go:45`, `trace.go:84` — will panic on wrong cache types. Use comma-ok.
- **Swallowed errors** `_ = s.store.GetProcessByID()` in `span.go:26,71`, `trace.go:55,103` — DB errors silently ignored
- **Swallowed decode errors** `_ = decoder.Decode()` in all handlers — malformed query strings accepted silently
- **`context.Background()`** in `ingest.go:231` (bulkCreateSpans) — loses request cancellation/timeout
- **~40 lines duplicated** between `RegisterProcess()` and `ensureProcess()` in `ingest.go`
- **Silent data loss** in `trace.go:44` — `continue` on GetSpansByTraceID error drops entire traces

## TESTING
- Integration tests against real PostgreSQL (test DB: `tracer_test`)
- `testutil.NewTestService(t)` wires full stack, `testutil.TruncateTables(t, db)` for cleanup
- `testutil.NewTestServer(t, svc, health)` creates httptest.Server
- Tests skip gracefully when PostgreSQL unavailable (`t.Skip()`)
- `package foo_test` for handler/service/store; `package foo` for buffer (access private fields)
