# Decisions

## 2026-04-19: Service Layer as Single Source of Truth
- Decision: All business logic must go through the service layer (handler → service → store → DB)
- Rationale: Ensures consistent behavior across HTTP and gRPC APIs, easier to maintain and test
- Cache management moved into service layer - service holds cache reference
- Service interface includes both read operations (from HTTP) and write operations (from gRPC ingest)
- gRPC handlers are now thin wrappers that delegate to service methods
- This pattern allows future additions (WebSocket, queue consumers) to reuse same business logic
- Service layer gets ORM access via store.GetClient() for write operations
