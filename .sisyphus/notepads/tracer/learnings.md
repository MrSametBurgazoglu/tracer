# Learnings

## 2026-04-17 Session Start
- Enterprise ORM: Code-gen based, active record pattern, pgxpool
- ORM model pattern: function returning *models.Table with fields, relations, indexes
- ORM CRUD: NewModel(ctx, db) → Set*() → Create()/Get()/Update()/Delete()
- ORM filters: model.Where(model.IsFieldEqual(value))
- ORM relations: ManyToOne, OneToMany, ManyToMany
- ORM errors: client.NotFoundError for missing records
- gRPC auth: metadata.FromIncomingContext, x-api-key header
- Cache: map[string]CacheItem + sync.RWMutex, lazy TTL + background cleanup

## 2026-04-19 Test Infrastructure Setup
- Test helpers: Create testutil package with DB, Store, Service, Cache factories
- Test cleanup: Use t.Cleanup() for automatic resource cleanup in tests
- Test DB: Use dedicated tracer_test database to avoid polluting main DB
- Table truncation: Truncate spans before processes due to FK constraints (CASCADE)
- HTTP tests: httptest.NewServer with handler.SetHandlers() for endpoint testing
- gRPC tests: Can't import cmd package (main package), use HTTP tests or implement gRPC handlers in test files
- Test framework: github.com/stretchr/testify for assertions
- Makefile test target: go test ./... -v -race -coverprofile=coverage.out
