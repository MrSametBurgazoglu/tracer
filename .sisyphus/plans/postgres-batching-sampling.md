# PostgreSQL Batching & Read Optimization

## TL;DR

> **Quick Summary**: Optimize the tracer's write path with in-memory span buffering and ORM BulkCreate, and optimize the read path with raw SQL DISTINCT queries and read-through caching.
> 
> **Deliverables**:
> - SpanBuffer component with configurable time-based flush
> - BulkCreate-based batch INSERT replacing per-span Create() loop
> - Raw SQL SELECT DISTINCT for ListTraceIDs (fixing pagination bug)
> - Read-through cache for hot queries (trace details, process lookups)
> - Graceful shutdown with pending buffer flush
> - 3 bug fixes from verification wave (frontend build, Go test panic, React anti-patterns)
> 
> **Estimated Effort**: Medium
> **Parallel Execution**: YES - 4 waves
> **Critical Path**: T1 (SpanBuffer) → T5 (ReportSpans refactor) → T9 (shutdown) → F1-F4

---

## Context

### Original Request
User wants better batching for PostgreSQL writes and smarter read optimization. The current system inserts spans one-by-one (O(N) round-trips for N spans) and has no read optimization.

### Interview Summary
**Key Discussions**:
- Bottleneck: Both reads and writes need optimization
- Write approach: In-memory buffer + time-based flush (every 500ms)
- Read approach: Query optimization + caching improvements (no statistical sampling)
- Batch config: Defaults + configurable via environment variables
- Data loss tolerance: Time-based flush only (balance throughput vs safety)

**Research Findings**:
- Enterprise ORM already supports BulkCreate via `spanList.Create(span1, span2, ...)` → single INSERT with multiple VALUE tuples
- Raw SQL available via `IDatabase.Exec/Query/QueryRow`
- `SetDefaults()` must be called manually before batch create (currently auto-called inside `span.Create()`)
- All spans in a ReportSpans call share the same process (process resolution is per-batch, not per-span)
- Client SDK already batches spans client-side; the bottleneck is server-side inserts

### Metis Review
**Identified Gaps** (addressed):
- **Pagination bug in ListTraceIDs**: offset-based pagination on spans + post-hoc dedup = inconsistent trace ID results across pages. Fix: raw SQL SELECT DISTINCT with proper pagination on distinct trace IDs.
- **SpanBuffer must not merge spans from different processes**: concurrent ReportSpans with different processes must be batched separately or process resolution must happen before buffering.
- **Cache invalidation on writes**: New spans won't appear in cached reads until TTL expires. Solution: invalidate relevant cache keys on flush.
- **cmd/query_service.go duplicates read logic**: gRPC path won't benefit from service-layer optimizations. Solution: include refactoring of gRPC query service to use service layer.
- **ensureProcess race condition**: Two concurrent calls could create duplicate processes. Solution: add mutex or DB-level uniqueness constraint handling.

---

## Work Objectives

### Core Objective
Transform the write path from O(N) individual INSERTs to O(1) batched INSERTs, and optimize the read path with smarter queries and caching.

### Concrete Deliverables
- `internal/buffer/span_buffer.go` — Thread-safe span buffer with time-based flush
- Refactored `internal/service/ingest.go` — Uses SpanBuffer + BulkCreate
- Refactored `internal/store/postgres/store/store.go` — Raw SQL DISTINCT for ListTraceIDs
- Read-through cache integration in `internal/service/` — Cache trace/process lookups
- Refactored `cmd/query_service.go` — Use service layer instead of direct ORM
- 3 bug fixes: frontend vitest types, Go test goroutine panic, React anti-patterns

### Definition of Done
- [x] `go build ./...` exits 0
- [x] `cd web && npm run build` exits 0 (including vitest type fix)
- [x] `go test ./client/... -v -count=1` passes without panic
- [x] `cd web && npx vitest run` passes
- [x] SpanBuffer flushes pending spans on graceful shutdown
- [x] ListTraceIDs uses SELECT DISTINCT trace_id (verified via SQL logging or code review)

### Must Have
- BulkCreate for span writes (replace one-by-one Create loop)
- Time-based flush with configurable interval
- SELECT DISTINCT trace_id for ListTraceIDs
- Read-through cache for trace details and process lookups
- Graceful shutdown flush
- All 3 verification bug fixes

### Must NOT Have (Guardrails)
- No ORM migration — keep enterprise ORM, use its BulkCreate
- No database schema changes — no new tables, columns, or indexes via migration files
- No new API endpoints — sampling via existing query params
- No proto file changes
- No changes to gRPC/HTTP response formats
- No merging spans from different processes in SpanBuffer
- No AI slop: excessive comments, over-abstraction, generic names
- No premature optimization beyond what's explicitly requested

---

## Verification Strategy (MANDATORY)

> **ZERO HUMAN INTERVENTION** — ALL verification is agent-executed. No exceptions.

### Test Decision
- **Infrastructure exists**: YES (testify + vitest)
- **Automated tests**: YES (tests-after)
- **Framework**: Go testify + Vitest

### QA Policy
Every task MUST include agent-executed QA scenarios.
Evidence saved to `.sisyphus/evidence/task-{N}-{scenario-slug}.{ext}`.

- **Backend**: Use Bash (curl) — Send requests, assert status + response fields
- **Library/Module**: Use Bash (go test) — Run tests, check pass/fail

---

## Execution Strategy

### Parallel Execution Waves

```
Wave 1 (Start Immediately — foundation + bug fixes):
├── T1: SpanBuffer component [deep]
├── T2: Fix frontend build (vitest types) [quick]
├── T3: Fix Go test panic (reporter goroutine) [quick]
└── T4: Fix React anti-patterns [quick]

Wave 2 (After T1 — core batching + read optimization):
├── T5: Refactor ReportSpans to use SpanBuffer + BulkCreate (depends: T1) [deep]
├── T6: Optimize ListTraceIDs with raw SQL DISTINCT (depends: none) [unspecified-high]
├── T7: Add read-through cache for trace/process lookups (depends: none) [unspecified-high]
└── T8: Refactor cmd/query_service.go to use service layer (depends: T6, T7) [deep]

Wave 3 (After Wave 2 — integration + graceful shutdown):
├── T9: Wire SpanBuffer into service lifecycle + graceful shutdown (depends: T5) [unspecified-high]
├── T10: Cache invalidation on span flush (depends: T5, T7) [quick]
└── T11: Integration tests for batching + caching (depends: T5, T9) [unspecified-high]

Wave FINAL (After ALL tasks — 4 parallel reviews):
├── F1: Plan compliance audit (oracle)
├── F2: Code quality review (unspecified-high)
├── F3: Real manual QA (unspecified-high)
└── F4: Scope fidelity check (deep)
→ Present results → Get explicit user okay

Critical Path: T1 → T5 → T9 → T11 → F1-F4
Parallel Speedup: ~60% faster than sequential
Max Concurrent: 4 (Wave 2)
```

### Dependency Matrix

| Task | Depends On | Blocks | Wave |
|------|-----------|--------|------|
| T1 | - | T5, T9, T10, T11 | 1 |
| T2 | - | - | 1 |
| T3 | - | - | 1 |
| T4 | - | - | 1 |
| T5 | T1 | T9, T10, T11 | 2 |
| T6 | - | T8 | 2 |
| T7 | - | T8, T10 | 2 |
| T8 | T6, T7 | - | 2 |
| T9 | T5 | T11 | 3 |
| T10 | T5, T7 | - | 3 |
| T11 | T5, T9 | F1-F4 | 3 |

### Agent Dispatch Summary

- **Wave 1**: **4** — T1 → `deep`, T2-T4 → `quick`
- **Wave 2**: **4** — T5 → `deep`, T6 → `unspecified-high`, T7 → `unspecified-high`, T8 → `deep`
- **Wave 3**: **3** — T9 → `unspecified-high`, T10 → `quick`, T11 → `unspecified-high`
- **FINAL**: **4** — F1 → `oracle`, F2 → `unspecified-high`, F3 → `unspecified-high`, F4 → `deep`

---

## TODOs

- [x] 1. SpanBuffer Component

  **What to do**:
  - Create `internal/buffer/span_buffer.go` with a thread-safe `SpanBuffer` struct
  - Buffer holds a slice of prepared span ORM objects (already with SetDefaults called and fields set)
  - Each buffer entry must also store its associated `processID` (process resolution happens BEFORE buffering — see T5)
  - Time-based flush: a goroutine with a `time.Ticker` fires every `flushInterval` and flushes all buffered spans via `spanList.Create(spans...)`
  - Configurable via environment variables: `BATCH_FLUSH_INTERVAL_MS` (default 500ms), `BATCH_MAX_SIZE` (default 100)
  - When buffer reaches `BATCH_MAX_SIZE`, trigger immediate flush
  - Flush method: collect all buffered spans → call `spanList.Create(batch...)` → return count of inserted spans
  - Use `sync.Mutex` for thread safety (not RWMutex — writes are frequent)
  - Expose `Add(span, processID)` and `Flush() ([]uuid.UUID, error)` and `Stop()` methods
  - `Stop()` must flush remaining spans then stop the ticker goroutine
  - Handle empty buffer flush gracefully (no-op)
  - Handle context cancellation during flush

  **Must NOT do**:
  - Do NOT resolve processes inside the buffer — process resolution happens in the service layer before adding to buffer
  - Do NOT merge spans from different processes — each span carries its own processID
  - Do NOT add retry logic — let the caller handle retries
  - Do NOT create a generic buffer abstraction — this is span-specific

  **Recommended Agent Profile**:
  - **Category**: `deep`
    - Reason: Concurrency-safe component with lifecycle management, requires careful design
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 1 (with T2, T3, T4)
  - **Blocks**: T5, T10, T11, T12
  - **Blocked By**: None

  **References**:

  **Pattern References**:
  - `pkg/cache/cache.go` — Thread-safe in-memory component pattern with background goroutine + stop channel + WaitGroup. Follow this exact pattern for the flush goroutine lifecycle.
  - `models/span.go:1114` — `spanList.Create(list ...*span)` method signature for BulkCreate. Note it takes `...*span` (concrete type, not interface).
  - `models/span.go` — Look at `span.Create()` method to see what `SetDefaults()` does (generates UUID, sets timestamps). Must call manually before passing to BulkCreate.

  **API/Type References**:
  - `internal/store/postgres/store/store.go:42-53` — Store interface for understanding how `GetClient()` returns `client.DatabaseClient`
  - `models/client.go` — `IDatabase` interface, embeds `client.DatabaseClient` which provides Exec/Query/QueryRow

  **External References**:
  - Go `sync.Mutex` + `time.Ticker` patterns for buffered write components

  **Acceptance Criteria**:
  - [ ] File exists: `internal/buffer/span_buffer.go`
  - [ ] File exists: `internal/buffer/span_buffer_test.go` with unit tests
  - [ ] `go build ./internal/buffer/...` exits 0
  - [ ] `go test ./internal/buffer/... -v` passes

  **QA Scenarios:**

  ```
  Scenario: SpanBuffer accumulates spans and flushes on max size
    Tool: Bash (go test)
    Preconditions: SpanBuffer created with BATCH_MAX_SIZE=3, BATCH_FLUSH_INTERVAL_MS=60000 (long)
    Steps:
      1. Create SpanBuffer instance
      2. Add 3 spans via Add()
      3. Assert Flush was triggered automatically (buffer is empty after)
      4. Verify BulkCreate was called with exactly 3 spans
    Expected Result: Buffer auto-flushes when reaching max size
    Failure Indicators: Buffer still contains spans after adding 3
    Evidence: .sisyphus/evidence/task-1-max-size-flush.txt

  Scenario: SpanBuffer flushes empty buffer without error
    Tool: Bash (go test)
    Preconditions: SpanBuffer created, no spans added
    Steps:
      1. Create SpanBuffer instance
      2. Call Flush() explicitly
      3. Assert no error, no panic, returns empty slice
    Expected Result: Empty flush is a graceful no-op
    Failure Indicators: Panic, error, or nil pointer dereference
    Evidence: .sisyphus/evidence/task-1-empty-flush.txt

  Scenario: SpanBuffer Stop() flushes pending spans
    Tool: Bash (go test)
    Preconditions: SpanBuffer with 2 pending spans, no flush triggered yet
    Steps:
      1. Add 2 spans (below max size)
      2. Call Stop()
      3. Assert remaining 2 spans were flushed before stop
    Expected Result: Stop() flushes before returning
    Failure Indicators: Spans lost after Stop()
    Evidence: .sisyphus/evidence/task-1-stop-flush.txt
  ```

  **Commit**: YES
  - Message: `feat(buffer): add SpanBuffer with time-based flush`
  - Files: `internal/buffer/span_buffer.go, internal/buffer/span_buffer_test.go`

- [x] 2. Fix Frontend Build — Vitest Type Definitions — ALREADY DONE (from previous plan)

  **What to do**:
  - Fix TypeScript errors in test files where vitest globals (`describe`, `it`, `expect`, `beforeAll`) are not recognized
  - Option A: Add `"types": ["vitest/globals"]` to `web/tsconfig.app.json` or `web/tsconfig.json` under `compilerOptions`
  - Option B: Configure `globals: true` in `web/vite.config.ts` under the `test` section AND update tsconfig to include vitest types
  - Ensure `cd web && npm run build` exits 0 (test files should either have types or be excluded from build)
  - Ensure `cd web && npx vitest run` still passes (9 tests)
  - Ensure `cd web && npx tsc --noEmit` exits 0

  **Must NOT do**:
  - Do NOT delete test files
  - Do NOT change test logic — only fix type configuration

  **Recommended Agent Profile**:
  - **Category**: `quick`
    - Reason: Single config file change, well-understood problem
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 1 (with T1, T3, T4)
  - **Blocks**: None
  - **Blocked By**: None

  **References**:

  **Pattern References**:
  - `web/vite.config.ts` — Current Vitest configuration, check if `globals: true` is set
  - `web/tsconfig.json` or `web/tsconfig.app.json` — Current TypeScript configuration

  **Test References**:
  - `web/src/components/TypeBadge.test.tsx:4` — Uses `describe` without import
  - `web/src/hooks/useSpans.test.tsx:7` — Uses `beforeAll` without import
  - `web/src/hooks/useTraces.test.tsx` — Uses vitest globals

  **Acceptance Criteria**:
  - [ ] `cd web && npm run build` exits 0
  - [ ] `cd web && npx tsc --noEmit` exits 0
  - [ ] `cd web && npx vitest run` passes (9 tests)

  **QA Scenarios:**

  ```
  Scenario: Frontend builds successfully with vitest types
    Tool: Bash
    Preconditions: web/ directory with test files
    Steps:
      1. cd web && npm run build
      2. Assert exit code 0
      3. Assert no TypeScript errors in output
    Expected Result: Clean build with exit code 0
    Failure Indicators: Exit code non-zero, TypeScript errors about 'describe', 'it', 'expect'
    Evidence: .sisyphus/evidence/task-2-frontend-build.txt

  Scenario: Vitest tests still pass after type fix
    Tool: Bash
    Preconditions: web/ with test configuration
    Steps:
      1. cd web && npx vitest run
      2. Assert exit code 0
      3. Assert "9 passed" in output
    Expected Result: All 9 tests pass
    Failure Indicators: Any test failures, exit code non-zero
    Evidence: .sisyphus/evidence/task-2-vitest-pass.txt
  ```

  **Commit**: YES
  - Message: `fix(web): add vitest type definitions for TypeScript`
  - Files: `web/tsconfig.json` or `web/tsconfig.app.json` or `web/vite.config.ts`

- [x] 3. Fix Go Test Panic — Reporter Goroutine — ALREADY DONE (from previous plan)

  **What to do**:
  - Fix `panic: Fail in goroutine after TestReporterCreation has completed` in `client/reporter_test.go`
  - The test spawns a goroutine that calls `t.Error()` after the test function has returned
  - Fix: Use proper synchronization — collect errors from the goroutine via a channel, then assert in the main test function
  - Alternative: Use `t.Cleanup()` or a `sync.WaitGroup` to ensure goroutine completes before test returns
  - Ensure `go test ./client/... -v -count=1` passes without panic

  **Must NOT do**:
  - Do NOT remove the test entirely
  - Do NOT suppress the panic with recover()
  - Do NOT change the reporter's production code — only fix the test

  **Recommended Agent Profile**:
  - **Category**: `quick`
    - Reason: Single test file, straightforward concurrency fix
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 1 (with T1, T2, T4)
  - **Blocks**: None
  - **Blocked By**: None

  **References**:

  **Pattern References**:
  - `client/reporter_test.go` — The failing test. Look at `startMockServer` helper and how it spawns goroutines that call `t.Error()`
  - `client/reporter.go` — The production Reporter code. Do NOT modify this.

  **Acceptance Criteria**:
  - [ ] `go test ./client/... -v -count=1` exits 0 with no panics
  - [ ] All 31 client SDK tests still pass

  **QA Scenarios:**

  ```
  Scenario: Client SDK tests pass without panic
    Tool: Bash
    Preconditions: Go module with client tests
    Steps:
      1. go test ./client/... -v -count=1
      2. Assert exit code 0
      3. Assert no "panic" in output
      4. Assert all tests pass (31 tests)
    Expected Result: All tests pass, no panics, no goroutine failures
    Failure Indicators: "panic", "Fail in goroutine", any test failure
    Evidence: .sisyphus/evidence/task-3-client-tests.txt
  ```

  **Commit**: YES
  - Message: `fix(client): resolve goroutine panic in reporter test`
  - Files: `client/reporter_test.go`

- [x] 4. Fix React Anti-Patterns — ALREADY DONE (from previous plan)

  **What to do**:
  - **Fix 1: setState in useEffect** (`web/src/pages/TraceList.tsx:65`, `web/src/pages/SpanList.tsx:43`):
    - Remove the `useEffect` that copies TanStack Query data into local state
    - Instead, use TanStack Query's `data` directly or derive state via `useMemo`
    - Remove `allTraces`/`setAllTraces` and `nextToken`/`setNextToken` state — use `traces` and `hookNextToken` from the hook directly
  - **Fix 2: Math.random() during render** (`web/src/pages/TraceList.tsx:201`, `web/src/pages/SpanList.tsx:197`):
    - Replace `Math.random()` in skeleton loader width with a fixed value (e.g., `"70%"`) or a deterministic pattern
    - Alternative: Use CSS `@keyframes` animation for the pulse effect with variable width via `nth-child` CSS selectors
  - **Fix 3: let → const** (`web/src/pages/TraceDetail.tsx:153`):
    - Change `let` to `const` where the variable is never reassigned
  - Ensure `cd web && npx tsc --noEmit` exits 0
  - Ensure `cd web && npx vitest run` passes

  **Must NOT do**:
  - Do NOT redesign the UI components
  - Do NOT add new dependencies
  - Do NOT change component behavior — only fix anti-patterns

  **Recommended Agent Profile**:
  - **Category**: `quick`
    - Reason: 3 small targeted fixes in existing files
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 1 (with T1, T2, T3)
  - **Blocks**: None
  - **Blocked By**: None

  **References**:

  **Pattern References**:
  - `web/src/pages/TraceList.tsx:65` — The problematic `useEffect` with `setAllTraces(traces)` and `setNextToken(hookNextToken)`. Replace with direct usage of `traces` and `hookNextToken`.
  - `web/src/pages/SpanList.tsx:43` — Same pattern as TraceList. Same fix approach.
  - `web/src/pages/TraceList.tsx:201` — `Math.random()` in skeleton loader: `style={{ width: \`${60 + Math.random() * 30}%\` }}`. Replace with fixed width like `"70%"`.
  - `web/src/pages/SpanList.tsx:197` — Same `Math.random()` pattern. Same fix.
  - `web/src/pages/TraceDetail.tsx:153` — `let` that should be `const`.

  **Acceptance Criteria**:
  - [ ] `cd web && npx tsc --noEmit` exits 0
  - [ ] `cd web && npx vitest run` passes
  - [ ] No `useEffect` with `setState` in TraceList.tsx or SpanList.tsx
  - [ ] No `Math.random()` in any page component

  **QA Scenarios:**

  ```
  Scenario: No setState in useEffect anti-pattern
    Tool: Bash
    Preconditions: Web source files
    Steps:
      1. grep -n "useEffect" web/src/pages/TraceList.tsx web/src/pages/SpanList.tsx
      2. Assert no useEffect callbacks contain setState calls
    Expected Result: useEffect hooks don't call setState
    Failure Indicators: setAllTraces, setNextToken, setAllSpans inside useEffect
    Evidence: .sisyphus/evidence/task-4-no-setstate-useeffect.txt

  Scenario: No Math.random in render
    Tool: Bash
    Preconditions: Web source files
    Steps:
      1. grep -n "Math.random" web/src/pages/TraceList.tsx web/src/pages/SpanList.tsx
      2. Assert exit code 1 (no matches)
    Expected Result: Math.random not found in page components
    Failure Indicators: Any match for Math.random
    Evidence: .sisyphus/evidence/task-4-no-math-random.txt

  Scenario: Frontend builds and tests pass after fixes
    Tool: Bash
    Preconditions: Web directory
    Steps:
      1. cd web && npx tsc --noEmit
      2. cd web && npx vitest run
      3. Assert both exit 0
    Expected Result: TypeScript check passes, all 9 tests pass
    Failure Indicators: Type errors, test failures
    Evidence: .sisyphus/evidence/task-4-frontend-ok.txt
  ```

  **Commit**: YES
  - Message: `fix(web): resolve React anti-patterns in TraceList and SpanList`
  - Files: `web/src/pages/TraceList.tsx, web/src/pages/SpanList.tsx, web/src/pages/TraceDetail.tsx`

- [x] 5. Refactor ReportSpans to Use SpanBuffer + BulkCreate

  **What to do**:
  - Modify `internal/service/ingest.go` `ReportSpans()` to use the SpanBuffer instead of individual Create() calls
  - **Process resolution happens FIRST** (before buffering): call `ensureProcess()` once for the batch (all spans share same process)
  - **SetDefaults must be called manually**: For each protoSpan, create `models.Newspan(ctx, db)`, call `span.SetDefaults()`, then set all fields, then add to buffer via `buffer.Add(span, processID)`
  - **Error handling**: If BulkCreate fails on flush, log the error. The caller (gRPC/HTTP handler) receives the accepted count from the synchronous portion. The buffer handles async flush internally.
  - **Cache updates**: `updateSpanCache()` should still be called immediately when spans are added to the buffer (not deferred to flush)
  - **Return value change**: `ReportSpans` returns the count of spans buffered (not yet flushed). This is the "accepted" count.
  - Add SpanBuffer as a field on the `service` struct, initialized in the constructor
  - The SpanBuffer must receive a flush function that calls `spanList.Create()` on the store's database client

  **Must NOT do**:
  - Do NOT merge spans from different ReportSpans calls that have different process objects (each ReportSpans resolves its own process)
  - Do NOT remove the cache update — it must happen immediately for span→traceID mapping
  - Do NOT change the function signature or return types

  **Recommended Agent Profile**:
  - **Category**: `deep`
    - Reason: Core data path refactoring with concurrency implications, process resolution ordering matters
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Parallel Group**: Wave 2
  - **Blocks**: T10, T11, T12
  - **Blocked By**: T1 (SpanBuffer component)

  **References**:

  **Pattern References**:
  - `internal/service/ingest.go:30-89` — Current ReportSpans loop. Replace the `span.Create()` call (line 82) with buffer.Add(). Keep all field-setting logic (lines 31-80) exactly as-is. Call `span.SetDefaults()` before setting fields (this is what `span.Create()` did internally).
  - `internal/service/ingest.go:17-25` — Process resolution (ensureProcess). Keep this exactly as-is — it runs before the span loop.
  - `internal/service/ingest.go:88` — `s.updateSpanCache(protoSpan)`. Keep this call — it should run immediately, not deferred.
  - `models/span.go` — Look at `span.Create()` method to identify what `SetDefaults()` does (UUID generation, timestamp setting). Must replicate these calls.

  **API/Type References**:
  - `internal/buffer/span_buffer.go` (from T1) — SpanBuffer interface: `Add(span, processID)`, `Flush()`, `Stop()`
  - `internal/service/service.go` — Service interface, constructor signature

  **Acceptance Criteria**:
  - [ ] `go build ./internal/service/...` exits 0
  - [ ] No individual `span.Create()` calls in ReportSpans — replaced with buffer.Add()
  - [ ] `span.SetDefaults()` is called for each span before adding to buffer
  - [ ] Process resolution (ensureProcess) still happens before the span loop
  - [ ] Cache update (updateSpanCache) still happens immediately per span

  **QA Scenarios:**

  ```
  Scenario: ReportSpans uses buffer instead of individual Create
    Tool: Bash
    Preconditions: Go code compiles
    Steps:
      1. grep -n "span.Create()" internal/service/ingest.go
      2. Assert exit code 1 (no matches) — no individual Create calls
      3. grep -n "buffer.Add\|s.buffer.Add" internal/service/ingest.go
      4. Assert matches found — buffer is used
    Expected Result: No span.Create(), buffer.Add() used instead
    Failure Indicators: span.Create() still found, buffer.Add() not found
    Evidence: .sisyphus/evidence/task-5-buffer-usage.txt

  Scenario: SetDefaults called before buffer add
    Tool: Bash
    Preconditions: Go code
    Steps:
      1. grep -n "SetDefaults" internal/service/ingest.go
      2. Assert matches found — SetDefaults is called
    Expected Result: SetDefaults() called in the span preparation loop
    Failure Indicators: No SetDefaults call found
    Evidence: .sisyphus/evidence/task-5-setdefaults.txt

  Scenario: Go build succeeds after refactor
    Tool: Bash
    Steps:
      1. go build ./...
      2. Assert exit code 0
    Expected Result: Clean build
    Failure Indicators: Compilation errors
    Evidence: .sisyphus/evidence/task-5-build.txt
  ```

  **Commit**: YES
  - Message: `refactor(service): use SpanBuffer and BulkCreate for span ingestion`
  - Files: `internal/service/ingest.go, internal/service/service.go`

- [x] 6. Optimize ListTraceIDs with Raw SQL DISTINCT

  **What to do**:
  - Replace the current `ListTraceIDs` implementation in `internal/store/postgres/store/store.go` (lines 97-175)
  - **Current problem**: Loads ALL matching spans via ORM, then deduplicates traceIDs in Go. With offset-based pagination, this causes inconsistent results across pages (can miss or duplicate trace IDs).
  - **New approach**: Use raw SQL via `s.client.Query()` (from `IDatabase` embedding `client.DatabaseClient`):
    ```sql
    SELECT DISTINCT trace_id FROM span
    WHERE [filters]
    ORDER BY [sort]
    LIMIT $1 OFFSET $2
    ```
  - **Filter handling**: Build WHERE clause dynamically based on provided parameters (serviceName → join with process table, operationName, spanType, startTime, endTime)
  - **Service name filter optimization**: Use a subquery or JOIN instead of the current two-query approach:
    ```sql
    SELECT DISTINCT s.trace_id FROM span s
    JOIN process p ON s.process_id = p.id
    WHERE p.service_name = $1 AND [other filters]
    ORDER BY s.start_time DESC
    LIMIT $2 OFFSET $3
    ```
  - Use `pgx.NamedArgs` for parameterized queries (consistent with ORM patterns)
  - Return `[]string` of unique trace IDs directly from SQL — no Go-side deduplication
  - Add `ListTraceIDs` method tests (skip when DB unavailable, like existing tests)

  **Must NOT do**:
  - Do NOT change the Store interface signature
  - Do NOT change the function return types or behavior
  - Do NOT bypass the ORM's connection pool — use `s.client` (the IDatabase interface)
  - Do NOT use `*pgxpool.Pool` directly (it's not exposed)

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
    - Reason: Complex SQL query building with dynamic WHERE clauses, needs careful parameterization
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 2 (with T5, T7, T8)
  - **Blocks**: T7, T9
  - **Blocked By**: None

  **References**:

  **Pattern References**:
  - `internal/store/postgres/store/store.go:97-175` — Current ListTraceIDs. Replace entirely with raw SQL. Note the filter parameters and their types.
  - `models/client.go` — `IDatabase` interface with embedded `client.DatabaseClient` providing `Query(ctx, sql, args...)` returning `pgx.Rows`

  **API/Type References**:
  - `internal/store/postgres/store/store.go:42-53` — Store interface. Method signature must remain identical: `ListTraceIDs(ctx context.Context, serviceName, operationName, spanType string, startTime, endTime string, sortBy, sortOrder string, pageSize, offset int) ([]string, error)`
  - `internal/models/trace.go` — Request model for trace listing, to understand filter parameters

  **External References**:
  - pgx.NamedArgs documentation for parameterized query building

  **Acceptance Criteria**:
  - [ ] `go build ./internal/store/...` exits 0
  - [ ] No ORM `spanList.List()` in ListTraceIDs — replaced with raw SQL
  - [ ] SQL uses `SELECT DISTINCT trace_id`
  - [ ] Service name filter uses JOIN or subquery (not two separate queries)
  - [ ] Parameters are properly escaped (no SQL injection)

  **QA Scenarios:**

  ```
  Scenario: ListTraceIDs uses raw SQL DISTINCT
    Tool: Bash
    Preconditions: Go code compiles
    Steps:
      1. grep -n "SELECT DISTINCT\|select distinct" internal/store/postgres/store/store.go
      2. Assert match found
      3. grep -n "spanList.List()\|IsTraceIDEqual" internal/store/postgres/store/store.go
      4. Assert no ORM list calls in ListTraceIDs method
    Expected Result: Raw SQL with DISTINCT, no ORM span list
    Failure Indicators: No SELECT DISTINCT found, ORM spanList.List() still used
    Evidence: .sisyphus/evidence/task-6-distinct-sql.txt

  Scenario: Go build succeeds with raw SQL changes
    Tool: Bash
    Steps:
      1. go build ./...
      2. Assert exit code 0
    Expected Result: Clean build
    Failure Indicators: Compilation errors
    Evidence: .sisyphus/evidence/task-6-build.txt
  ```

  **Commit**: YES
  - Message: `perf(store): optimize ListTraceIDs with raw SQL DISTINCT`
  - Files: `internal/store/postgres/store/store.go`

- [x] 7. Add Read-Through Cache for Trace and Process Lookups

  **What to do**:
  - Extend the existing `pkg/cache/cache.go` usage in the service layer to cover read operations
  - **Trace detail cache**: Cache `GetSpansByTraceID` results. Key: `"read:trace:{traceID}"`, value: span models. Short TTL (e.g., 30s — traces are immutable once written, but new spans may be buffered).
  - **Process lookup cache**: Already partially cached for writes (`"process:{id}"`, `"service:{name}"`). Extend to read path: cache `GetProcessByID` and `GetProcessByServiceName` results.
  - **List query cache**: Do NOT cache list queries (ListTraceIDs, ListSpans, ListProcesses) — these change frequently and are paginated.
  - **Cache invalidation**: Not needed for immutable data (traces/processes). The short TTL (30s) handles eventual consistency with buffered writes.
  - Add cache check in service methods before delegating to store:
    - `GetTrace(ctx, traceID)` → check cache → miss → store.GetSpansByTraceID → cache result → return
    - `GetProcess(ctx, processID)` → check cache → miss → store.GetProcessByID → cache result → return
  - Ensure cached values match the service's return types (not ORM model types)

  **Must NOT do**:
  - Do NOT cache list queries (they're paginated and change frequently)
  - Do NOT create a new cache type — reuse existing `pkg/cache.Cache`
  - Do NOT add complex cache invalidation logic — TTL-based expiry is sufficient
  - Do NOT change the service interface

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
    - Reason: Integration of caching into service layer with type conversion considerations
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 2 (with T5, T6)
  - **Blocks**: T8, T10
  - **Blocked By**: None

  **References**:

  **Pattern References**:
  - `pkg/cache/cache.go` — Cache API: `Set(key, value)`, `Get(key) (value, ok)`, `Delete(key)`, `GetByPrefix(prefix)`. Follow existing key conventions.
  - `internal/service/ingest.go:138-158` — `ensureProcess` already uses cache for process lookup. Follow this pattern for read-through cache.

  **API/Type References**:
  - `internal/service/trace.go` — `GetTrace()` method. Add cache check before store call.
  - `internal/service/process.go` — `GetProcess()` method. Add cache check before store call.
  - `internal/store/postgres/store/store.go:42-53` — Store interface (read methods to cache)

  **Acceptance Criteria**:
  - [ ] `GetTrace` checks cache before store query
  - [ ] `GetProcess` checks cache before store query
  - [ ] Cache keys follow existing convention with `"read:"` prefix
  - [ ] `go build ./...` exits 0

  **QA Scenarios:**

  ```
  Scenario: Read-through cache implemented for trace lookups
    Tool: Bash
    Preconditions: Go code
    Steps:
      1. grep -n "cache\|Cache\|read:trace" internal/service/trace.go
      2. Assert cache check before store.GetSpansByTraceID
    Expected Result: Cache Get() call before store query, Cache Set() after store result
    Failure Indicators: No cache usage in GetTrace method
    Evidence: .sisyphus/evidence/task-7-trace-cache.txt

  Scenario: Go build succeeds with cache changes
    Tool: Bash
    Steps:
      1. go build ./...
      2. Assert exit code 0
    Expected Result: Clean build
    Failure Indicators: Compilation errors
    Evidence: .sisyphus/evidence/task-7-build.txt
  ```

  **Commit**: YES
  - Message: `feat(service): add read-through cache for trace and process lookups`
  - Files: `internal/service/trace.go, internal/service/process.go`

- [x] 8. Refactor cmd/query_service.go to Use Service Layer

  **What to do**:
  - The current `cmd/query_service.go` (411 lines) duplicates ALL read logic, directly using ORM + cache instead of the `service.Service` interface
  - Refactor to delegate to service layer methods, matching the pattern used in `cmd/ingest_service.go` (33 lines, clean delegation)
  - For each gRPC query method (GetTrace, ListTraces, GetSpan, ListSpans, GetProcess, ListProcesses):
    1. Call the corresponding service method
    2. Convert service-layer types to proto types using existing conversion helpers in `pkg/convert/`
  - The proto conversion is the only remaining complexity — service returns domain types, gRPC needs proto types
  - Delete all direct ORM and cache usage from query_service.go
  - Target: reduce from ~411 lines to ~100-150 lines (similar ratio to ingest_service.go)

  **Must NOT do**:
  - Do NOT change proto definitions or gRPC service contracts
  - Do NOT change response formats
  - Do NOT remove any gRPC methods
  - Do NOT add new methods

  **Recommended Agent Profile**:
  - **Category**: `deep`
    - Reason: Large file refactoring (411 lines) with type conversion between service and proto layers
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Parallel Group**: Wave 2 (starts after T6 and T7)
  - **Blocks**: None
  - **Blocked By**: T6 (ListTraceIDs must be in service layer), T7 (cache must be in service layer)

  **References**:

  **Pattern References**:
  - `cmd/ingest_service.go` — THE PATTERN TO FOLLOW. 33 lines, clean delegation: parse proto → call service method → convert result to proto.
  - `cmd/query_service.go` — THE FILE TO REFACTOR. Currently 411 lines of direct ORM + cache + proto conversion. Replace with service delegation.
  - `pkg/convert/span.go` — Proto conversion helpers (SpanTypeToProto, ProtoSpanTypeToString, etc.)

  **API/Type References**:
  - `internal/service/service.go` — Service interface with all query methods: ListTraces, GetTrace, GetSpan, ListSpans, ListProcesses, GetProcess
  - `internal/service/conversion.go` — Service-level type conversion helpers

  **Acceptance Criteria**:
  - [ ] `cmd/query_service.go` no longer imports `models` or `pkg/cache` directly
  - [ ] All gRPC methods delegate to `service.Service` interface
  - [ ] `go build ./cmd/...` exits 0
  - [ ] File reduced to ~100-150 lines

  **QA Scenarios:**

  ```
  Scenario: query_service.go uses service layer, not direct ORM
    Tool: Bash
    Preconditions: Go code
    Steps:
      1. grep -n "models.New\|models.Newspan\|models.Newprocess\|cache.Get\|cache.Set" cmd/query_service.go
      2. Assert exit code 1 (no matches) — no direct ORM/cache usage
      3. grep -n "svc.ListTraces\|svc.GetTrace\|s.svc\." cmd/query_service.go
      4. Assert service delegation calls found
    Expected Result: No ORM imports, service layer calls instead
    Failure Indicators: Direct models.New* or cache.* calls found
    Evidence: .sisyphus/evidence/task-8-service-delegation.txt

  Scenario: Go build succeeds after query service refactor
    Tool: Bash
    Steps:
      1. go build ./...
      2. Assert exit code 0
    Expected Result: Clean build
    Failure Indicators: Compilation errors
    Evidence: .sisyphus/evidence/task-8-build.txt
  ```

  **Commit**: YES
  - Message: `refactor(cmd): migrate gRPC query service to use service layer`
  - Files: `cmd/query_service.go`

- [x] 9. Wire SpanBuffer Lifecycle with Graceful Shutdown — ALREADY DONE

  **What to do**:
  - Integrate the SpanBuffer into the application lifecycle in `cmd/main.go`
  - The SpanBuffer needs to be created during service initialization and stopped during graceful shutdown
  - **Initialization**: Create SpanBuffer in the service constructor or in main.go, pass flush function that uses the store's DB client
  - **Graceful shutdown**: When SIGTERM/SIGINT received, call `buffer.Stop()` BEFORE stopping gRPC/HTTP servers. This ensures all buffered spans are flushed to DB before the process exits.
  - **Order**: signal → drain incoming requests (existing graceful shutdown) → flush buffer → close DB → exit
  - Add environment variable parsing for `BATCH_FLUSH_INTERVAL_MS` and `BATCH_MAX_SIZE` in the config/startup code
  - Log buffer stats on shutdown (spans flushed, buffer size at stop)

  **Must NOT do**:
  - Do NOT change the existing graceful shutdown architecture — extend it
  - Do NOT add new signals or shutdown hooks
  - Do NOT flush synchronously on every request

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
    - Reason: Integration of multiple components (buffer, service, main lifecycle) with ordering requirements
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Parallel Group**: Wave 3
  - **Blocks**: T12
  - **Blocked By**: T5 (SpanBuffer must be integrated into service first)

  **References**:

  **Pattern References**:
  - `cmd/main.go` — Current graceful shutdown: uses `os.Signal` channel, stops HTTP/gRPC servers, calls `store.Exit()`. Insert buffer.Stop() BEFORE store.Exit().
  - `internal/service/ingest.go` — Where SpanBuffer is used. Constructor creates and starts the buffer.

  **API/Type References**:
  - `internal/buffer/span_buffer.go` (from T1) — SpanBuffer lifecycle: `NewSpanBuffer()`, `Start()`, `Stop()`

  **Acceptance Criteria**:
  - [ ] `cmd/main.go` calls buffer.Stop() during graceful shutdown
  - [ ] Buffer.Stop() is called BEFORE store.Exit()
  - [ ] Environment variables parsed: BATCH_FLUSH_INTERVAL_MS, BATCH_MAX_SIZE
  - [ ] `go build ./...` exits 0

  **QA Scenarios:**

  ```
  Scenario: Graceful shutdown flushes buffer
    Tool: Bash
    Preconditions: Go code
    Steps:
      1. grep -n "Stop()\|buffer.Stop\|\.Stop()" cmd/main.go
      2. Assert buffer.Stop() call exists in shutdown sequence
      3. grep -n "Exit()\|store.Exit" cmd/main.go
      4. Assert buffer.Stop() appears BEFORE store.Exit() in code
    Expected Result: Buffer stopped before DB connection closed
    Failure Indicators: No buffer.Stop() found, or called after store.Exit()
    Evidence: .sisyphus/evidence/task-9-shutdown-order.txt

  Scenario: Environment variables for buffer configuration
    Tool: Bash
    Preconditions: Go code
    Steps:
      1. grep -rn "BATCH_FLUSH_INTERVAL\|BATCH_MAX_SIZE" cmd/ internal/
      2. Assert env vars are read and passed to SpanBuffer config
    Expected Result: Env vars found in config/startup code
    Failure Indicators: No references to BATCH_* env vars
    Evidence: .sisyphus/evidence/task-9-env-config.txt
  ```

  **Commit**: YES
  - Message: `feat(service): wire SpanBuffer lifecycle with graceful shutdown`
  - Files: `cmd/main.go, internal/service/service.go`

- [x] 10. Cache Invalidation on Span Flush

  **What to do**:
  - When the SpanBuffer flushes spans to DB, invalidate any cached read results that are affected
  - After successful flush, iterate flushed spans and delete relevant cache keys:
    - `"read:trace:{traceID}"` for each unique traceID in the flushed batch
    - This ensures that subsequent GetTrace calls will fetch fresh data from DB
  - Add a cache invalidation callback to the SpanBuffer flush process
  - The service layer registers this callback when creating the SpanBuffer

  **Must NOT do**:
  - Do NOT add complex cache invalidation with pattern matching
  - Do NOT invalidate list query caches (they're not cached anyway)
  - Do NOT invalidate process caches on span flush (processes don't change)

  **Recommended Agent Profile**:
  - **Category**: `quick`
    - Reason: Small integration — add cache.Delete calls after buffer flush
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 3 (with T9, T11)
  - **Blocks**: None
  - **Blocked By**: T5 (buffer must be integrated), T7 (read cache must exist)

  **References**:

  **Pattern References**:
  - `pkg/cache/cache.go:86-90` — `Delete(key)` method for cache invalidation
  - `internal/service/ingest.go:200-209` — `updateSpanCache` shows the cache key pattern: `"trace:{traceID}"` for span lists. The read cache uses `"read:trace:{traceID}"`.

  **Acceptance Criteria**:
  - [ ] After SpanBuffer flush, cache keys for affected traceIDs are deleted
  - [ ] `go build ./...` exits 0

  **QA Scenarios:**

  ```
  Scenario: Cache invalidation after span flush
    Tool: Bash
    Preconditions: Go code
    Steps:
      1. grep -n "read:trace\|cache.Delete\|invalidate" internal/service/ingest.go internal/buffer/
      2. Assert cache keys deleted after flush
    Expected Result: Cache invalidation logic present in flush callback
    Failure Indicators: No cache.Delete calls after flush
    Evidence: .sisyphus/evidence/task-10-cache-invalidation.txt
  ```

  **Commit**: YES
  - Message: `feat(service): invalidate read cache on span flush`
  - Files: `internal/service/ingest.go, internal/buffer/span_buffer.go`

- [x] 11. Integration Tests for Batching and Caching

  **What to do**:
  - Add integration tests in `internal/service/` that verify the batching and caching work end-to-end
  - **Test 1: Batch write**: Create a service with SpanBuffer, call ReportSpans with N spans, verify all N are flushed to DB (requires test DB, skip if unavailable)
  - **Test 2: Graceful shutdown flush**: Create SpanBuffer, add spans, call Stop(), verify spans persisted
  - **Test 3: Read-through cache**: Call GetTrace twice, verify second call hits cache (mock store to count calls)
  - All tests should follow the existing pattern in `internal/testutil/` — skip when DB unavailable
  - Add tests to `internal/service/ingest_test.go` and `internal/service/trace_test.go`

  **Must NOT do**:
  - Do NOT create flaky tests
  - Do NOT require a running database for all tests (use skip pattern)

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
    - Reason: Multiple integration tests with mocking and skip patterns
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Parallel Group**: Wave 3
  - **Blocks**: F1-F4 (verification wave)
  - **Blocked By**: T5 (batching), T9 (shutdown)

  **References**:

  **Pattern References**:
  - `internal/testutil/testutil.go` — Test helper patterns, skip-when-no-DB pattern
  - `internal/testutil/http.go` — HTTP test helpers
  - `internal/service/ingest.go` — Code under test for batching
  - `internal/store/postgres/store/store.go` — Code under test for DISTINCT queries

  **Acceptance Criteria**:
  - [ ] `internal/service/ingest_test.go` exists with batch write and shutdown tests
  - [ ] `internal/service/trace_test.go` exists with cache tests
  - [ ] `go test ./internal/service/... -count=1` passes (or skips when no DB)
  - [ ] `go build ./...` exits 0

  **QA Scenarios:**

  ```
  Scenario: Integration test files exist
    Tool: Bash
    Preconditions: Go code
    Steps:
      1. test -f internal/service/ingest_test.go && echo "EXISTS"
      2. test -f internal/service/trace_test.go && echo "EXISTS"
      3. grep -c "func Test" internal/service/ingest_test.go internal/service/trace_test.go
    Expected Result: Both files exist with test functions
    Failure Indicators: Files missing, no test functions
    Evidence: .sisyphus/evidence/task-11-test-files.txt

  Scenario: Tests pass (or skip when no DB)
    Tool: Bash
    Steps:
      1. go test ./internal/service/... -count=1 -v
      2. Assert exit code 0 (tests pass or skip)
      3. Assert no panics or unexpected failures
    Expected Result: All tests pass or skip gracefully
    Failure Indicators: Panics, unexpected test failures
    Evidence: .sisyphus/evidence/task-11-tests-pass.txt
  ```

  **Commit**: YES
  - Message: `test: add integration tests for batching and caching`
  - Files: `internal/service/ingest_test.go, internal/service/trace_test.go`

---

## Final Verification Wave (MANDATORY — after ALL implementation tasks)

> 4 review agents run in PARALLEL. ALL must APPROVE. Present consolidated results to user and get explicit "okay" before completing.

- [x] F1. **Plan Compliance Audit** — `oracle`
  Read the plan end-to-end. For each "Must Have": verify implementation exists (read file, curl endpoint, run command). For each "Must NOT Have": search codebase for forbidden patterns — reject with file:line if found. Check evidence files exist in .sisyphus/evidence/. Compare deliverables against plan.
  Output: `Must Have [N/N] | Must NOT Have [N/N] | Tasks [N/N] | VERDICT: APPROVE/REJECT`

- [x] F2. **Code Quality Review** — `unspecified-high`
  Run `go vet ./...` + `cd web && npx tsc --noEmit` + `go test ./...` + `cd web && npx vitest run`. Review all changed files for: `as any`/`@ts-ignore`, empty catches, console.log in prod, commented-out code, unused imports. Check AI slop: excessive comments, over-abstraction, generic names.
  Output: `Build [PASS/FAIL] | Lint [PASS/FAIL] | Tests [N pass/N fail] | Files [N clean/N issues] | VERDICT`

- [x] F3. **Real Manual QA** — `unspecified-high`
  Start from clean state. Execute EVERY QA scenario from EVERY task. Test cross-task integration. Save to `.sisyphus/evidence/final-qa/`.
  Output: `Scenarios [N/N pass] | Integration [N/N] | Edge Cases [N tested] | VERDICT`

- [x] F4. **Scope Fidelity Check** — `deep`
  For each task: read "What to do", read actual diff. Verify 1:1 — everything in spec was built, nothing beyond spec. Check "Must NOT do" compliance. Flag unaccounted changes.
  Output: `Tasks [N/N compliant] | Contamination [CLEAN/N issues] | Unaccounted [CLEAN/N files] | VERDICT`

---

## Commit Strategy

- **T1**: `feat(buffer): add SpanBuffer with time-based flush` - internal/buffer/span_buffer.go
- **T2**: `fix(web): add vitest type definitions for TypeScript` - web/tsconfig.app.json or web/vite.config.ts
- **T3**: `fix(client): resolve goroutine panic in reporter test` - client/reporter_test.go
- **T4**: `fix(web): resolve React anti-patterns in TraceList and SpanList` - web/src/pages/TraceList.tsx, SpanList.tsx
- **T5**: `refactor(service): use SpanBuffer and BulkCreate for span ingestion` - internal/service/ingest.go
- **T6**: `perf(store): optimize ListTraceIDs with raw SQL DISTINCT` - internal/store/postgres/store/store.go
- **T7**: `feat(service): add read-through cache for trace and process lookups` - internal/service/
- **T8**: `refactor(cmd): migrate gRPC query service to use service layer` - cmd/query_service.go
- **T9**: `feat(service): wire SpanBuffer lifecycle with graceful shutdown` - cmd/main.go, internal/service/
- **T10**: `feat(service): invalidate read cache on span flush` - internal/service/
- **T11**: `test: add integration tests for batching and caching` - internal/service/

---

## Success Criteria

### Verification Commands
```bash
go build ./...                    # Expected: exit 0
cd web && npm run build           # Expected: exit 0 (with vitest types fixed)
go test ./client/... -count=1     # Expected: PASS, no panics
cd web && npx vitest run          # Expected: PASS
go vet ./...                      # Expected: exit 0
cd web && npx tsc --noEmit        # Expected: exit 0
```

### Final Checklist
- [x] All "Must Have" present
- [x] All "Must NOT Have" absent
- [x] All tests pass
- [x] SpanBuffer flushes on shutdown
- [x] ListTraceIDs uses DISTINCT
