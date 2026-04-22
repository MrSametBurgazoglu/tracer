# CLIENT — Go Client SDK

## OVERVIEW
Public Go client SDK for the tracer platform. Builder-pattern span creation with async batched gRPC reporting. Each `Tracer` instance = one trace (one traceID).

## WHERE TO LOOK
| File | Purpose |
|------|---------|
| `tracer.go` | `Tracer` struct: 10 typed span factories (DB, InternalService, Middleware, ExternalService) + child variants |
| `span.go` | `Span` struct: builder methods (Set* return *Span for chaining), `Finish()` enqueues, `ToProto()` serializes |
| `config.go` | `Config` struct: ServerAddr, APIKey, BatchSize(100), FlushInterval(5s), MaxBufferSize(10000) |
| `reporter.go` | `Reporter` struct: gRPC connection, async buffer, ticker flush loop, 4-attempt retry with backoff |
| `*_test.go` | Unit tests (config, span) + integration tests (tracer, reporter with mock gRPC server) |

## PUBLIC API SURFACE
```go
tracer, _ := client.NewTracer(client.NewEndpointConfig("svc", "http://localhost:8080", "GET"))
defer tracer.Close()

db := tracer.StartDatabaseSpan("postgresql", "SELECT * FROM users")
db.SetRowsAffected(42).Finish()                        // builder chaining

child := tracer.StartChildExternalServiceSpan(db, "svc", "https://api.example.com")
child.SetMethod("GET").SetStatusCode(200).Finish()     // parent-child via parameter
```

## KEY PATTERNS
- **1:1 Tracer-to-Trace**: Each Tracer holds one UUID traceID. Create a new Tracer per trace
- **Explicit parent-child**: `StartChild*Span(parent, ...)` — no context propagation
- **Async batch**: `Finish()` → `Reporter.Add()` → buffer. Flush on: ticker (5s), batch size (100), or `Close()`
- **Drop-oldest overflow**: when buffer exceeds MaxBufferSize, oldest span is silently dropped
- **Retry**: 4 attempts with exponential backoff (1s, 2s, 4s) on flush failure
- **Idempotent Finish**: double-Finish is safe (checks `finished` flag)

## CONVENTIONS
- `DefaultConfig()` / `NewEndpointConfig()` / `NewInternalConfig()` — 3 config constructors
- SpanType enum: `internal`, `database`, `internal-service`, `middleware`, `external-service`
- ProcessType enum: `endpoint`, `internal`
- All Set* methods return `*Span` for chaining
- Process sent with every batch (not registered once)

## ANTI-PATTERNS
- **Insecure gRPC** (no TLS) — `insecure.NewCredentials()` in `reporter.go:39`
- **Concurrent flush race**: `Add()` triggers `go r.Flush()` on batch size — multiple concurrent flushes possible
- **O(n) drop-oldest**: `buffer[1:]` on overflow — not a true ring buffer
- **`context.Background()`** in `reporter.go:114` for gRPC calls — no deadline/cancellation
