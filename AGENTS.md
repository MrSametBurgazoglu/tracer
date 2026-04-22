# PROJECT KNOWLEDGE BASE

**Generated:** 2026-04-21 17:30 UTC
**Commit:** 8e63aad
**Branch:** main

## OVERVIEW
Distributed tracing platform (Jaeger/Zipkin-style). Go backend (Iris-free stdlib HTTP + gRPC) with enterprise ORM, React 19 frontend, PostgreSQL storage.

## STRUCTURE
```
tracer/
├── cmd/              # Server binary (HTTP :8080 + gRPC :4317, single process)
├── internal/         # Private backend: handler, service, store, buffer, configs [SEE internal/AGENTS.md]
├── pkg/              # Public utilities: cache, middleware, paging, strutil, base_handler [SEE pkg/AGENTS.md]
├── client/           # Public Go client SDK (builder-pattern spans, async gRPC reporting) [SEE client/AGENTS.md]
├── models/           # GENERATED enterprise ORM models (run `make orm` to regenerate)
├── db_models/        # ORM schema definitions (input for code generation)
├── gen/tracerv1/     # GENERATED protobuf/gRPC Go code (run `make proto` to regenerate)
├── proto/            # Protobuf definitions (common.proto, ingest.proto, query.proto)
├── web/              # React 19 SPA dashboard [SEE web/AGENTS.md]
├── docs/             # Sphinx documentation (deployed to GitHub Pages)
├── examples/basic/   # Working SDK usage example
└── generate/         # ORM code generator runner (`make orm`)
```

## WHERE TO LOOK
| Task | Location | Notes |
|------|----------|-------|
| Add HTTP endpoint | `internal/handler/setup_endpoints.go` + handler file | Go 1.22+ pattern routing (`GET /api/...`) |
| Add gRPC RPC | `cmd/ingest_service.go` or `cmd/query_service.go` + proto file | Run `make proto` after proto changes |
| Add business logic | `internal/service/` | Implements `Service` interface in `service.go` |
| Add store query | `internal/store/postgres/store/store.go` | Mix of enterprise ORM + raw SQL |
| Add client SDK feature | `client/tracer.go` (factories), `client/span.go` (builder) | Builder pattern, chain Set* methods |
| Add React page | `web/src/pages/` + route in `web/src/App.tsx` | Functional components, default export |
| Add React hook | `web/src/hooks/` | Wrap `useQuery` with typed params |
| Modify data model | `db_models/` → `make orm` → `models/` regenerated | Then update `internal/store/` + `internal/models/` |
| Add middleware | `pkg/middleware/` | HTTP middleware or gRPC interceptor |
| Config env vars | `internal/configs/models.go` | Struct tags with `env:"NAME"` and prefixes |

## CODE MAP
| Symbol | Type | Location | Role |
|--------|------|----------|------|
| `main()` | func | `cmd/main.go:30` | Entry: loads env, migrates DB, wires deps, starts HTTP+gRPC |
| `Service` | interface | `internal/service/service.go` | 8 methods + Stop(), core business logic |
| `InitService()` | func | `internal/service/service.go` | Creates service with store, cache, buffer |
| `SpanBuffer` | struct | `internal/buffer/span_buffer.go` | Mutex-based batch buffer (500ms/100 span flush) |
| `Store` | interface | `internal/store/postgres/store/store.go` | SpanModel/ProcessModel interfaces + data access |
| `Tracer` | struct | `client/tracer.go` | SDK entry: 1:1 with traceID, typed span factories |
| `Span` (client) | struct | `client/span.go` | Builder-pattern span with chaining |
| `Reporter` | struct | `client/reporter.go` | Async gRPC batch reporter with retry |
| `Cache` | struct | `pkg/cache/cache.go` | In-memory TTL cache (7d default) |
| `SetHandlers()` | func | `internal/handler/setup_endpoints.go` | HTTP route registration |

## CONVENTIONS
- **Conventional Commits**: `feat:`, `fix:`, `docs:`, `refactor:`, `test:`, `chore:` (see CONTRIBUTING.md)
- **No web framework**: stdlib `http.ServeMux` with Go 1.22+ method+pattern routing
- **Query param decoding**: `iris-contrib/schema` (library extracted from Iris, not the full framework)
- **Three model layers**: `db_models/` (schema) → `models/` (generated ORM) → `internal/models/` (API DTOs)
- **Dual error returns**: query methods return `(*Response, *ErrorResponse)`, ingest returns `(result, error)`
- **Response envelope**: `{"data": ..., "error_msg": ...}` via `base_handler.SetJSONResponse`
- **Pagination**: base64-encoded offset tokens (not cursor-based)
- **Config**: env vars only via `sethvargo/go-envconfig` with struct tag prefixes
- **Frontend types**: `snake_case` fields matching Go JSON; `ApiResult<T>` discriminated union
- **Frontend state**: TanStack React Query only (no Redux/Zustand); manual pagination accumulation
- **Frontend styling**: Tailwind 4 `@theme` in CSS (no tailwind.config.js); custom dark theme tokens

## ANTI-PATTERNS (THIS PROJECT)
- **NEVER edit `models/` or `gen/` directly** — they are auto-generated. Change `db_models/` + `make orm` or `proto/` + `make proto`
- **NEVER use `log.Fatal`/`log.Fatalf` outside `cmd/main.go`** — it calls `os.Exit(1)`, skipping deferred cleanup
- **NEVER ignore errors from `decoder.Decode()`** — existing `_ =` pattern in handlers is a known issue
- **NEVER use unchecked type assertions on cache values** — use comma-ok: `val, ok := cached.(string)`
- **`context.Background()` only acceptable in startup/migration** — pass request context in handlers/services
- **gRPC auth bypass**: if `TRACER_API_KEY` env is empty, all gRPC requests are unauthenticated
- **`sslmode=disable`** in DB connection string — only acceptable for local dev

## UNIQUE STYLES
- **Enterprise ORM** (`github.com/MrSametBurgazoglu/enterprise`): custom code-gen ORM, not a mainstream library. Models have `changedFields` tracking used for bulk INSERT SQL generation
- **SpanBuffer write path**: gRPC writes are async — `buffer.Add()` returns immediately, background goroutine flushes every 500ms or at 100 spans
- **`bulkCreateSpans()`** bypasses ORM `Create()` — extracts `GetChangedFields()` from models to build raw multi-row INSERT
- **Process auto-creation**: `ensureProcess()` does cache→DB→create on every span ingest
- **Per-request process dedup**: local `processCache map[uuid.UUID]ProcessModel` prevents N+1 in trace listing

## COMMANDS
```bash
make proto              # Generate protobuf Go code from proto/*.proto
make orm                # Run custom ORM code generator (db_models/ → models/)
make build              # go build ./...
make run-server         # go run ./cmd/main.go
make run-example        # go run examples/basic/main.go
make test               # go test ./... -v -race -coverprofile=coverage.out
make docs               # Build Sphinx docs (cd docs && make html)
docker compose up       # Full stack: PostgreSQL 18 + Go server + React web
cd web && npm run dev   # Frontend dev server (proxies /api to localhost:8080)
cd web && npm test      # Vitest run
```

## NOTES
- **189 project files, ~13k lines** (Go + TypeScript, excluding docs/.venv, node_modules, _build)
- **Two-step code gen required**: `make proto && make orm` must succeed before `go build`
- **Race detector enabled** in tests (`-race` flag)
- **CI**: 4 GitHub Actions workflows — ci, release (GoReleaser), docker (GHCR), docs (GitHub Pages)
- **Dependabot**: weekly updates for Go modules and npm
- **Compiled binary in repo**: `cmd/cmd` and root `basic` are binaries that should be in .gitignore
- **OTLP port 4317**: gRPC ingest uses the OpenTelemetry Protocol standard port
