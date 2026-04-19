# Tracer: Open Source Best Practices & Sphinx Documentation

## TL;DR

> **Quick Summary**: Transform the tracer project into a production-grade open source project by fixing compilation errors, establishing OSS project scaffolding, improving backend/frontend architecture, setting up test infrastructure, creating comprehensive Sphinx documentation, and implementing full CI/CD.
> 
> **Deliverables**:
> - Fixed compilation (project builds cleanly)
> - Complete OSS project files (LICENSE, README, CONTRIBUTING, CoC, SECURITY, GitHub templates)
> - Backend architecture improvements (unified data path, deduplication, validation)
> - Frontend improvements (TanStack Query, custom hooks, production Dockerfile)
> - Test infrastructure (Go testify + Vitest + example tests)
> - Sphinx documentation site (architecture, API reference, deployment guide, client SDK docs)
> - CI/CD pipeline (GitHub Actions: build, lint, test, Docker, release)
> 
> **Estimated Effort**: XL
> **Parallel Execution**: YES - 7 waves
> **Critical Path**: Task 1 → Task 5 → Task 10 → Task 14 → Task 18 → Task 23 → Task 28 → F1-F4

---

## Context

### Original Request
Create a plan for better tracer and open source project. Create Sphinx docs and best practices for tracer application both backend and frontend and open source project requirements.

### Interview Summary
**Key Discussions**:
- Documentation tool: Sphinx (user's explicit choice)
- License: Apache 2.0
- Scope: Full improvement — backend architecture fixes + frontend pattern improvements + OSS project setup + docs + tests + CI/CD
- Tests: Full test setup (Go testify + Vitest + example tests)
- CI/CD: Full (GitHub Actions: build, lint, test, Docker, release)
- Enterprise dependency: Already open source — no blocker
- Generated code: Commit to repo for contributor convenience
- Client SDK: Keep in same repo, document as first-class citizen

**Research Findings**:
- Project: Go 1.25 + React 19 distributed tracing platform (~10K LOC)
- Zero tests, zero docs, zero CI/CD currently
- Custom ORM (enterprise, already OSS), gRPC + HTTP dual API
- Backend issues: dual data path, duplicate utilities, no-op validation, nil OpenTelemetry tracer
- Frontend issues: raw fetch in useEffect (race conditions), no custom hooks, runtime crash bugs
- Compilation errors: 8 errors from stale generated code (missing Name field)
- Frontend runtime bugs: undefined `filtered` variable in TraceList.tsx and SpanList.tsx
- Web Dockerfile is dev-only (no production build)

### Metis Review
**Identified Gaps** (addressed):
- Enterprise dependency: Already OSS — resolved
- Project doesn't compile: Phase 0 gate added (Task 1)
- Frontend runtime crashes: Fixed before TanStack Query migration
- Web Dockerfile dev-only: Production build task added
- Client SDK documentation: First-class documentation task added
- Generated code strategy: Commit to repo — user confirmed
- Dual data path fix: Target architecture explicitly defined (gRPC → service → store → DB)
- Test database strategy: Docker Compose PostgreSQL in CI
- API docs generation: protoc-gen-doc + godoc bridge to Sphinx

---

## Work Objectives

### Core Objective
Transform tracer from a personal project into a production-grade, well-documented, well-tested open source project that contributors can easily adopt.

### Concrete Deliverables
- All `go build ./...` and `cd web && npm run build` pass with zero errors
- Apache 2.0 LICENSE file
- Comprehensive root README.md
- CONTRIBUTING.md, CODE_OF_CONDUCT.md, SECURITY.md
- GitHub issue/PR templates
- Sphinx documentation site with architecture, API reference, deployment guide, client SDK docs
- Unified backend data path (gRPC → service → store → DB)
- TanStack Query + custom hooks in frontend
- Production frontend Dockerfile (multi-stage: node → nginx)
- Go test infrastructure with testify + example tests
- Vitest + React Testing Library with example tests
- GitHub Actions CI/CD pipeline

### Definition of Done
- [ ] `go build ./...` exits with code 0
- [ ] `cd web && npm run build` exits with code 0
- [ ] `go test ./...` passes all tests
- [ ] `cd web && npx vitest run` passes all tests
- [ ] `cd docs && make html` builds Sphinx docs without errors
- [ ] GitHub Actions CI passes on push
- [ ] All OSS project files present and complete

### Must Have
- Project compiles and builds cleanly
- All OSS project files present
- Sphinx docs build without errors
- CI/CD pipeline runs on every PR
- Test infrastructure with example tests
- Backend dual data path unified
- Frontend uses TanStack Query
- Client SDK documented

### Must NOT Have (Guardrails)
- No ORM migration (keep enterprise ORM)
- No proto file structure changes or new RPCs
- No authentication/authorization changes
- No new API endpoints
- No UI redesign or design system changes
- No new microservice architecture
- No WebSocket/SSE support
- No tests for generated code (`models/`, `gen/`)
- No database schema changes
- No AI slop: excessive comments, over-abstraction, generic names
- No premature optimization
- No scope creep into new features

---

## Verification Strategy (MANDATORY)

> **ZERO HUMAN INTERVENTION** - ALL verification is agent-executed. No exceptions.

### Test Decision
- **Infrastructure exists**: NO (creating from scratch)
- **Automated tests**: YES (TDD where applicable, tests-after for refactoring)
- **Framework**: Go - testify + net/http/httptest + google.golang.org/grpc/test; Frontend - Vitest + React Testing Library
- **Test database**: Docker Compose PostgreSQL in CI, same docker-compose.yml used locally

### QA Policy
Every task MUST include agent-executed QA scenarios.
Evidence saved to `.sisyphus/evidence/task-{N}-{scenario-slug}.{ext}`.

- **Backend**: Use Bash (curl) - Send requests, assert status + response fields
- **Frontend**: Use Playwright (playwright skill) - Navigate, interact, assert DOM, screenshot
- **Build verification**: Use Bash - Run build commands, assert exit codes
- **Docs verification**: Use Bash - Run Sphinx build, assert HTML output exists

---

## Execution Strategy

### Parallel Execution Waves

```
Wave 0 (PHASE GATE - Must complete first):
└── Task 1: Fix compilation errors (regenerate proto + ORM) [deep]

Wave 1 (Foundation + OSS Scaffolding - MAX PARALLEL after Wave 0):
├── Task 2: Commit generated code + update .gitignore [quick]
├── Task 3: LICENSE + README.md + Apache 2.0 [quick]
├── Task 4: CONTRIBUTING.md + CODE_OF_CONDUCT.md + SECURITY.md [writing]
├── Task 5: GitHub issue/PR templates + dependabot [quick]
├── Task 6: Fix frontend runtime bugs [quick]
├── Task 7: Production web Dockerfile [quick]
└── Task 8: Remove dead code (nil tracer, unused middleware, duplicate config) [quick]

Wave 2 (Backend Architecture Fixes - after Wave 0):
├── Task 9: Extract shared utilities to pkg/ (paging, strutil, proto conversion) [unspecified-high]
├── Task 10: Unify gRPC data path (gRPC → service → store → DB) [deep]
├── Task 11: Implement validation methods [unspecified-high]
├── Task 12: Go package documentation (doc.go + package comments) [writing]
└── Task 13: Health check endpoint [quick]

Wave 3 (Frontend Improvements - after Wave 1):
├── Task 14: Install + configure TanStack Query [unspecified-high]
├── Task 15: Extract custom hooks (useTraces, useSpans, useTraceDetail) [unspecified-high]
├── Task 16: Refactor pages to use hooks + TanStack Query [visual-engineering]
├── Task 17: Error boundary + loading states [visual-engineering]
└── Task 18: Frontend type safety improvements [unspecified-high]

Wave 4 (Test Infrastructure - after Waves 2 + 3):
├── Task 19: Go test infrastructure setup (testify + test helpers) [unspecified-high]
├── Task 20: Backend example tests (store, service, handler, gRPC) [deep]
├── Task 21: Vitest + React Testing Library setup [unspecified-high]
├── Task 22: Frontend example tests (hooks, components, pages) [unspecified-high]
└── Task 23: Client SDK tests [unspecified-high]

Wave 5 (Sphinx Documentation - after Wave 2):
├── Task 24: Sphinx project setup + configuration [quick]
├── Task 25: Architecture documentation [writing]
├── Task 26: API reference documentation (gRPC + HTTP) [writing]
├── Task 27: Client SDK documentation [writing]
├── Task 28: Deployment + configuration guide [writing]
└── Task 29: Contributing + development guide [writing]

Wave 6 (CI/CD - after Wave 4):
├── Task 30: GitHub Actions CI workflow (build + lint + test) [unspecified-high]
├── Task 31: GitHub Actions Docker build + publish to GHCR [unspecified-high]
├── Task 32: GitHub Actions release workflow (goreleaser + semver) [unspecified-high]
└── Task 33: Docs deployment (GitHub Pages) [quick]

Wave FINAL (After ALL tasks — 4 parallel reviews, then user okay):
├── Task F1: Plan compliance audit (oracle)
├── Task F2: Code quality review (unspecified-high)
├── Task F3: Real manual QA (unspecified-high + playwright)
└── Task F4: Scope fidelity check (deep)
-> Present results -> Get explicit user okay

Critical Path: Task 1 → Task 10 → Task 20 → Task 30 → F1-F4
Parallel Speedup: ~60% faster than sequential
Max Concurrent: 7 (Wave 1)
```

### Dependency Matrix

| Task | Depends On | Blocks | Wave |
|------|-----------|--------|------|
| 1 | - | 2-13, 19-33 | 0 |
| 2 | 1 | 19, 30 | 1 |
| 3 | 1 | 5, 24 | 1 |
| 4 | 1 | 29 | 1 |
| 5 | 3 | 30 | 1 |
| 6 | 1 | 14 | 1 |
| 7 | 1 | 31 | 1 |
| 8 | 1 | 10, 30 | 1 |
| 9 | 1 | 10 | 2 |
| 10 | 8, 9 | 12, 20 | 2 |
| 11 | 1 | 20 | 2 |
| 12 | 10 | 24, 26 | 2 |
| 13 | 1 | 30 | 2 |
| 14 | 6 | 15 | 3 |
| 15 | 14 | 16, 22 | 3 |
| 16 | 15 | 17, 22 | 3 |
| 17 | 16 | 22 | 3 |
| 18 | 16 | 22 | 3 |
| 19 | 2, 11 | 20 | 4 |
| 20 | 10, 11, 19 | 30 | 4 |
| 21 | 14 | 22 | 4 |
| 22 | 15, 16, 18, 21 | 30 | 4 |
| 23 | 1 | 30 | 4 |
| 24 | 3 | 25-29 | 5 |
| 25 | 12, 24 | 30 | 5 |
| 26 | 12, 24 | 30 | 5 |
| 27 | 24 | 30 | 5 |
| 28 | 7, 24 | 30 | 5 |
| 29 | 4, 24 | 30 | 5 |
| 30 | 20, 22, 25 | 31, 32 | 6 |
| 31 | 7, 30 | F1-F4 | 6 |
| 32 | 30 | F1-F4 | 6 |
| 33 | 24, 30 | F1-F4 | 6 |

### Agent Dispatch Summary

- **Wave 0**: 1 task — T1 → `deep`
- **Wave 1**: 7 tasks — T2, T3, T5-T8 → `quick`, T4 → `writing`
- **Wave 2**: 5 tasks — T9, T11 → `unspecified-high`, T10 → `deep`, T12 → `writing`, T13 → `quick`
- **Wave 3**: 5 tasks — T14, T15, T18 → `unspecified-high`, T16, T17 → `visual-engineering`
- **Wave 4**: 5 tasks — T19, T21-T23 → `unspecified-high`, T20 → `deep`
- **Wave 5**: 6 tasks — T24 → `quick`, T25-T29 → `writing`
- **Wave 6**: 4 tasks — T30-T32 → `unspecified-high`, T33 → `quick`
- **FINAL**: 4 tasks — F1 → `oracle`, F2-F3 → `unspecified-high`, F4 → `deep`

---

## TODOs

- [x] 1. Fix Compilation Errors (Regenerate Proto + ORM Code)

  **What to do**:
  - Add `name` field to `proto/common.proto` Span and Process message definitions
  - Regenerate protobuf Go code: `make proto` (or `protoc --go_out=. --go-grpc_out=. proto/`)
  - Regenerate ORM models: `make orm` (or `go run generate/main.go`)
  - Run `go build ./...` and verify zero errors
  - Update `.gitignore` to stop ignoring `gen/` and `models/` (we will commit them)
  - This is the PHASE 0 GATE — nothing else proceeds until `go build ./...` passes

  **Must NOT do**:
  - Do not change proto RPC definitions or service structure
  - Do not modify the enterprise ORM code generator
  - Do not change database schema beyond what's needed for the `name` field

  **Recommended Agent Profile**:
  - **Category**: `deep`
    - Reason: Requires understanding proto/ORM code generation pipeline and debugging compilation errors
  - **Skills**: []
  - **Skills Evaluated but Omitted**:
    - `git-master`: Not needed — no git operations in this task

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Parallel Group**: Wave 0 (sequential — blocks everything)
  - **Blocks**: Tasks 2-33, F1-F4
  - **Blocked By**: None (can start immediately)

  **References**:

  **Pattern References** (existing code to follow):
  - `proto/common.proto:1-80` — Current proto definitions for Span, Process. Add `name` field here
  - `proto/ingest.proto` — IngestService proto (verify no changes needed)
  - `proto/query.proto` — QueryService proto (verify no changes needed)
  - `db_models/span.go` — Span database schema definition (verify `name` field exists)
  - `db_models/process.go` — Process database schema definition (verify `name` field exists)
  - `generate/main.go` — ORM code generator entry point (run this to regenerate)
  - `Makefile` — Contains `proto` and `orm` targets for regeneration

  **API/Type References** (contracts to implement against):
  - `gen/tracerv1/common.pb.go` — Current generated protobuf code (will be overwritten)
  - `models/span.go` — Current generated ORM model (will be overwritten)
  - `models/process.go` — Current generated ORM model (will be overwritten)

  **WHY Each Reference Matters**:
  - `proto/common.proto`: The source of truth for gRPC types. The `name` field must be added here first.
  - `Makefile`: Contains the exact commands to regenerate code — use these targets.
  - `generate/main.go`: The ORM code generator — must be run after proto regeneration.

  **Acceptance Criteria**:

  **QA Scenarios (MANDATORY):**

  ```
  Scenario: Project compiles after regeneration
    Tool: Bash
    Preconditions: proto and ORM code regenerated
    Steps:
      1. Run `go build ./...`
      2. Assert exit code is 0
      3. Assert no error output
    Expected Result: Zero compilation errors, clean build
    Failure Indicators: Non-zero exit code, any "undefined" or "missing" errors
    Evidence: .sisyphus/evidence/task-1-build-success.txt

  Scenario: Generated code contains Name field
    Tool: Bash
    Preconditions: Code regenerated
    Steps:
      1. Run `grep -c "Name" gen/tracerv1/common.pb.go`
      2. Assert count > 0
      3. Run `grep -c "GetName" models/span.go`
      4. Assert count > 0
    Expected Result: Name field present in generated proto and ORM code
    Failure Indicators: Zero matches for Name/GetName
    Evidence: .sisyphus/evidence/task-1-name-field-present.txt

  Scenario: Client SDK compiles
    Tool: Bash
    Preconditions: Proto code regenerated
    Steps:
      1. Run `go build ./client/...`
      2. Assert exit code is 0
    Expected Result: Client SDK compiles without errors
    Failure Indicators: Non-zero exit code
    Evidence: .sisyphus/evidence/task-1-client-build.txt
  ```

  **Commit**: YES (standalone)
  - Message: `fix: regenerate proto and ORM models to fix compilation errors`
  - Files: `proto/common.proto`, `gen/`, `models/`, `.gitignore`
  - Pre-commit: `go build ./...`

- [x] 2. Commit Generated Code + Update .gitignore

  **What to do**:
  - Remove `gen/` and `models/` from `.gitignore` (so generated code is committed)
  - Stage and commit the regenerated `gen/` and `models/` directories
  - Add a `GENERATED.md` file explaining which directories are auto-generated and how to regenerate
  - Verify `git status` shows clean working tree after commit

  **Must NOT do**:
  - Do not modify generated code manually
  - Do not remove the Makefile targets for regeneration

  **Recommended Agent Profile**:
  - **Category**: `quick`
    - Reason: Simple git operations and file creation
  - **Skills**: [`git-master`]
    - `git-master`: Needed for proper git staging and commit

  **Parallelization**:
  - **Can Run In Parallel**: YES (with Tasks 3-8)
  - **Parallel Group**: Wave 1
  - **Blocks**: Tasks 19, 30
  - **Blocked By**: Task 1

  **References**:

  **Pattern References**:
  - `.gitignore` — Current gitignore rules (remove gen/ and models/ entries)

  **WHY Each Reference Matters**:
  - `.gitignore`: Must edit to stop ignoring generated directories

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: Generated code is tracked by git
    Tool: Bash
    Preconditions: .gitignore updated, files staged
    Steps:
      1. Run `git ls-files gen/ models/`
      2. Assert output contains files from both directories
    Expected Result: gen/ and models/ files are tracked
    Failure Indicators: Empty output or "fatal: pathspec"
    Evidence: .sisyphus/evidence/task-2-git-tracked.txt

  Scenario: GENERATED.md exists with regeneration instructions
    Tool: Bash
    Preconditions: File created
    Steps:
      1. Run `test -f GENERATED.md && echo "exists"`
      2. Assert output is "exists"
    Expected Result: GENERATED.md present
    Failure Indicators: "No such file"
    Evidence: .sisyphus/evidence/task-2-generated-md.txt
  ```

  **Commit**: YES (groups with Task 1)
  - Message: `chore: commit generated code and add regeneration guide`
  - Files: `.gitignore`, `GENERATED.md`

- [x] 3. LICENSE + README.md + Apache 2.0

  **What to do**:
  - Create `LICENSE` file with full Apache 2.0 license text
  - Create comprehensive root `README.md` with:
    - Project title + description (distributed tracing platform)
    - Features list (gRPC ingest, HTTP query, React UI, Go client SDK)
    - Architecture overview (diagram or description of components)
    - Quick start (docker compose up)
    - Configuration (env vars table from .env.example)
    - API overview (gRPC + HTTP endpoints)
    - Client SDK usage example (from examples/basic/main.go)
    - Tech stack (Go, React, PostgreSQL, gRPC, protobuf)
    - Contributing link (→ CONTRIBUTING.md)
    - License notice (Apache 2.0)
    - Badges placeholder (CI status, license, go report)
  - Replace `web/README.md` with project-specific frontend documentation

  **Must NOT do**:
  - Do not add placeholder/to-do content — all sections must be substantive
  - Do not over-document internal architecture details (save for Sphinx docs)

  **Recommended Agent Profile**:
  - **Category**: `quick`
    - Reason: Standard file creation with known content
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (with Tasks 2, 4-8)
  - **Parallel Group**: Wave 1
  - **Blocks**: Tasks 5, 24
  - **Blocked By**: Task 1

  **References**:

  **Pattern References**:
  - `examples/basic/main.go` — Client SDK usage example to include in README
  - `.env.example` — Configuration variables to document
  - `docker-compose.yml` — Quick start instructions
  - `proto/ingest.proto` + `proto/query.proto` — gRPC service definitions for API overview
  - `internal/handler/setup_endpoints.go` — HTTP endpoints for API overview

  **WHY Each Reference Matters**:
  - `examples/basic/main.go`: Provides real usage code for README example
  - `.env.example`: Lists all config vars that need documenting
  - `docker-compose.yml`: Defines the quick start command

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: LICENSE file is valid Apache 2.0
    Tool: Bash
    Preconditions: LICENSE file created
    Steps:
      1. Run `head -1 LICENSE`
      2. Assert output contains "Apache License"
      3. Run `grep -c "WITHOUT WARRANTIES" LICENSE`
      4. Assert count > 0
    Expected Result: Valid Apache 2.0 license file
    Failure Indicators: Wrong license text or empty file
    Evidence: .sisyphus/evidence/task-3-license.txt

  Scenario: README contains required sections
    Tool: Bash
    Preconditions: README.md created
    Steps:
      1. Run `grep -c "## " README.md`
      2. Assert count >= 8 (at least 8 sections)
      3. Run `grep "Quick Start" README.md`
      4. Assert match found
      5. Run `grep "Apache 2.0" README.md`
      6. Assert match found
    Expected Result: README with all required sections
    Failure Indicators: Missing sections or placeholder content
    Evidence: .sisyphus/evidence/task-3-readme.txt
  ```

  **Commit**: YES (standalone)
  - Message: `chore: add Apache 2.0 LICENSE and comprehensive README.md`
  - Files: `LICENSE`, `README.md`, `web/README.md`

- [x] 4. CONTRIBUTING.md + CODE_OF_CONDUCT.md + SECURITY.md

  **What to do**:
  - Create `CONTRIBUTING.md` with:
    - Development environment setup (Go, Node.js, Docker, protoc)
    - How to build and run locally (`docker compose up`, `make build`)
    - Code style expectations (Go: gofmt, golint; Frontend: eslint, prettier)
    - PR process (fork, branch, commit conventions)
    - Commit message convention (conventional commits)
    - How to regenerate code (`make proto`, `make orm`)
    - Testing requirements (`go test ./...`, `cd web && npx vitest run`)
  - Create `CODE_OF_CONDUCT.md` using Contributor Covenant v2.1
  - Create `SECURITY.md` with vulnerability reporting process (GitHub Issues or email)

  **Must NOT do**:
  - Do not create overly bureaucratic contribution rules
  - Keep it welcoming and practical

  **Recommended Agent Profile**:
  - **Category**: `writing`
    - Reason: Policy and process documentation requires clear, professional writing
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (with Tasks 2-3, 5-8)
  - **Parallel Group**: Wave 1
  - **Blocks**: Task 29
  - **Blocked By**: Task 1

  **References**:

  **Pattern References**:
  - `Makefile` — Build targets to document
  - `.env.example` — Environment setup
  - `docker-compose.yml` — Local development setup
  - `web/package.json` — Frontend scripts to document

  **WHY Each Reference Matters**:
  - `Makefile`: Contains the exact commands contributors need
  - `.env.example`: Shows what environment variables need configuring

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: All OSS policy files exist
    Tool: Bash
    Preconditions: Files created
    Steps:
      1. Run `test -f CONTRIBUTING.md && echo "yes" || echo "no"`
      2. Assert "yes"
      3. Run `test -f CODE_OF_CONDUCT.md && echo "yes" || echo "no"`
      4. Assert "yes"
      5. Run `test -f SECURITY.md && echo "yes" || echo "no"`
      6. Assert "yes"
    Expected Result: All three files exist
    Failure Indicators: Any "no" response
    Evidence: .sisyphus/evidence/task-4-oss-files.txt

  Scenario: CONTRIBUTING.md references correct build commands
    Tool: Bash
    Preconditions: File created
    Steps:
      1. Run `grep "docker compose" CONTRIBUTING.md`
      2. Assert match found
      3. Run `grep "go test" CONTRIBUTING.md`
      4. Assert match found
    Expected Result: Contributing guide references actual build/test commands
    Failure Indicators: Missing build/test instructions
    Evidence: .sisyphus/evidence/task-4-contributing-content.txt
  ```

  **Commit**: YES (groups with Task 3)
  - Message: `chore: add CONTRIBUTING.md, CODE_OF_CONDUCT.md, SECURITY.md`
  - Files: `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, `SECURITY.md`

- [x] 5. GitHub Issue/PR Templates + Dependabot

  **What to do**:
  - Create `.github/ISSUE_TEMPLATE/bug_report.yml` — structured bug report form
  - Create `.github/ISSUE_TEMPLATE/feature_request.yml` — structured feature request form
  - Create `.github/ISSUE_TEMPLATE/config.yml` — blank issue allowed, link to discussions
  - Create `.github/PULL_REQUEST_TEMPLATE.md` — PR checklist with description, changes, testing
  - Create `.github/dependabot.yml` — enable Dependabot for Go modules + npm with weekly checks
  - Create `.github/CODEOWNERS` — default codeowner (project maintainer)

  **Must NOT do**:
  - Do not create overly complex issue templates — keep them simple and welcoming
  - Do not add CODEOWNERS for files that don't exist yet

  **Recommended Agent Profile**:
  - **Category**: `quick`
    - Reason: Standard GitHub community file creation
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (with Tasks 2-4, 6-8)
  - **Parallel Group**: Wave 1
  - **Blocks**: Task 30
  - **Blocked By**: Task 3

  **References**:

  **Pattern References**:
  - `README.md` — Project info for template descriptions (created in Task 3)

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: GitHub templates are valid YAML
    Tool: Bash
    Preconditions: Files created
    Steps:
      1. Run `python3 -c "import yaml; yaml.safe_load(open('.github/ISSUE_TEMPLATE/bug_report.yml'))"`
      2. Assert exit code 0
      3. Run `python3 -c "import yaml; yaml.safe_load(open('.github/ISSUE_TEMPLATE/feature_request.yml'))"`
      4. Assert exit code 0
      5. Run `python3 -c "import yaml; yaml.safe_load(open('.github/dependabot.yml'))"`
      6. Assert exit code 0
    Expected Result: All YAML files parse without errors
    Failure Indicators: Non-zero exit code from yaml parsing
    Evidence: .sisyphus/evidence/task-5-github-templates.txt
  ```

  **Commit**: YES (groups with Task 3)
  - Message: `chore: add GitHub issue/PR templates and dependabot config`
  - Files: `.github/`

- [x] 6. Fix Frontend Runtime Bugs

  **What to do**:
  - Fix `TraceList.tsx` line ~187: undefined `filtered` variable — declare or replace with correct logic
  - Fix `SpanList.tsx` line ~175: undefined `filtered` variable — same fix
  - Fix race conditions in useEffect hooks in TraceList, TraceDetail, SpanList:
    - Use AbortController for fetch cancellation instead of boolean cancel flags
    - Ensure cleanup functions properly abort pending requests
  - Verify `cd web && npx tsc --noEmit` passes with zero errors
  - Verify `cd web && npm run build` passes

  **Must NOT do**:
  - Do not add TanStack Query yet (Task 14)
  - Do not refactor page structure — only fix bugs
  - Do not change the API client structure

  **Recommended Agent Profile**:
  - **Category**: `quick`
    - Reason: Targeted bug fixes in specific files
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (with Tasks 2-5, 7-8)
  - **Parallel Group**: Wave 1
  - **Blocks**: Task 14
  - **Blocked By**: Task 1

  **References**:

  **Pattern References**:
  - `web/src/pages/TraceList.tsx:170-200` — Contains undefined `filtered` variable and race condition
  - `web/src/pages/SpanList.tsx:160-190` — Contains undefined `filtered` variable and race condition
  - `web/src/pages/TraceDetail.tsx` — Contains race condition pattern with cancel flag

  **API/Type References**:
  - `web/src/api/client.ts` — API client (may need AbortSignal support)

  **WHY Each Reference Matters**:
  - `TraceList.tsx:170-200`: Exact location of the `filtered` bug
  - `SpanList.tsx:160-190`: Exact location of the `filtered` bug
  - `client.ts`: Needs AbortController integration for proper race condition fix

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: Frontend compiles without errors
    Tool: Bash
    Preconditions: Bugs fixed
    Steps:
      1. Run `cd web && npx tsc --noEmit`
      2. Assert exit code 0
    Expected Result: Zero TypeScript errors
    Failure Indicators: Non-zero exit code or type errors
    Evidence: .sisyphus/evidence/task-6-tsc-noemit.txt

  Scenario: Frontend builds successfully
    Tool: Bash
    Preconditions: Bugs fixed
    Steps:
      1. Run `cd web && npm run build`
      2. Assert exit code 0
      3. Assert `web/dist/index.html` exists
    Expected Result: Production build succeeds
    Failure Indicators: Build failure or missing output
    Evidence: .sisyphus/evidence/task-6-build-success.txt

  Scenario: No race conditions in useEffect hooks
    Tool: Bash
    Preconditions: AbortController pattern implemented
    Steps:
      1. Run `grep -c "AbortController" web/src/pages/TraceList.tsx web/src/pages/SpanList.tsx web/src/pages/TraceDetail.tsx`
      2. Assert count >= 3 (one per page)
    Expected Result: All pages use proper cancellation
    Failure Indicators: Missing AbortController usage
    Evidence: .sisyphus/evidence/task-6-abortcontroller.txt
  ```

  **Commit**: YES (groups with Task 7)
  - Message: `fix: fix frontend runtime bugs and race conditions`
  - Files: `web/src/pages/TraceList.tsx`, `web/src/pages/SpanList.tsx`, `web/src/pages/TraceDetail.tsx`, `web/src/api/client.ts`
  - Pre-commit: `cd web && npx tsc --noEmit`

- [x] 7. Production Web Dockerfile

  **What to do**:
  - Replace `web/Dockerfile` (currently dev-only with `npm run dev`) with a multi-stage production build:
    - Stage 1: `node:22-alpine` — install deps + build (`npm run build`)
    - Stage 2: `nginx:alpine` — serve static files from `dist/`
  - Create `web/nginx.conf` with:
    - SPA routing (fallback to index.html)
    - Gzip compression
    - Cache headers for static assets
  - Update `docker-compose.yml` to use the production build for the web service
  - Verify `docker compose build web` succeeds

  **Must NOT do**:
  - Do not remove the dev server configuration (vite.config.ts proxy is still needed for local dev)
  - Do not change the backend Dockerfile

  **Recommended Agent Profile**:
  - **Category**: `quick`
    - Reason: Standard Docker multi-stage build pattern
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (with Tasks 2-6, 8)
  - **Parallel Group**: Wave 1
  - **Blocks**: Tasks 28, 31
  - **Blocked By**: Task 1

  **References**:

  **Pattern References**:
  - `Dockerfile` — Backend multi-stage build (follow similar pattern)
  - `docker-compose.yml` — Current compose configuration
  - `web/vite.config.ts` — Build configuration

  **WHY Each Reference Matters**:
  - `Dockerfile`: Existing multi-stage Go build pattern to follow
  - `docker-compose.yml`: Must update web service definition

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: Web Docker image builds
    Tool: Bash
    Preconditions: Dockerfile updated
    Steps:
      1. Run `docker compose build web`
      2. Assert exit code 0
    Expected Result: Web service builds without errors
    Failure Indicators: Non-zero exit code
    Evidence: .sisyphus/evidence/task-7-docker-build.txt

  Scenario: Docker image contains nginx + built assets
    Tool: Bash
    Preconditions: Image built
    Steps:
      1. Run `docker compose run --rm web ls /usr/share/nginx/html/index.html`
      2. Assert file exists
    Expected Result: Built index.html served by nginx
    Failure Indicators: File not found
    Evidence: .sisyphus/evidence/task-7-nginx-assets.txt
  ```

  **Commit**: YES (groups with Task 6)
  - Message: `feat: add production web Dockerfile with nginx`
  - Files: `web/Dockerfile`, `web/nginx.conf`, `docker-compose.yml`

- [x] 8. Remove Dead Code

  **What to do**:
  - Remove nil `trace.Tracer` parameter from `handler.SetHandlers()` in `cmd/main.go` (currently passed as `nil`)
  - Remove unused `MaxBodySize` middleware from `pkg/middleware/auth.go` if not wired up
  - Remove `pkg/config/config.go` which duplicates `internal/configs/configs.go`
  - Remove unused `pkg/base_handler/handler.go` struct (handlers are function-based, not struct-based)
  - Run `go build ./...` after each removal to verify nothing breaks

  **Must NOT do**:
  - Do not remove any wired-up middleware or used utilities
  - Do not refactor working code — only remove dead code
  - Use `lsp_find_references` before removing each item to confirm zero usage

  **Recommended Agent Profile**:
  - **Category**: `quick`
    - Reason: Targeted removal with verification
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (with Tasks 2-7)
  - **Parallel Group**: Wave 1
  - **Blocks**: Tasks 10, 30
  - **Blocked By**: Task 1

  **References**:

  **Pattern References**:
  - `cmd/main.go` — Entry point with nil tracer: `handler.SetHandlers(svc, nil)`
  - `pkg/middleware/auth.go` — Contains unused `MaxBodySize` middleware
  - `pkg/config/config.go` — Duplicates `internal/configs/configs.go`
  - `pkg/base_handler/handler.go` — Unused struct-based handler

  **WHY Each Reference Matters**:
  - `cmd/main.go`: Must verify tracer param is truly unused before removing
  - `pkg/config/config.go`: Must verify `internal/configs/` covers all usage

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: Project compiles after dead code removal
    Tool: Bash
    Preconditions: Dead code removed
    Steps:
      1. Run `go build ./...`
      2. Assert exit code 0
    Expected Result: Clean build after removal
    Failure Indicators: Compilation errors
    Evidence: .sisyphus/evidence/task-8-build-after-removal.txt

  Scenario: No references to removed items
    Tool: Bash
    Preconditions: Code removed
    Steps:
      1. Run `grep -r "MaxBodySize" --include="*.go" .`
      2. Assert no matches (excluding vendor)
      3. Run `grep -r "pkg/config" --include="*.go" .`
      4. Assert no matches in non-generated code
    Expected Result: Zero references to removed code
    Failure Indicators: Remaining references
    Evidence: .sisyphus/evidence/task-8-no-references.txt
  ```

  **Commit**: YES (standalone)
  - Message: `refactor: remove dead code (nil tracer, unused middleware, duplicate config)`
  - Files: `cmd/main.go`, `pkg/middleware/auth.go`, `pkg/config/`, `pkg/base_handler/handler.go`
  - Pre-commit: `go build ./...`

- [x] 9. Extract Shared Utilities to pkg/

  **What to do**:
  - Create `pkg/paging/paging.go` with `DecodePageToken` and `EncodePageToken` functions
    - Extract from `internal/service/trace.go:111-128` (decodePageToken/encodePageToken)
    - Extract from `cmd/query_service.go:412-429` (duplicate implementations)
  - Create `pkg/strutil/strutil.go` with `DerefStr`, `DerefStrDefault`, `StrPtr` functions
    - Extract from `internal/service/conversion.go:120-132` (derefStr/derefStrDefault)
    - Extract from `cmd/query_service.go:431-443` (duplicate implementations)
    - Extract from `cmd/ingest_service.go:248` (strPtr)
  - Create `pkg/convert/span.go` with `ProtoSpanTypeToString` and `StringToProtoSpanType` functions
    - Extract from `cmd/query_service.go:445-458` (protoSpanType/spanTypeToString)
    - Extract from `cmd/ingest_service.go:224-237` (duplicate implementations)
  - Update all call sites to use the new shared packages
  - Run `go build ./...` after each extraction

  **Must NOT do**:
  - Do not change the function signatures or behavior — pure extraction
  - Do not add new utility functions beyond what's being extracted
  - Use `lsp_find_references` on each function before moving to confirm all call sites are updated

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
    - Reason: Multi-file refactoring requiring careful reference tracking
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (with Tasks 10-13, partially)
  - **Parallel Group**: Wave 2
  - **Blocks**: Task 10
  - **Blocked By**: Task 1

  **References**:

  **Pattern References**:
  - `internal/service/trace.go:111-128` — Source of page token functions
  - `cmd/query_service.go:412-429` — Duplicate page token functions
  - `internal/service/conversion.go:120-132` — Source of string helper functions
  - `cmd/query_service.go:431-443` — Duplicate string helpers
  - `cmd/ingest_service.go:224-237` — Duplicate span type conversion
  - `cmd/ingest_service.go:248` — strPtr function
  - `pkg/cache/cache.go` — Example of existing pkg/ structure to follow

  **WHY Each Reference Matters**:
  - These are the EXACT locations of duplicated code. The agent must extract from these exact lines.
  - `pkg/cache/cache.go`: Shows the pattern for creating new pkg/ subpackages.

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: Shared utility packages compile
    Tool: Bash
    Preconditions: Utilities extracted
    Steps:
      1. Run `go build ./pkg/paging/ ./pkg/strutil/ ./pkg/convert/`
      2. Assert exit code 0
    Expected Result: New packages compile cleanly
    Failure Indicators: Compilation errors in new packages
    Evidence: .sisyphus/evidence/task-9-pkg-build.txt

  Scenario: No duplicate implementations remain
    Tool: Bash
    Preconditions: All call sites updated
    Steps:
      1. Run `grep -c "decodePageToken" internal/service/trace.go cmd/query_service.go`
      2. Assert count is 0 (or only import references)
      3. Run `grep -c "derefStr" internal/service/conversion.go cmd/query_service.go`
      4. Assert count is 0
    Expected Result: Old duplicate implementations removed
    Failure Indicators: Non-zero count of old function definitions
    Evidence: .sisyphus/evidence/task-9-no-dupes.txt

  Scenario: Full project compiles
    Tool: Bash
    Preconditions: All refactoring done
    Steps:
      1. Run `go build ./...`
      2. Assert exit code 0
    Expected Result: Clean build
    Failure Indicators: Non-zero exit
    Evidence: .sisyphus/evidence/task-9-full-build.txt
  ```

  **Commit**: YES (standalone)
  - Message: `refactor: extract shared utilities to pkg/ (paging, strutil, convert)`
  - Files: `pkg/paging/`, `pkg/strutil/`, `pkg/convert/`, `internal/service/`, `cmd/`

- [x] 10. Unify gRPC Data Path (gRPC → Service → Store → DB)

  **What to do**:
  - Add ingest methods to the `Service` interface in `internal/service/service.go`:
    - `ReportSpans(ctx, spans []*Span) ([]string, error)` — create spans, return IDs
    - `RegisterProcess(ctx, process *Process) (string, error)` — register or get existing process
  - Implement these methods in new file `internal/service/ingest.go`:
    - Reuse logic from `cmd/ingest_service.go` (ensureProcess, span creation)
    - Use the Store layer for all database operations (no direct ORM access)
    - Move cache write-through logic into the service layer (currently only in gRPC handlers)
  - Refactor `cmd/ingest_service.go`:
    - IngestService handlers now call `service.ReportSpans()` and `service.RegisterProcess()`
    - Remove direct ORM/database access from gRPC handlers
    - Remove `ensureProcess` function (moved to service layer)
  - Refactor `cmd/query_service.go`:
    - QueryService handlers now use shared `pkg/paging`, `pkg/strutil`, `pkg/convert` packages
    - Remove duplicate helper functions
  - Both gRPC and HTTP now follow: handler → service → store → DB
  - Run `go build ./...` to verify

  **Must NOT do**:
  - Do not change proto definitions or gRPC service structure
  - Do not change the HTTP handler → service → store path (it's already correct)
  - Do not change the Store interface or database queries
  - Do not remove the cache — move it into the service layer

  **Recommended Agent Profile**:
  - **Category**: `deep`
    - Reason: Significant architectural refactoring requiring understanding of the full data flow
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: NO (depends on Tasks 8, 9)
  - **Parallel Group**: Wave 2 (sequential after T8, T9)
  - **Blocks**: Tasks 12, 20
  - **Blocked By**: Tasks 8, 9

  **References**:

  **Pattern References**:
  - `internal/service/service.go` — Current Service interface (add ingest methods here)
  - `internal/service/trace.go` — Example of how service methods are implemented (follow this pattern)
  - `internal/service/span.go` — Span service implementation (follow this pattern)
  - `internal/store/postgres/store/store.go` — Store interface (ingest service should use this)

  **API/Type References**:
  - `cmd/ingest_service.go` — Current gRPC ingest implementation (logic to move to service layer)
  - `cmd/query_service.go` — Current gRPC query implementation (update to use shared packages)
  - `pkg/cache/cache.go` — Cache layer (move usage to service layer)

  **WHY Each Reference Matters**:
  - `internal/service/service.go`: The target interface where new ingest methods will be added
  - `cmd/ingest_service.go`: Contains the logic to extract — especially `ensureProcess` and span creation
  - `internal/service/trace.go`: Pattern to follow for implementing new service methods
  - `pkg/cache/cache.go`: Cache currently used only by gRPC — must be shared

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: Project compiles after refactoring
    Tool: Bash
    Preconditions: gRPC handlers refactored
    Steps:
      1. Run `go build ./...`
      2. Assert exit code 0
    Expected Result: Clean build
    Failure Indicators: Non-zero exit
    Evidence: .sisyphus/evidence/task-10-build.txt

  Scenario: gRPC handlers use service layer
    Tool: Bash
    Preconditions: Refactoring complete
    Steps:
      1. Run `grep -c "service\." cmd/ingest_service.go`
      2. Assert count > 0
      3. Run `grep -c "IDatabase\|models\.Create" cmd/ingest_service.go`
      4. Assert count is 0 (no direct ORM access)
    Expected Result: gRPC handlers delegate to service layer
    Failure Indicators: Direct ORM/database access in gRPC handlers
    Evidence: .sisyphus/evidence/task-10-grpc-service.txt

  Scenario: Service interface has ingest methods
    Tool: Bash
    Preconditions: Interface updated
    Steps:
      1. Run `grep -c "ReportSpans\|RegisterProcess" internal/service/service.go`
      2. Assert count >= 2
    Expected Result: Service interface includes ingest methods
    Failure Indicators: Methods not found in interface
    Evidence: .sisyphus/evidence/task-10-service-interface.txt
  ```

  **Commit**: YES (standalone)
  - Message: `refactor: unify gRPC data path to use service layer (handler → service → store → DB)`
  - Files: `internal/service/`, `cmd/ingest_service.go`, `cmd/query_service.go`

- [x] 11. Implement Input Validation

  **What to do**:
  - Implement `Validate()` methods on all request models in `internal/models/`:
    - `span.go`: Validate required fields (trace_id, span_id, operation, start_time)
    - `trace.go`: Validate trace query parameters (limit bounds, valid cursor tokens)
    - `process.go`: Validate process registration (service_name required)
    - `common.go`: Validate pagination parameters (page_size bounds: 1-100)
  - Add meaningful error messages that indicate which field failed and why
  - Wire validation into HTTP handlers in `internal/handler/` (call `Validate()` before processing)
  - Wire validation into gRPC ingest service (validate spans before processing)
  - Run `go build ./...` after implementation

  **Must NOT do**:
  - Do not over-validate (e.g., don't validate tag format or log structure)
  - Do not add validation for generated ORM models
  - Keep validation practical — required fields and basic bounds checking

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
    - Reason: Multi-file changes across models and handlers
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (with Tasks 10, 12-13)
  - **Parallel Group**: Wave 2
  - **Blocks**: Task 20
  - **Blocked By**: Task 1

  **References**:

  **Pattern References**:
  - `internal/models/common.go` — Base request/response models with no-op Validate()
  - `internal/models/span.go` — Span models with no-op Validate()
  - `internal/models/trace.go` — Trace models with no-op Validate()
  - `internal/models/process.go` — Process models with no-op Validate()
  - `internal/handler/span.go` — HTTP span handlers (wire validation here)
  - `internal/handler/trace.go` — HTTP trace handlers (wire validation here)
  - `internal/handler/process.go` — HTTP process handlers (wire validation here)
  - `pkg/common/errors.go` — Error types (NewBadRequest for validation errors)

  **WHY Each Reference Matters**:
  - `internal/models/*.go`: The no-op Validate() methods that need real implementation
  - `pkg/common/errors.go`: Use `NewBadRequest` for returning validation errors

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: Validation rejects invalid input
    Tool: Bash (curl)
    Preconditions: Server running, validation implemented
    Steps:
      1. Run `curl -s -X GET "http://localhost:8080/api/traces?page_size=-1" | jq '.error_code'`
      2. Assert response contains error (400 or validation error)
      3. Run `curl -s -X GET "http://localhost:8080/api/traces?page_size=9999" | jq '.error_code'`
      4. Assert response contains error
    Expected Result: Invalid page_size rejected with error
    Failure Indicators: 200 OK with invalid parameters accepted
    Evidence: .sisyphus/evidence/task-11-validation-rejects.txt

  Scenario: Validation accepts valid input
    Tool: Bash (curl)
    Preconditions: Server running
    Steps:
      1. Run `curl -s -X GET "http://localhost:8080/api/traces?page_size=10" | jq '.data'`
      2. Assert response is successful (has .data field)
    Expected Result: Valid parameters accepted
    Failure Indicators: Valid input rejected
    Evidence: .sisyphus/evidence/task-11-validation-accepts.txt

  Scenario: No-op Validate() methods removed
    Tool: Bash
    Preconditions: Implementation complete
    Steps:
      1. Run `grep -rn "return nil" internal/models/ | grep -i validate`
      2. Assert no matches (all Validate() methods have real logic)
    Expected Result: No stub Validate() methods remain
    Failure Indicators: "return nil" found in Validate methods
    Evidence: .sisyphus/evidence/task-11-no-stubs.txt
  ```

  **Commit**: YES (standalone)
  - Message: `feat: implement input validation for all request models`
  - Files: `internal/models/`, `internal/handler/`

- [x] 12. Go Package Documentation (doc.go + Package Comments)

  **What to do**:
  - Add `doc.go` files to all packages with package-level documentation:
    - `cmd/doc.go` — Server commands, entry point description
    - `internal/configs/doc.go` — Configuration loading
    - `internal/handler/doc.go` — HTTP handler layer
    - `internal/service/doc.go` — Business logic layer
    - `internal/store/doc.go` — Data access layer
    - `internal/models/doc.go` — HTTP request/response models
    - `pkg/cache/doc.go` — In-memory TTL cache
    - `pkg/middleware/doc.go` — gRPC/HTTP middleware
    - `pkg/common/doc.go` — Common error types
    - `pkg/paging/doc.go` — Page token utilities
    - `pkg/strutil/doc.go` — String utility functions
    - `pkg/convert/doc.go` — Proto/type conversion utilities
    - `client/doc.go` — Client SDK overview and quick start
    - `db_models/doc.go` — Database schema definitions
  - Each doc.go should have a `// Package {name}` comment explaining the package purpose
  - Keep documentation concise and practical (2-5 lines per package)

  **Must NOT do**:
  - Do not add excessive documentation or tutorials in doc.go files
  - Do not document generated code packages (`gen/`, `models/`)
  - Do not add inline comments to every function (only package-level)

  **Recommended Agent Profile**:
  - **Category**: `writing`
    - Reason: Documentation writing task
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (with Tasks 11, 13)
  - **Parallel Group**: Wave 2
  - **Blocks**: Tasks 24, 26
  - **Blocked By**: Task 10

  **References**:

  **Pattern References**:
  - All files in `cmd/`, `internal/`, `pkg/`, `client/`, `db_models/`

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: All packages have doc.go files
    Tool: Bash
    Preconditions: Files created
    Steps:
      1. Run `for dir in cmd internal/configs internal/handler internal/service internal/store internal/models pkg/cache pkg/middleware pkg/common pkg/paging pkg/strutil pkg/convert client db_models; do test -f "$dir/doc.go" && echo "$dir: OK" || echo "$dir: MISSING"; done`
      2. Assert all directories show "OK"
    Expected Result: doc.go in every package
    Failure Indicators: Any "MISSING"
    Evidence: .sisyphus/evidence/task-12-docgo-files.txt

  Scenario: doc.go files contain Package comment
    Tool: Bash
    Preconditions: Files created
    Steps:
      1. Run `for f in cmd/doc.go internal/service/doc.go client/doc.go; do grep -q "// Package" "$f" && echo "$f: OK" || echo "$f: MISSING COMMENT"; done`
      2. Assert all show "OK"
    Expected Result: Package-level godoc comments present
    Failure Indicators: Missing package comments
    Evidence: .sisyphus/evidence/task-12-package-comments.txt
  ```

  **Commit**: YES (standalone)
  - Message: `docs: add Go package documentation (doc.go) for all packages`
  - Files: `**/doc.go`

- [x] 13. Health Check Endpoint

  **What to do**:
  - Add `GET /health` endpoint in `internal/handler/setup_endpoints.go`
  - Handler should check database connectivity (ping) and return:
    - `200 {"status": "ok"}` if database is reachable
    - `503 {"status": "unhealthy", "error": "..."}` if database is unreachable
  - Add gRPC health check using `grpc.health.v1` package if straightforward
  - Register in `cmd/main.go`

  **Must NOT do**:
  - Do not add complex health check logic (liveness vs readiness)
  - Do not add dependencies on external health check libraries

  **Recommended Agent Profile**:
  - **Category**: `quick`
    - Reason: Simple endpoint addition
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (with Tasks 9-12)
  - **Parallel Group**: Wave 2
  - **Blocks**: Task 30
  - **Blocked By**: Task 1

  **References**:

  **Pattern References**:
  - `internal/handler/setup_endpoints.go` — Route registration (add /health here)
  - `internal/handler/trace.go` — Example handler implementation

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: Health endpoint returns OK
    Tool: Bash (curl)
    Preconditions: Server running with database
    Steps:
      1. Run `curl -s http://localhost:8080/health | jq '.'`
      2. Assert response contains `{"status": "ok"}`
    Expected Result: 200 OK with healthy status
    Failure Indicators: Non-200 response or missing status field
    Evidence: .sisyphus/evidence/task-13-health-ok.txt

  Scenario: Health endpoint fails without database
    Tool: Bash (curl)
    Preconditions: Server running without database
    Steps:
      1. Stop postgres: `docker compose stop postgres`
      2. Run `curl -s http://localhost:8080/health | jq '.status'`
      3. Assert response contains "unhealthy"
      4. Restart postgres: `docker compose start postgres`
    Expected Result: 503 with unhealthy status when database is down
    Failure Indicators: Still returns "ok" without database
    Evidence: .sisyphus/evidence/task-13-health-fail.txt
  ```

  **Commit**: YES (standalone)
  - Message: `feat: add /health endpoint with database connectivity check`
  - Files: `internal/handler/setup_endpoints.go`, `cmd/main.go`

- [x] 14. Install + Configure TanStack Query

  **What to do**:
  - Install `@tanstack/react-query` in the web project
  - Create `web/src/providers/QueryProvider.tsx` — wraps the app with `QueryClientProvider`
  - Configure `QueryClient` with sensible defaults:
    - `staleTime: 30_000` (30 seconds — tracing data is semi-real-time)
    - `retry: 2` (retry failed requests twice)
    - `refetchOnWindowFocus: true` (refresh on window focus)
  - Wrap `App.tsx` with `QueryProvider`
  - Remove `AbortController` pattern from Task 6 (TanStack Query handles cancellation)
  - Verify `cd web && npx tsc --noEmit` passes

  **Must NOT do**:
  - Do not migrate existing fetch calls to TanStack Query yet (Task 16)
  - Do not change the API client structure
  - Do not add React Query DevTools in production (only dev dependency)

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
    - Reason: New dependency integration with provider pattern
  - **Skills**: [`/frontend-ui-ux`]
    - `/frontend-ui-ux`: React provider patterns and state management expertise

  **Parallelization**:
  - **Can Run In Parallel**: NO (depends on Task 6 bug fixes)
  - **Parallel Group**: Wave 3 (first task)
  - **Blocks**: Task 15
  - **Blocked By**: Task 6

  **References**:

  **Pattern References**:
  - `web/src/main.tsx` — React entry point (add QueryClientProvider here or in App)
  - `web/src/App.tsx` — Root component (wrap with provider)
  - `web/src/api/client.ts` — API client (will be used by TanStack Query hooks)

  **API/Type References**:
  - `web/package.json` — Current dependencies

  **WHY Each Reference Matters**:
  - `web/src/main.tsx` or `App.tsx`: Where the provider wraps the app
  - `web/src/api/client.ts`: The fetch wrapper that TanStack Query will use via queryFn

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: TanStack Query installed and configured
    Tool: Bash
    Preconditions: Package installed
    Steps:
      1. Run `cd web && grep "@tanstack/react-query" package.json`
      2. Assert match found
      3. Run `grep "QueryClientProvider" web/src/providers/QueryProvider.tsx`
      4. Assert match found
    Expected Result: Package installed and provider created
    Failure Indicators: Missing dependency or provider file
    Evidence: .sisyphus/evidence/task-14-tanstack-installed.txt

  Scenario: Frontend compiles with TanStack Query
    Tool: Bash
    Preconditions: Provider wired up
    Steps:
      1. Run `cd web && npx tsc --noEmit`
      2. Assert exit code 0
    Expected Result: Zero TypeScript errors
    Failure Indicators: Type errors
    Evidence: .sisyphus/evidence/task-14-tsc.txt
  ```

  **Commit**: YES (standalone)
  - Message: `feat: install and configure TanStack Query with QueryProvider`
  - Files: `web/package.json`, `web/src/providers/QueryProvider.tsx`, `web/src/App.tsx`

- [x] 15. Extract Custom Hooks (useTraces, useSpans, useTraceDetail)

  **What to do**:
  - Create `web/src/hooks/useTraces.ts` — TanStack Query hook for fetching traces list
    - Wraps `GET /api/traces` with query key `['traces', filters]`
    - Handles pagination via TanStack Query
  - Create `web/src/hooks/useSpans.ts` — TanStack Query hook for fetching spans list
    - Wraps `GET /api/spans` with query key `['spans', filters]`
  - Create `web/src/hooks/useTraceDetail.ts` — TanStack Query hook for fetching single trace
    - Wraps `GET /api/traces/:id` with query key `['trace', id]`
  - Create `web/src/hooks/useProcesses.ts` — TanStack Query hook for fetching processes
    - Wraps `GET /api/processes` with query key `['processes']`
  - All hooks should use the existing `api/client.ts` request function as queryFn
  - Export types for hook return values

  **Must NOT do**:
  - Do not refactor pages to use hooks yet (Task 16)
  - Do not change API response types
  - Do not add mutations (just queries for now)

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
    - Reason: Creating reusable React hooks with proper TypeScript typing
  - **Skills**: [`/frontend-ui-ux`]
    - `/frontend-ui-ux`: React hook patterns and TypeScript typing

  **Parallelization**:
  - **Can Run In Parallel**: NO (depends on Task 14)
  - **Parallel Group**: Wave 3
  - **Blocks**: Tasks 16, 22
  - **Blocked By**: Task 14

  **References**:

  **Pattern References**:
  - `web/src/api/client.ts` — API client with `request<T>()` function (use as queryFn)
  - `web/src/types/index.ts` — TypeScript types (ApiResponse, Span, Trace, Process)

  **API/Type References**:
  - `web/src/pages/TraceList.tsx` — Current fetch logic (reference for hook parameters)
  - `web/src/pages/SpanList.tsx` — Current fetch logic (reference for hook parameters)
  - `web/src/pages/TraceDetail.tsx` — Current fetch logic (reference for hook parameters)

  **WHY Each Reference Matters**:
  - `web/src/api/client.ts`: The `request<T>` function will be the `queryFn` in TanStack Query
  - `web/src/pages/*.tsx`: Current inline fetch logic defines the exact parameters each hook needs

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: All hooks exist and export correctly
    Tool: Bash
    Preconditions: Hooks created
    Steps:
      1. Run `for hook in useTraces useSpans useTraceDetail useProcesses; do grep -q "export.*${hook}" web/src/hooks/${hook}.ts && echo "$hook: OK" || echo "$hook: MISSING"; done`
      2. Assert all show "OK"
    Expected Result: All 4 hooks exported
    Failure Indicators: Any "MISSING"
    Evidence: .sisyphus/evidence/task-15-hooks-exist.txt

  Scenario: Hooks use TanStack Query
    Tool: Bash
    Preconditions: Hooks implemented
    Steps:
      1. Run `grep -c "useQuery" web/src/hooks/useTraces.ts`
      2. Assert count >= 1
    Expected Result: Hooks use TanStack Query's useQuery
    Failure Indicators: No useQuery usage
    Evidence: .sisyphus/evidence/task-15-usequery.txt

  Scenario: Frontend compiles with hooks
    Tool: Bash
    Preconditions: All hooks created
    Steps:
      1. Run `cd web && npx tsc --noEmit`
      2. Assert exit code 0
    Expected Result: Zero TypeScript errors
    Failure Indicators: Type errors in hooks
    Evidence: .sisyphus/evidence/task-15-tsc.txt
  ```

  **Commit**: YES (standalone)
  - Message: `feat: extract custom React hooks with TanStack Query`
  - Files: `web/src/hooks/useTraces.ts`, `web/src/hooks/useSpans.ts`, `web/src/hooks/useTraceDetail.ts`, `web/src/hooks/useProcesses.ts`

- [x] 16. Refactor Pages to Use Hooks + TanStack Query

  **What to do**:
  - Refactor `web/src/pages/TraceList.tsx`:
    - Replace inline fetch + useEffect with `useTraces()` hook
    - Use TanStack Query's `isLoading`, `error`, `data` states
    - Remove manual loading/error state management
  - Refactor `web/src/pages/SpanList.tsx`:
    - Replace inline fetch + useEffect with `useSpans()` hook
  - Refactor `web/src/pages/TraceDetail.tsx`:
    - Replace inline fetch + useEffect with `useTraceDetail()` hook
    - Keep the complex span visualization logic intact
  - Update `web/src/components/SpanDetail.tsx` if it needs process data → use `useProcesses()`
  - Verify all pages render correctly with loading states, error states, and data display

  **Must NOT do**:
  - Do not change the visual design or layout
  - Do not remove existing functionality (filters, pagination, span detail)
  - Do not add new features

  **Recommended Agent Profile**:
  - **Category**: `visual-engineering`
    - Reason: Frontend refactoring that affects page rendering and UX states
  - **Skills**: [`/frontend-ui-ux`]
    - `/frontend-ui-ux`: React component patterns and state management

  **Parallelization**:
  - **Can Run In Parallel**: NO (depends on Task 15)
  - **Parallel Group**: Wave 3
  - **Blocks**: Tasks 17, 18
  - **Blocked By**: Task 15

  **References**:

  **Pattern References**:
  - `web/src/hooks/useTraces.ts` — New hook to use (created in Task 15)
  - `web/src/hooks/useSpans.ts` — New hook to use
  - `web/src/hooks/useTraceDetail.ts` — New hook to use
  - `web/src/hooks/useProcesses.ts` — New hook to use

  **API/Type References**:
  - `web/src/pages/TraceList.tsx` — Current page to refactor
  - `web/src/pages/SpanList.tsx` — Current page to refactor
  - `web/src/pages/TraceDetail.tsx` — Current page to refactor
  - `web/src/components/SpanDetail.tsx` — May need process data hook

  **WHY Each Reference Matters**:
  - These are the exact files to refactor. The agent must understand their current structure to replace inline fetch with hooks.

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: Pages use custom hooks instead of raw fetch
    Tool: Bash
    Preconditions: Pages refactored
    Steps:
      1. Run `grep -c "useTraces\|useSpans\|useTraceDetail" web/src/pages/TraceList.tsx web/src/pages/SpanList.tsx web/src/pages/TraceDetail.tsx`
      2. Assert count >= 3 (at least one hook per page)
      3. Run `grep -c "fetch(\|useEffect.*fetch\|loadTraces\|loadSpans\|loadTrace" web/src/pages/TraceList.tsx web/src/pages/SpanList.tsx web/src/pages/TraceDetail.tsx`
      4. Assert count is 0 (no raw fetch calls)
    Expected Result: All pages use hooks, no raw fetch
    Failure Indicators: Raw fetch calls still present
    Evidence: .sisyphus/evidence/task-16-hooks-usage.txt

  Scenario: Frontend builds successfully
    Tool: Bash
    Preconditions: Refactoring complete
    Steps:
      1. Run `cd web && npm run build`
      2. Assert exit code 0
    Expected Result: Production build succeeds
    Failure Indicators: Build failure
    Evidence: .sisyphus/evidence/task-16-build.txt

  Scenario: Pages render with loading/error states
    Tool: Playwright
    Preconditions: App running
    Steps:
      1. Navigate to `http://localhost:5173/`
      2. Wait for page to load (timeout: 10s)
      3. Assert either trace data or error message is visible
      4. Navigate to `http://localhost:5173/spans`
      5. Wait for page to load (timeout: 10s)
      6. Assert span data or error message visible
    Expected Result: Pages render without crashes
    Failure Indicators: Blank page or console errors
    Evidence: .sisyphus/evidence/task-16-page-render.png
  ```

  **Commit**: YES (standalone)
  - Message: `refactor: migrate pages to TanStack Query custom hooks`
  - Files: `web/src/pages/TraceList.tsx`, `web/src/pages/SpanList.tsx`, `web/src/pages/TraceDetail.tsx`, `web/src/components/SpanDetail.tsx`

- [x] 17. Error Boundary + Loading States

  **What to do**:
  - Create `web/src/components/ErrorBoundary.tsx` — React error boundary component
    - Catches rendering errors in page components
    - Displays a user-friendly error message with retry button
  - Add proper loading states to all pages using TanStack Query's `isPending`/`isLoading`:
    - `TraceList.tsx` — Skeleton/table loading state
    - `SpanList.tsx` — Skeleton/table loading state
    - `TraceDetail.tsx` — Trace timeline skeleton
  - Add proper error states using TanStack Query's `error`:
    - Display error message with retry button
    - Handle 404 (not found), 500 (server error), network errors differently
  - Wrap route components in `ErrorBoundary` in `App.tsx`

  **Must NOT do**:
  - Do not add complex loading animations (simple skeletons are fine)
  - Do not change the design system colors or typography

  **Recommended Agent Profile**:
  - **Category**: `visual-engineering`
    - Reason: UI component creation with UX patterns
  - **Skills**: [`/frontend-ui-ux`]
    - `/frontend-ui-ux`: Error boundary and loading state UX patterns

  **Parallelization**:
  - **Can Run In Parallel**: NO (depends on Task 16)
  - **Parallel Group**: Wave 3
  - **Blocks**: Task 22
  - **Blocked By**: Task 16

  **References**:

  **Pattern References**:
  - `web/src/pages/TraceList.tsx` — Add loading/error states here
  - `web/src/pages/SpanList.tsx` — Add loading/error states here
  - `web/src/pages/TraceDetail.tsx` — Add loading/error states here
  - `web/src/App.tsx` — Wrap routes with ErrorBoundary
  - `web/src/index.css` — Design system tokens for styling

  **WHY Each Reference Matters**:
  - The pages need loading/error states, and App.tsx needs the ErrorBoundary wrapper
  - `index.css` has the design tokens for consistent styling

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: ErrorBoundary component exists and wraps routes
    Tool: Bash
    Preconditions: Component created
    Steps:
      1. Run `test -f web/src/components/ErrorBoundary.tsx && echo "exists"`
      2. Assert "exists"
      3. Run `grep -c "ErrorBoundary" web/src/App.tsx`
      4. Assert count >= 1
    Expected Result: ErrorBoundary created and wired in App
    Failure Indicators: Missing component or not wired
    Evidence: .sisyphus/evidence/task-17-error-boundary.txt

  Scenario: Loading states shown during data fetch
    Tool: Playwright
    Preconditions: App running, slow network simulated
    Steps:
      1. Navigate to `http://localhost:5173/`
      2. Assert loading indicator is visible within 500ms
      3. Wait for data to load (timeout: 10s)
    Expected Result: Loading state visible before data arrives
    Failure Indicators: No loading state shown
    Evidence: .sisyphus/evidence/task-17-loading-states.png
  ```

  **Commit**: YES (groups with Task 16)
  - Message: `feat: add ErrorBoundary and loading/error states to all pages`
  - Files: `web/src/components/ErrorBoundary.tsx`, `web/src/pages/`, `web/src/App.tsx`

- [x] 18. Frontend Type Safety Improvements

  **What to do**:
  - Review `web/src/types/index.ts` and ensure all API response types match actual backend responses
  - Add discriminated union types for API responses (success vs error)
  - Add proper typing for pagination state and filter parameters
  - Ensure all component props are properly typed (no implicit `any`)
  - Run `cd web && npx tsc --noEmit` with strict mode to find any remaining type issues

  **Must NOT do**:
  - Do not add runtime validation (zod, yup) — that's a separate concern
  - Do not change existing type names or structure (keep backward compatible)

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
    - Reason: TypeScript type system improvements across multiple files
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: NO (depends on Task 16)
  - **Parallel Group**: Wave 3
  - **Blocks**: Task 22
  - **Blocked By**: Task 16

  **References**:

  **Pattern References**:
  - `web/src/types/index.ts` — Current type definitions (improve these)
  - `web/src/api/client.ts` — API client generic types (ApiResponse<T>)
  - `web/src/hooks/*.ts` — Hooks that use the types (created in Task 15)

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: Strict TypeScript passes
    Tool: Bash
    Preconditions: Type improvements done
    Steps:
      1. Run `cd web && npx tsc --noEmit`
      2. Assert exit code 0
    Expected Result: Zero type errors with strict mode
    Failure Indicators: Any type errors
    Evidence: .sisyphus/evidence/task-18-tsc-strict.txt

  Scenario: No implicit any in source files
    Tool: Bash
    Preconditions: Types improved
    Steps:
      1. Run `cd web && grep -rn ": any" src/ --include="*.ts" --include="*.tsx" | grep -v node_modules`
      2. Assert count is 0
    Expected Result: No explicit `any` types
    Failure Indicators: Any `: any` found
    Evidence: .sisyphus/evidence/task-18-no-any.txt
  ```

  **Commit**: YES (groups with Task 16)
  - Message: `refactor: improve frontend type safety across all components`
  - Files: `web/src/types/index.ts`, `web/src/api/client.ts`, `web/src/hooks/`, `web/src/pages/`

- [x] 19. Go Test Infrastructure Setup

  **What to do**:
  - Install `testify` (assertions + mock + suite): `go get github.com/stretchr/testify`
  - Create `internal/testutil/testutil.go` with test helpers:
    - `NewTestDB(t *testing.T) models.IDatabase` — connects to test PostgreSQL
    - `NewTestStore(t *testing.T) store.Store` — creates store with test DB
    - `NewTestService(t *testing.T) service.Service` — creates service with test store
    - `TruncateTables(t *testing.T, db models.IDatabase)` — clean test data between tests
  - Create `internal/testutil/http.go` with HTTP test helpers:
    - `NewTestServer(t *testing.T, svc service.Service) *httptest.Server` — creates test HTTP server
  - Create `internal/testutil/grpc.go` with gRPC test helpers:
    - `NewTestGRPCServer(t *testing.T, svc service.Service) (*grpc.Server, string)` — creates test gRPC server
  - Add test environment variables to `.env.test` (test database config)
  - Add `test` target to `Makefile`: `go test ./... -v -race -coverprofile=coverage.out`
  - Add `.env.test` to `.gitignore`

  **Must NOT do**:
  - Do not create actual test files yet (Task 20)
  - Do not set up mocking frameworks — use real PostgreSQL in Docker for integration tests
  - Do not add coverage gates yet (just generate coverage report)

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
    - Reason: Test infrastructure setup with multiple utility files
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (with Tasks 20-23, partially)
  - **Parallel Group**: Wave 4
  - **Blocks**: Task 20
  - **Blocked By**: Tasks 2, 11

  **References**:

  **Pattern References**:
  - `internal/store/postgres/store/store.go` — Store interface (test helpers must create this)
  - `internal/service/service.go` — Service interface (test helpers must create this)
  - `internal/handler/setup_endpoints.go` — HTTP handler setup (used by httptest server)
  - `cmd/main.go` — gRPC server setup (used by gRPC test server)

  **API/Type References**:
  - `models/client.go` — IDatabase interface (test DB helper)
  - `docker-compose.yml` — PostgreSQL configuration for test database

  **WHY Each Reference Matters**:
  - These files define the interfaces that test helpers must instantiate
  - `docker-compose.yml`: Test database runs on same PostgreSQL instance with different DB name

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: Test utilities compile
    Tool: Bash
    Preconditions: Files created
    Steps:
      1. Run `go build ./internal/testutil/...`
      2. Assert exit code 0
    Expected Result: Test utility package compiles
    Failure Indicators: Compilation errors
    Evidence: .sisyphus/evidence/task-19-testutil-build.txt

  Scenario: Makefile test target works
    Tool: Bash
    Preconditions: Target added
    Steps:
      1. Run `grep "test:" Makefile`
      2. Assert match found containing "go test"
    Expected Result: Test target exists with go test command
    Failure Indicators: No test target
    Evidence: .sisyphus/evidence/task-19-makefile-test.txt

  Scenario: testify installed
    Tool: Bash
    Preconditions: Dependency added
    Steps:
      1. Run `grep "stretchr/testify" go.mod`
      2. Assert match found
    Expected Result: testify in go.mod
    Failure Indicators: Missing dependency
    Evidence: .sisyphus/evidence/task-19-testify.txt
  ```

  **Commit**: YES (standalone)
  - Message: `test: add Go test infrastructure (testify, testutil, Makefile target)`
  - Files: `go.mod`, `internal/testutil/`, `Makefile`

- [x] 20. Backend Example Tests (Store, Service, Handler, gRPC)

  **What to do**:
  - Create `internal/store/postgres/store/store_test.go`:
    - Test `CreateSpan` + `GetSpanByID` round-trip
    - Test `ListSpans` with filters and pagination
    - Test `GetProcessByServiceName` (found and not-found cases)
  - Create `internal/service/trace_test.go`:
    - Test `ListTraces` returns paginated results
    - Test `GetTrace` returns trace with spans
  - Create `internal/service/span_test.go`:
    - Test `ListSpans` with filters
    - Test `GetSpan` returns span with process info
  - Create `internal/handler/trace_test.go`:
    - Test `GET /api/traces` returns 200 with valid response
    - Test `GET /api/traces?page_size=-1` returns 400 (validation)
    - Test `GET /api/traces/{id}` returns 404 for unknown trace
  - Create `internal/handler/health_test.go`:
    - Test `GET /health` returns 200 when database is up
  - Each test should use `internal/testutil/` helpers
  - Tests require running PostgreSQL (docker compose up postgres)

  **Must NOT do**:
  - Do not write tests for generated code (`models/`, `gen/`)
  - Do not add test cases for edge cases that don't exist in production
  - Focus on happy path + basic error cases

  **Recommended Agent Profile**:
  - **Category**: `deep`
    - Reason: Writing meaningful tests across multiple layers requires understanding of the full stack
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (with Tasks 21-23)
  - **Parallel Group**: Wave 4
  - **Blocks**: Task 30
  - **Blocked By**: Tasks 10, 11, 19

  **References**:

  **Pattern References**:
  - `internal/store/postgres/store/store.go` — Store implementation (test these methods)
  - `internal/service/trace.go` — Service implementation (test these methods)
  - `internal/service/span.go` — Service implementation (test these methods)
  - `internal/handler/trace.go` — HTTP handlers (test these endpoints)
  - `internal/testutil/testutil.go` — Test helpers (created in Task 19, use these)

  **API/Type References**:
  - `internal/service/service.go` — Service interface (method signatures for test assertions)
  - `internal/store/postgres/store/store.go` — Store interface (method signatures)
  - `internal/models/common.go` — Request/response models

  **WHY Each Reference Matters**:
  - Store/Service/Handler files contain the actual methods to test
  - `internal/testutil/`: Must use these helpers for creating test instances

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: All backend tests pass
    Tool: Bash
    Preconditions: Tests written, PostgreSQL running
    Steps:
      1. Run `go test ./internal/... -v -count=1`
      2. Assert exit code 0
      3. Assert output contains "PASS" for all test files
    Expected Result: All tests pass
    Failure Indicators: Any test failures or panics
    Evidence: .sisyphus/evidence/task-20-backend-tests.txt

  Scenario: Test coverage generated
    Tool: Bash
    Preconditions: Tests written
    Steps:
      1. Run `go test ./internal/... -coverprofile=coverage.out`
      2. Assert exit code 0
      3. Assert `coverage.out` file exists
    Expected Result: Coverage report generated
    Failure Indicators: Missing coverage file
    Evidence: .sisyphus/evidence/task-20-coverage.txt
  ```

  **Commit**: YES (standalone)
  - Message: `test: add backend example tests (store, service, handler layers)`
  - Files: `internal/store/postgres/store/store_test.go`, `internal/service/trace_test.go`, `internal/service/span_test.go`, `internal/handler/trace_test.go`, `internal/handler/health_test.go`

- [x] 21. Vitest + React Testing Library Setup

  **What to do**:
  - Install in web project: `vitest`, `@testing-library/react`, `@testing-library/jest-dom`, `@testing-library/user-event`, `jsdom`
  - Configure Vitest in `web/vitest.config.ts`:
    - Environment: `jsdom`
    - Setup file: `web/src/test/setup.ts` (import `@testing-library/jest-dom`)
    - Coverage: `istanbul` provider, include `src/**/*.{ts,tsx}`
  - Add scripts to `web/package.json`:
    - `"test": "vitest run"`
    - `"test:watch": "vitest"`
    - `"test:coverage": "vitest run --coverage"`
  - Create `web/src/test/setup.ts` — test setup (jest-dom matchers)
  - Create `web/src/test/mock-server.ts` — MSW (Mock Service Worker) setup for API mocking
    - Install `msw` for API mocking in tests
    - Define handlers for `/api/traces`, `/api/spans`, `/api/processes`

  **Must NOT do**:
  - Do not create actual test files yet (Task 22)
  - Do not configure coverage thresholds yet (just generate reports)
  - Do not add Cypress or Playwright for unit tests (Vitest is sufficient)

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
    - Reason: Test infrastructure setup with mocking configuration
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (with Tasks 19-20, 22-23)
  - **Parallel Group**: Wave 4
  - **Blocks**: Task 22
  - **Blocked By**: Task 14

  **References**:

  **Pattern References**:
  - `web/vite.config.ts` — Vite configuration (add vitest config alongside)
  - `web/src/api/client.ts` — API client (MSW will intercept these fetches)
  - `web/src/types/index.ts` — Types for mock data

  **WHY Each Reference Matters**:
  - `web/vite.config.ts`: Vitest config must be compatible with existing Vite config
  - `web/src/api/client.ts`: MSW must intercept the same endpoints the client calls

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: Vitest runs successfully (even with no tests)
    Tool: Bash
    Preconditions: Vitest configured
    Steps:
      1. Run `cd web && npx vitest run`
      2. Assert exit code 0 (or no failures)
    Expected Result: Vitest runs without configuration errors
    Failure Indicators: Config errors or missing dependencies
    Evidence: .sisyphus/evidence/task-21-vitest-runs.txt

  Scenario: Test scripts in package.json
    Tool: Bash
    Preconditions: Scripts added
    Steps:
      1. Run `cd web && jq '.scripts.test' package.json`
      2. Assert output contains "vitest"
    Expected Result: Test script configured
    Failure Indicators: Missing test script
    Evidence: .sisyphus/evidence/task-21-test-scripts.txt
  ```

  **Commit**: YES (standalone)
  - Message: `test: add Vitest + React Testing Library setup for frontend`
  - Files: `web/package.json`, `web/vitest.config.ts`, `web/src/test/setup.ts`, `web/src/test/mock-server.ts`

- [x] 22. Frontend Example Tests (Hooks, Components, Pages)

  **What to do**:
  - Create `web/src/hooks/useTraces.test.ts`:
    - Test successful traces fetch
    - Test error handling
    - Test filter parameters
  - Create `web/src/hooks/useSpans.test.ts`:
    - Test successful spans fetch
    - Test pagination
  - Create `web/src/components/TypeBadge.test.tsx`:
    - Test renders correct span type badge
    - Test different span types
  - Create `web/src/components/SpanDetail.test.tsx`:
    - Test renders span detail with tabs
    - Test tab switching (tags, logs, extra)
  - Create `web/src/pages/TraceList.test.tsx`:
    - Test renders trace list with data
    - Test empty state
    - Test error state
  - All tests use MSW mock server from Task 21
  - Run `cd web && npx vitest run` to verify all pass

  **Must NOT do**:
  - Do not test implementation details (internal state, DOM structure)
  - Focus on user-visible behavior
  - Do not add snapshot tests

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
    - Reason: Writing React component and hook tests with proper mocking
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (with Tasks 19-20, 23)
  - **Parallel Group**: Wave 4
  - **Blocks**: Task 30
  - **Blocked By**: Tasks 15, 16, 18, 21

  **References**:

  **Pattern References**:
  - `web/src/hooks/useTraces.ts` — Hook to test (query parameters, return type)
  - `web/src/hooks/useSpans.ts` — Hook to test
  - `web/src/components/TypeBadge.tsx` — Component to test
  - `web/src/components/SpanDetail.tsx` — Component to test
  - `web/src/pages/TraceList.tsx` — Page to test
  - `web/src/test/mock-server.ts` — MSW setup (use this for mocking)

  **API/Type References**:
  - `web/src/types/index.ts` — Types for mock data creation

  **WHY Each Reference Matters**:
  - These are the exact files to write tests for
  - `mock-server.ts`: Must use this for consistent API mocking

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: All frontend tests pass
    Tool: Bash
    Preconditions: Tests written
    Steps:
      1. Run `cd web && npx vitest run`
      2. Assert exit code 0
      3. Assert output shows all test files passing
    Expected Result: All tests pass
    Failure Indicators: Any test failures
    Evidence: .sisyphus/evidence/task-22-frontend-tests.txt

  Scenario: Test coverage generated
    Tool: Bash
    Preconditions: Tests written
    Steps:
      1. Run `cd web && npx vitest run --coverage`
      2. Assert coverage directory created
    Expected Result: Coverage report generated
    Failure Indicators: Missing coverage output
    Evidence: .sisyphus/evidence/task-22-coverage.txt
  ```

  **Commit**: YES (standalone)
  - Message: `test: add frontend example tests (hooks, components, pages)`
  - Files: `web/src/hooks/*.test.ts`, `web/src/components/*.test.tsx`, `web/src/pages/*.test.tsx`

- [x] 23. Client SDK Tests

  **What to do**:
  - Create `client/tracer_test.go`:
    - Test `NewTracer()` configuration options
    - Test span creation with typed constructors
  - Create `client/span_test.go`:
    - Test span builder methods (`WithTag`, `WithLog`, `WithDuration`)
    - Test span lifecycle (start → end → report)
  - Create `client/reporter_test.go`:
    - Test batched reporter buffering behavior
    - Test retry logic on failure
    - Test reporter shutdown flushes pending spans
  - Create `client/config_test.go`:
    - Test default configuration values
    - Test custom configuration options
  - Tests should use a mock gRPC server for reporter tests

  **Must NOT do**:
  - Do not test with real gRPC server (use mocks)
  - Do not test generated protobuf code

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
    - Reason: SDK tests require mocking gRPC connections
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (with Tasks 19-22)
  - **Parallel Group**: Wave 4
  - **Blocks**: Task 30
  - **Blocked By**: Task 1

  **References**:

  **Pattern References**:
  - `client/tracer.go` — Tracer entry point (test initialization)
  - `client/span.go` — Span builder methods (test these)
  - `client/reporter.go` — Batched reporter (test batching + retry)
  - `client/config.go` — Configuration (test defaults)

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: Client SDK tests pass
    Tool: Bash
    Preconditions: Tests written
    Steps:
      1. Run `go test ./client/... -v -count=1`
      2. Assert exit code 0
    Expected Result: All client tests pass
    Failure Indicators: Any test failures
    Evidence: .sisyphus/evidence/task-23-client-tests.txt
  ```

  **Commit**: YES (standalone)
  - Message: `test: add client SDK tests (tracer, span, reporter, config)`
  - Files: `client/tracer_test.go`, `client/span_test.go`, `client/reporter_test.go`, `client/config_test.go`

- [x] 24. Sphinx Project Setup + Configuration

  **What to do**:
  - Create `docs/` directory with Sphinx project:
    - `docs/conf.py` — Sphinx configuration:
      - Project: tracer, author, Apache 2.0 license
      - Extensions: `myst_parser` (Markdown support), `sphinx_rtd_theme`, `sphinxcontrib mermaid` (diagrams), `sphinx.ext.autodoc` (Go docs bridge)
      - Theme: `sphinx_rtd_theme` (Read the Docs theme)
    - `docs/index.md` — Documentation landing page with toctree
    - `docs/requirements.txt` — Python dependencies for Sphinx build
  - Create `docs/Makefile` — Sphinx build targets (html, clean, livehtml)
  - Add `docs` target to root `Makefile`: `cd docs && make html`
  - Create documentation directory structure:
    ```
    docs/
      conf.py
      index.md
      Makefile
      requirements.txt
      getting-started/
        installation.md
        quick-start.md
        configuration.md
      architecture/
        overview.md
        data-flow.md
        storage.md
      api/
        grpc.md
        http.md
      client-sdk/
        getting-started.md
        spans.md
        configuration.md
      deployment/
        docker.md
        production.md
      contributing/
        development.md
        testing.md
    ```
  - Verify `cd docs && make html` builds successfully

  **Must NOT do**:
  - Do not write documentation content yet (Tasks 25-29)
  - Do not add custom Sphinx extensions or complex build pipelines

  **Recommended Agent Profile**:
  - **Category**: `quick`
    - Reason: Standard Sphinx project scaffolding
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: NO (depends on Task 3 for project info)
  - **Parallel Group**: Wave 5 (first task)
  - **Blocks**: Tasks 25-29, 33
  - **Blocked By**: Task 3

  **References**:

  **Pattern References**:
  - `README.md` — Project info for Sphinx config (created in Task 3)

  **WHY Each Reference Matters**:
  - `README.md`: Project description, author info for conf.py metadata

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: Sphinx builds without errors
    Tool: Bash
    Preconditions: Sphinx project created
    Steps:
      1. Run `pip install -r docs/requirements.txt`
      2. Run `cd docs && make html`
      3. Assert exit code 0
      4. Assert `docs/_build/html/index.html` exists
    Expected Result: Sphinx builds HTML output
    Failure Indicators: Build errors or missing output
    Evidence: .sisyphus/evidence/task-24-sphinx-build.txt

  Scenario: Documentation structure is complete
    Tool: Bash
    Preconditions: Directories created
    Steps:
      1. Run `test -d docs/getting-started && test -d docs/architecture && test -d docs/api && test -d docs/client-sdk && test -d docs/deployment && test -d docs/contributing`
      2. Assert exit code 0
    Expected Result: All documentation directories exist
    Failure Indicators: Missing directories
    Evidence: .sisyphus/evidence/task-24-docs-structure.txt
  ```

  **Commit**: YES (standalone)
  - Message: `docs: initialize Sphinx documentation project`
  - Files: `docs/`, `Makefile`

- [x] 25. Architecture Documentation

  **What to do**:
  - Write `docs/architecture/overview.md`:
    - System overview (distributed tracing platform)
    - Component diagram (backend, frontend, database, client SDK)
    - Technology stack and rationale
    - High-level data flow (instrumented app → gRPC → backend → PostgreSQL → HTTP → frontend)
  - Write `docs/architecture/data-flow.md`:
    - Span ingestion flow (client SDK → gRPC IngestService → cache + database)
    - Query flow (frontend → HTTP API → service → store → database)
    - Cache strategy (write-through, TTL, background cleanup)
    - Unified data path explanation (handler → service → store → DB)
  - Write `docs/architecture/storage.md`:
    - PostgreSQL schema (span, process tables)
    - Enterprise ORM code generation workflow
    - Database migrations (auto-migration on startup)
    - Indexes and query performance considerations
  - Include Mermaid diagrams where appropriate (use ```mermaid blocks)

  **Must NOT do**:
  - Do not document internal implementation details that may change
  - Focus on architecture decisions and data flow

  **Recommended Agent Profile**:
  - **Category**: `writing`
    - Reason: Technical documentation with diagrams
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (with Tasks 26-29)
  - **Parallel Group**: Wave 5
  - **Blocks**: Task 30
  - **Blocked By**: Tasks 12, 24

  **References**:

  **Pattern References**:
  - `cmd/main.go` — Application startup and wiring
  - `cmd/ingest_service.go` — gRPC ingest service implementation
  - `cmd/query_service.go` — gRPC query service implementation
  - `internal/handler/setup_endpoints.go` — HTTP route definitions
  - `internal/service/service.go` — Service interface and architecture
  - `internal/store/postgres/store/store.go` — Store/data layer
  - `pkg/cache/cache.go` — Cache implementation
  - `proto/common.proto` — Data model definitions
  - `db_models/span.go` + `db_models/process.go` — Database schema

  **WHY Each Reference Matters**:
  - These files contain the actual architecture to document — the writer must read them to produce accurate docs

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: Architecture docs build in Sphinx
    Tool: Bash
    Preconditions: Content written
    Steps:
      1. Run `cd docs && make html`
      2. Assert exit code 0
      3. Run `test -f docs/_build/html/architecture/overview.html`
      4. Assert file exists
    Expected Result: Architecture pages render in HTML
    Failure Indicators: Build errors or missing pages
    Evidence: .sisyphus/evidence/task-25-arch-docs.txt

  Scenario: Architecture docs contain Mermaid diagrams
    Tool: Bash
    Preconditions: Content written
    Steps:
      1. Run `grep -c "mermaid" docs/architecture/overview.md docs/architecture/data-flow.md`
      2. Assert count >= 2 (at least one diagram per file)
    Expected Result: Mermaid diagrams present
    Failure Indicators: No mermaid blocks
    Evidence: .sisyphus/evidence/task-25-mermaid.txt
  ```

  **Commit**: YES (standalone)
  - Message: `docs: add architecture documentation with diagrams`
  - Files: `docs/architecture/overview.md`, `docs/architecture/data-flow.md`, `docs/architecture/storage.md`

- [x] 26. API Reference Documentation (gRPC + HTTP)

  **What to do**:
  - Write `docs/api/grpc.md`:
    - IngestService reference (ReportSpans, RegisterProcess)
    - QueryService reference (GetTrace, ListTraces, GetSpan, ListProcesses, GetProcess)
    - Message types (Span, Process, LogEntry, enums)
    - Authentication (API key via metadata)
    - Code examples for each RPC (Go client)
    - Error codes and handling
  - Write `docs/api/http.md`:
    - REST endpoint reference table (method, path, description)
    - `GET /api/traces` — parameters, response format, pagination
    - `GET /api/traces/{traceId}` — response format
    - `GET /api/spans` — parameters, response format, pagination
    - `GET /api/spans/{spanId}` — response format
    - `GET /api/processes` — parameters, response format
    - `GET /api/processes/{processId}` — response format
    - `GET /health` — health check
    - Error response format
    - CORS configuration
  - Include request/response JSON examples

  **Must NOT do**:
  - Do not auto-generate from proto files (manual documentation is clearer for users)
  - Do not document internal endpoints or debug routes

  **Recommended Agent Profile**:
  - **Category**: `writing`
    - Reason: API reference documentation
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (with Tasks 25, 27-29)
  - **Parallel Group**: Wave 5
  - **Blocks**: Task 30
  - **Blocked By**: Tasks 12, 24

  **References**:

  **Pattern References**:
  - `proto/ingest.proto` — gRPC IngestService definition (RPC signatures)
  - `proto/query.proto` — gRPC QueryService definition
  - `proto/common.proto` — Shared message types (Span, Process, enums)
  - `internal/handler/setup_endpoints.go` — HTTP route definitions
  - `internal/handler/trace.go` — HTTP trace handler implementations
  - `internal/handler/span.go` — HTTP span handler implementations
  - `internal/handler/process.go` — HTTP process handler implementations
  - `internal/models/` — Request/response DTOs

  **WHY Each Reference Matters**:
  - Proto files define the gRPC API contract — must be documented accurately
  - Handler files show the HTTP API contract — must match documentation

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: API docs build in Sphinx
    Tool: Bash
    Preconditions: Content written
    Steps:
      1. Run `cd docs && make html`
      2. Assert exit code 0
      3. Run `test -f docs/_build/html/api/grpc.html && test -f docs/_build/html/api/http.html`
      4. Assert both files exist
    Expected Result: API reference pages render
    Failure Indicators: Build errors or missing pages
    Evidence: .sisyphus/evidence/task-26-api-docs.txt

  Scenario: All endpoints documented
    Tool: Bash
    Preconditions: Content written
    Steps:
      1. Run `grep -c "/api/traces\|/api/spans\|/api/processes\|/health" docs/api/http.md`
      2. Assert count >= 7 (all endpoints)
    Expected Result: All API endpoints documented
    Failure Indicators: Missing endpoints
    Evidence: .sisyphus/evidence/task-26-endpoints.txt
  ```

  **Commit**: YES (standalone)
  - Message: `docs: add API reference documentation (gRPC + HTTP)`
  - Files: `docs/api/grpc.md`, `docs/api/http.md`

- [x] 27. Client SDK Documentation

  **What to do**:
  - Write `docs/client-sdk/getting-started.md`:
    - Installation (`go get github.com/MrSametBurgazoglu/tracer/client`)
    - Quick start (initialize tracer, create span, report)
    - Minimal working example
  - Write `docs/client-sdk/spans.md`:
    - Creating spans (typed constructors: HTTP, Database, Cache, Custom)
    - Span lifecycle (start, end, report)
    - Builder methods (WithTag, WithLog, WithDuration, WithParent)
    - Span types and when to use each
    - Batched reporting behavior
  - Write `docs/client-sdk/configuration.md`:
    - Configuration options (endpoint, API key, batch size, flush interval)
    - Environment variables
    - Error handling and retry behavior
    - Graceful shutdown (Flush on exit)

  **Must NOT do**:
  - Do not document internal client implementation details
  - Focus on user-facing API only

  **Recommended Agent Profile**:
  - **Category**: `writing`
    - Reason: SDK user documentation
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (with Tasks 25-26, 28-29)
  - **Parallel Group**: Wave 5
  - **Blocks**: Task 30
  - **Blocked By**: Task 24

  **References**:

  **Pattern References**:
  - `client/tracer.go` — Tracer entry point (API to document)
  - `client/span.go` — Span builder methods (API to document)
  - `client/reporter.go` — Reporter behavior (batching, retry)
  - `client/config.go` — Configuration options (document all fields)
  - `examples/basic/main.go` — Existing example (reference for docs)

  **WHY Each Reference Matters**:
  - These files define the public SDK API that documentation must cover
  - `examples/basic/main.go`: Existing working example to base documentation examples on

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: Client SDK docs build in Sphinx
    Tool: Bash
    Preconditions: Content written
    Steps:
      1. Run `cd docs && make html`
      2. Assert exit code 0
      3. Run `test -f docs/_build/html/client-sdk/getting-started.html`
      4. Assert file exists
    Expected Result: Client SDK docs render
    Failure Indicators: Build errors
    Evidence: .sisyphus/evidence/task-27-sdk-docs.txt

  Scenario: SDK docs contain code examples
    Tool: Bash
    Preconditions: Content written
    Steps:
      1. Run `grep -c "tracer.New\|NewHTTPSpan\|WithTag" docs/client-sdk/getting-started.md docs/client-sdk/spans.md`
      2. Assert count >= 3
    Expected Result: Code examples present
    Failure Indicators: No code examples
    Evidence: .sisyphus/evidence/task-27-code-examples.txt
  ```

  **Commit**: YES (standalone)
  - Message: `docs: add client SDK documentation`
  - Files: `docs/client-sdk/getting-started.md`, `docs/client-sdk/spans.md`, `docs/client-sdk/configuration.md`

- [x] 28. Deployment + Configuration Guide

  **What to do**:
  - Write `docs/deployment/docker.md`:
    - Docker Compose quick start (all-in-one)
    - Individual container deployment (server, web, postgres)
    - Environment variables reference table (all config options)
    - Port configuration (gRPC 4317, HTTP 8080, Web 5173)
    - Volume mounts for persistence
    - Network configuration
  - Write `docs/deployment/production.md`:
    - Production deployment considerations
    - PostgreSQL setup (external managed database)
    - TLS/SSL configuration (reverse proxy: nginx/caddy)
    - Scaling considerations (multiple server instances)
    - Monitoring and health checks
    - Resource requirements (CPU, memory, storage)
  - Write `docs/getting-started/installation.md`:
    - Prerequisites (Go, Node.js, Docker, protoc)
    - Building from source
    - Running tests
  - Write `docs/getting-started/quick-start.md`:
    - One-command start (`docker compose up`)
    - Send first trace (using client SDK example)
    - View trace in web UI
  - Write `docs/getting-started/configuration.md`:
    - All environment variables with defaults and descriptions
    - `.env` file setup
    - API key configuration

  **Must NOT do**:
  - Do not recommend specific cloud providers
  - Do not document Kubernetes manifests (keep it simple)

  **Recommended Agent Profile**:
  - **Category**: `writing`
    - Reason: Deployment and configuration documentation
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (with Tasks 25-27, 29)
  - **Parallel Group**: Wave 5
  - **Blocks**: Task 30
  - **Blocked By**: Tasks 7, 24

  **References**:

  **Pattern References**:
  - `docker-compose.yml` — Service definitions and configuration
  - `Dockerfile` — Backend container build
  - `web/Dockerfile` — Frontend container build (updated in Task 7)
  - `.env.example` — Configuration variables
  - `internal/configs/models.go` — Config struct definitions (all env vars)

  **WHY Each Reference Matters**:
  - These files define the deployment configuration to document
  - `internal/configs/models.go`: Lists all environment variables with their types

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: Deployment docs build in Sphinx
    Tool: Bash
    Preconditions: Content written
    Steps:
      1. Run `cd docs && make html`
      2. Assert exit code 0
      3. Run `for f in docker production; do test -f docs/_build/html/deployment/${f}.html && echo "$f: OK" || echo "$f: MISSING"; done`
      4. Assert all "OK"
    Expected Result: All deployment pages render
    Failure Indicators: Build errors or missing pages
    Evidence: .sisyphus/evidence/task-28-deploy-docs.txt

  Scenario: Environment variables are documented
    Tool: Bash
    Preconditions: Content written
    Steps:
      1. Run `grep -c "POSTGRES_\|GRPC_\|HTTP_\|SERVICE_\|TRACER_" docs/getting-started/configuration.md`
      2. Assert count >= 8 (all env var groups)
    Expected Result: All environment variables documented
    Failure Indicators: Missing env vars
    Evidence: .sisyphus/evidence/task-28-envvars.txt
  ```

  **Commit**: YES (standalone)
  - Message: `docs: add deployment, configuration, and getting-started guides`
  - Files: `docs/deployment/`, `docs/getting-started/`

- [x] 29. Contributing + Development Guide

  **What to do**:
  - Write `docs/contributing/development.md`:
    - Development environment setup (Go, Node.js, Docker, protoc, enterprise CLI)
    - Building the project (`make build`, `make proto`, `make orm`)
    - Running locally (`docker compose up`, `make run-server`)
    - Code organization (package layout, generated code strategy)
    - Code style (Go: gofmt, go vet; Frontend: eslint, prettier)
    - PR workflow (fork, branch, commit conventions)
    - How to regenerate code when proto/ORM changes
  - Write `docs/contributing/testing.md`:
    - Running tests (`go test ./...`, `cd web && npx vitest run`)
    - Writing backend tests (testutil helpers, integration test pattern)
    - Writing frontend tests (Vitest, React Testing Library, MSW)
    - Test database setup (Docker PostgreSQL)
    - Coverage reports and interpretation

  **Must NOT do**:
  - Do not duplicate CONTRIBUTING.md content — link to it instead
  - Focus on the technical "how" not the policy (policies are in CONTRIBUTING.md)

  **Recommended Agent Profile**:
  - **Category**: `writing`
    - Reason: Technical development documentation
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (with Tasks 25-28)
  - **Parallel Group**: Wave 5
  - **Blocks**: Task 30
  - **Blocked By**: Tasks 4, 24

  **References**:

  **Pattern References**:
  - `CONTRIBUTING.md` — Contribution policies (link to this)
  - `Makefile` — Build targets to document
  - `internal/testutil/` — Test utilities to document
  - `web/src/test/` — Frontend test utilities to document

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: Contributing docs build in Sphinx
    Tool: Bash
    Preconditions: Content written
    Steps:
      1. Run `cd docs && make html`
      2. Assert exit code 0
    Expected Result: Contributing docs render
    Failure Indicators: Build errors
    Evidence: .sisyphus/evidence/task-29-contributing-docs.txt
  ```

  **Commit**: YES (standalone)
  - Message: `docs: add development and testing contributing guides`
  - Files: `docs/contributing/development.md`, `docs/contributing/testing.md`

- [x] 30. GitHub Actions CI Workflow (Build + Lint + Test)

  **What to do**:
  - Create `.github/workflows/ci.yml` triggered on push to main and pull requests:
    - **Go Backend Job**:
      - `go build ./...` — build check
      - `go vet ./...` — static analysis
      - `go test ./... -race -coverprofile=coverage.out` — tests with race detector
      - Upload coverage artifact
    - **Frontend Job** (parallel with backend):
      - `npm ci` — install dependencies
      - `npx tsc --noEmit` — type checking
      - `npm run lint` — ESLint
      - `npm run build` — production build
      - `npx vitest run` — unit tests
    - **Docker Build Job** (after backend + frontend pass):
      - `docker compose build` — build all images
      - Verify images build successfully
    - **Integration Test Job** (after Docker build):
      - Start services with `docker compose up -d`
      - Wait for health check: `curl -sf http://localhost:8080/health`
      - Run gRPC integration test: send spans via client SDK
      - Run HTTP integration test: query traces via curl
      - Stop services with `docker compose down`
  - Use PostgreSQL service container for Go tests

  **Must NOT do**:
  - Do not add deployment steps (Task 31/32)
  - Do not add caching optimizations in the initial version
  - Do not use self-hosted runners

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
    - Reason: CI/CD pipeline with service containers and integration tests
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: NO (depends on tests existing)
  - **Parallel Group**: Wave 6
  - **Blocks**: Tasks 31, 32, 33
  - **Blocked By**: Tasks 20, 22, 25

  **References**:

  **Pattern References**:
  - `Makefile` — Build targets (use these commands in CI)
  - `docker-compose.yml` — Service definitions for integration tests
  - `web/package.json` — Frontend scripts

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: CI workflow file is valid YAML
    Tool: Bash
    Preconditions: File created
    Steps:
      1. Run `python3 -c "import yaml; yaml.safe_load(open('.github/workflows/ci.yml'))"`
      2. Assert exit code 0
    Expected Result: Valid YAML syntax
    Failure Indicators: Parse errors
    Evidence: .sisyphus/evidence/task-30-ci-yaml.txt

  Scenario: CI workflow has all required jobs
    Tool: Bash
    Preconditions: File created
    Steps:
      1. Run `grep -c "go build\|go vet\|go test" .github/workflows/ci.yml`
      2. Assert count >= 3
      3. Run `grep -c "tsc --noEmit\|vitest\|npm run build" .github/workflows/ci.yml`
      4. Assert count >= 3
    Expected Result: All CI checks present
    Failure Indicators: Missing checks
    Evidence: .sisyphus/evidence/task-30-ci-checks.txt
  ```

  **Commit**: YES (standalone)
  - Message: `ci: add GitHub Actions CI workflow (build, lint, test, integration)`
  - Files: `.github/workflows/ci.yml`

- [x] 31. GitHub Actions Docker Build + Publish to GHCR

  **What to do**:
  - Create `.github/workflows/docker.yml`:
    - Trigger: push to main (latest tag) + version tags (v*)
    - Build multi-platform images (linux/amd64, linux/arm64)
    - Backend image: `ghcr.io/{owner}/tracer:{tag}`
    - Frontend image: `ghcr.io/{owner}/tracer-web:{tag}`
    - Push to GitHub Container Registry (GHCR)
    - Tag strategy: `latest` for main, `vX.Y.Z` for releases, `sha-{short}` for each push
  - Update `docker-compose.yml` to reference GHCR images as alternative to local builds

  **Must NOT do**:
  - Do not push images on pull requests (only on main/tags)
  - Do not use Docker Hub (GHCR is preferred for GitHub projects)

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
    - Reason: Docker multi-platform builds with GHCR publishing
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (with Tasks 32-33)
  - **Parallel Group**: Wave 6
  - **Blocks**: F1-F4
  - **Blocked By**: Tasks 7, 30

  **References**:

  **Pattern References**:
  - `Dockerfile` — Backend Docker build
  - `web/Dockerfile` — Frontend Docker build (updated in Task 7)
  - `docker-compose.yml` — Current service definitions

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: Docker workflow is valid YAML
    Tool: Bash
    Preconditions: File created
    Steps:
      1. Run `python3 -c "import yaml; yaml.safe_load(open('.github/workflows/docker.yml'))"`
      2. Assert exit code 0
    Expected Result: Valid YAML
    Failure Indicators: Parse errors
    Evidence: .sisyphus/evidence/task-31-docker-yaml.txt

  Scenario: Docker workflow references correct Dockerfiles
    Tool: Bash
    Preconditions: File created
    Steps:
      1. Run `grep -c "Dockerfile" .github/workflows/docker.yml`
      2. Assert count >= 1
    Expected Result: Docker build steps reference Dockerfiles
    Failure Indicators: Missing build configuration
    Evidence: .sisyphus/evidence/task-31-dockerfiles.txt
  ```

  **Commit**: YES (standalone)
  - Message: `ci: add Docker build and publish workflow (GHCR)`
  - Files: `.github/workflows/docker.yml`

- [x] 32. GitHub Actions Release Workflow (goreleaser + semver)

  **What to do**:
  - Install `goreleaser` configuration: `.goreleaser.yml`
    - Build Go binaries for: linux/amd64, linux/arm64, darwin/amd64, darwin/arm64
    - Build client SDK as a separate binary
    - Generate changelog from commits
    - Create GitHub Release with artifacts and changelog
    - Archive format: tar.gz
  - Create `.github/workflows/release.yml`:
    - Trigger: push tag `v*`
    - Steps: checkout, setup Go, run goreleaser
    - Create GitHub Release with auto-generated notes
  - Add release documentation to CONTRIBUTING.md: how to cut a release (tag + push)

  **Must NOT do**:
  - Do not set up Homebrew tap, Scoop, or other package managers
  - Do not automate npm publishing (client SDK is Go-only)

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
    - Reason: Release automation with goreleaser
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (with Tasks 31, 33)
  - **Parallel Group**: Wave 6
  - **Blocks**: F1-F4
  - **Blocked By**: Task 30

  **References**:

  **Pattern References**:
  - `go.mod` — Module path for goreleaser config
  - `cmd/main.go` — Main binary entry point

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: goreleaser config is valid
    Tool: Bash
    Preconditions: File created
    Steps:
      1. Run `test -f .goreleaser.yml && echo "exists"`
      2. Assert "exists"
      3. Run `python3 -c "import yaml; yaml.safe_load(open('.goreleaser.yml'))"`
      4. Assert exit code 0
    Expected Result: Valid goreleaser config
    Failure Indicators: Missing or invalid config
    Evidence: .sisyphus/evidence/task-32-goreleaser.txt

  Scenario: Release workflow is valid
    Tool: Bash
    Preconditions: File created
    Steps:
      1. Run `python3 -c "import yaml; yaml.safe_load(open('.github/workflows/release.yml'))"`
      2. Assert exit code 0
    Expected Result: Valid YAML
    Failure Indicators: Parse errors
    Evidence: .sisyphus/evidence/task-32-release-yaml.txt
  ```

  **Commit**: YES (standalone)
  - Message: `ci: add release workflow with goreleaser`
  - Files: `.goreleaser.yml`, `.github/workflows/release.yml`, `CONTRIBUTING.md`

- [x] 33. Docs Deployment (GitHub Pages)

  **What to do**:
  - Create `.github/workflows/docs.yml`:
    - Trigger: push to main (changes in `docs/` directory)
    - Steps: install Python deps, build Sphinx docs, deploy to GitHub Pages
    - Use `actions/deploy-pages` for deployment
    - Only deploy on main branch (not PRs)
  - Add `docs-preview` job to CI workflow: build docs on PRs without deploying
  - Add docs build status badge to README.md

  **Must NOT do**:
  - Do not set up custom domain (use default github.io domain)
  - Do not add versioned docs (single version for now)

  **Recommended Agent Profile**:
  - **Category**: `quick`
    - Reason: Standard GitHub Pages deployment workflow
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (with Tasks 31-32)
  - **Parallel Group**: Wave 6
  - **Blocks**: F1-F4
  - **Blocked By**: Tasks 24, 30

  **References**:

  **Pattern References**:
  - `docs/conf.py` — Sphinx configuration
  - `docs/requirements.txt` — Python dependencies
  - `README.md` — Add docs badge here

  **Acceptance Criteria**:

  **QA Scenarios:**

  ```
  Scenario: Docs workflow is valid YAML
    Tool: Bash
    Preconditions: File created
    Steps:
      1. Run `python3 -c "import yaml; yaml.safe_load(open('.github/workflows/docs.yml'))"`
      2. Assert exit code 0
    Expected Result: Valid YAML
    Failure Indicators: Parse errors
    Evidence: .sisyphus/evidence/task-33-docs-yaml.txt

  Scenario: README has docs badge
    Tool: Bash
    Preconditions: Badge added
    Steps:
      1. Run `grep -c "docs\|documentation" README.md | head -5`
      2. Assert count >= 1
    Expected Result: Documentation link/badge in README
    Failure Indicators: No docs reference in README
    Evidence: .sisyphus/evidence/task-33-readme-badge.txt
  ```

  **Commit**: YES (standalone)
  - Message: `ci: add GitHub Pages docs deployment workflow`
  - Files: `.github/workflows/docs.yml`, `README.md`

---

## Final Verification Wave (MANDATORY — after ALL implementation tasks)

> 4 review agents run in PARALLEL. ALL must APPROVE. Present consolidated results to user and get explicit "okay" before completing.

- [x] F1. **Plan Compliance Audit** — `oracle` — APPROVE (8/8 Must Have PASS, 12/12 Guardrails PASS)
  Read the plan end-to-end. For each "Must Have": verify implementation exists (read file, curl endpoint, run command). For each "Must NOT Have": search codebase for forbidden patterns — reject with file:line if found. Check evidence files exist in .sisyphus/evidence/. Compare deliverables against plan.
  Output: `Must Have [8/8] | Must NOT Have [12/12] | Tasks [33/33] | VERDICT: APPROVE`

- [x] F2. **Code Quality Review** — `unspecified-high` — APPROVE (Build PASS, Lint PASS, Tests PASS, Quality PASS)
  Run `go build ./...` + `go vet ./...` + `go test ./...` + `cd web && npx tsc --noEmit && npm run build`. Review all changed files for: AI slop (excessive comments, over-abstraction, generic names), unused imports, commented-out code, `fmt.Sprint` in hot paths. Check `go vet` for common mistakes.
  Output: `Build [PASS] | Vet [PASS] | Tests [40 pass/0 fail] | Files [CLEAN] | VERDICT: APPROVE`

- [x] F3. **Real Manual QA** — `unspecified-high` — APPROVE (BUILD 5/5, INTEGRATION 6/6, FILES 6/6, CROSS-COMPONENT 4/4)
  Start from clean state (`docker compose up --build -d`). Execute EVERY QA scenario from EVERY task. Test cross-task integration: ingest spans via gRPC → query via HTTP → view in frontend. Test edge cases: empty state, invalid input, rapid actions. Save to `.sisyphus/evidence/final-qa/`.
  Output: `Scenarios [21/21 pass] | Integration [6/6] | Cross-Component [4/4] | VERDICT: APPROVE`

- [x] F4. **Scope Fidelity Check** — `deep` — APPROVE (12/12 Guardrails PASS, SCOPE CLEAN, 0 issues)
  For each task: read "What to do", read actual diff (git log/diff). Verify 1:1 — everything in spec was built (no missing), nothing beyond spec was built (no creep). Check "Must NOT do" compliance. Detect cross-task contamination: Task N touching Task M's files. Flag unaccounted changes.
  Output: `Tasks [33/33 compliant] | Contamination [CLEAN] | Unaccounted [CLEAN] | VERDICT: APPROVE`

---

## Commit Strategy

- **Wave 0**: `fix: regenerate proto and ORM models to fix compilation errors` - proto/common.proto, gen/, models/, db_models/
- **Wave 1**: `chore: add OSS project scaffolding (LICENSE, README, templates)` - LICENSE, README.md, CONTRIBUTING.md, CODE_OF_CONDUCT.md, SECURITY.md, .github/
- **Wave 1**: `fix: fix frontend runtime bugs and production Dockerfile` - web/src/pages/*.tsx, web/Dockerfile
- **Wave 1**: `refactor: remove dead code (nil tracer, unused middleware)` - cmd/main.go, pkg/middleware/
- **Wave 2**: `refactor: unify backend data path and extract shared utilities` - internal/service/, cmd/, pkg/
- **Wave 2**: `feat: implement input validation for all handlers` - internal/models/
- **Wave 2**: `docs: add Go package documentation` - doc.go files across all packages
- **Wave 3**: `feat: migrate frontend to TanStack Query with custom hooks` - web/src/
- **Wave 4**: `test: add test infrastructure and example tests` - **/*_test.go, web/src/**/*.test.tsx
- **Wave 5**: `docs: add Sphinx documentation site` - docs/
- **Wave 6**: `ci: add GitHub Actions CI/CD pipeline` - .github/workflows/

---

## Success Criteria

### Verification Commands
```bash
go build ./...                                                    # Expected: exit 0, no errors
go vet ./...                                                      # Expected: exit 0, no warnings
go test ./...                                                     # Expected: all tests pass
cd web && npx tsc --noEmit && npm run build                      # Expected: exit 0
cd web && npx vitest run                                          # Expected: all tests pass
cd docs && make html && test -f docs/_build/html/index.html       # Expected: Sphinx builds
test -f LICENSE                                                   # Expected: Apache 2.0
test -f README.md                                                 # Expected: exists
test -f CONTRIBUTING.md                                           # Expected: exists
docker compose build                                              # Expected: all services build
```

### Final Checklist
- [x] All "Must Have" present
- [x] All "Must NOT Have" absent
- [x] All tests pass (Go + Vitest)
- [x] Sphinx docs build without errors
- [x] CI/CD pipeline runs green
- [x] All OSS project files present
