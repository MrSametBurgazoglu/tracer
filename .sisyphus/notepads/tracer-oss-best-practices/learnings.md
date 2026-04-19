# Learnings

## 2026-04-19 Session Start (Inherited from tracer plan)
- Enterprise ORM: Code-gen based, active record pattern, pgxpool
- ORM model pattern: function returning *models.Table with fields, relations, indexes
- ORM CRUD: NewModel(ctx, db) → Set*() → Create()/Get()/Update()/Delete()
- ORM filters: model.Where(model.IsFieldEqual(value))
- ORM relations: ManyToOne, OneToMany, ManyToMany
- ORM errors: client.NotFoundError for missing records
- gRPC auth: metadata.FromIncomingContext, x-api-key header
- Cache: map[string]CacheItem + sync.RWMutex, lazy TTL + background cleanup

## 2026-04-19 OSS Best Practices Plan
- Project does NOT compile (8 errors from stale generated code - missing Name field)
- Enterprise ORM (github.com/MrSametBurgazoglu/enterprise) is already open source
- gen/ and models/ are in .gitignore - need to unignore and commit
- Frontend has runtime bugs: undefined `filtered` variable in TraceList.tsx and SpanList.tsx
- LSP errors in store.go, query_service.go, ingest_service.go, client/reporter.go, client/span.go

## 2026-04-19 Task 1: Fix Compilation Errors (PHASE 0 GATE)
- Root cause: Generated code (gen/ and models/) was stale - proto definitions already had `name` field
- Proto file (proto/common.proto) already contained `name` field for Span (line 37) and Process (line 47)
- DB models (db_models/span.go line 21, db_models/process.go line 18) already had `Name` field
- Solution: Regenerate proto code with `make proto` and ORM models with `make orm`
- Prerequisite: Installed protoc-gen-go and protoc-gen-go-grpc via `go install`
- Had to add ~/go/bin to PATH for protoc to find the plugins
- After regeneration: All 28 compilation errors resolved (0 errors in LSP diagnostics)
- Updated .gitignore to remove `/gen/` and `/models/` entries so generated code is now tracked
- Verification: `go build ./...` and `go build ./client/...` both pass with exit code 0
- Generated code now includes:
  - Span.Name field (protobuf field 11) with GetName() method
  - Process.Name field (protobuf field 7) with GetName() method
  - ORM span model with SetName(v *string), GetName() *string, SetNameField()
  - ORM process model with SetName(v *string), GetName() *string, SetNameField()
