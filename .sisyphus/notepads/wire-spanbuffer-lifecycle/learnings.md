# Learnings

## SpanBuffer Lifecycle Integration

### Config Pattern
- The project uses `github.com/sethvargo/go-envconfig` for env var parsing
- Struct tags use `env:"VAR_NAME"` format
- Pointer fields in config structs are initialized only if corresponding env vars are set
- Need to handle nil pointer cases in application code

### Service Interface Extension
- Added `Stop()` method to the `Service` interface in `internal/service/service.go`
- Implementation calls `s.buffer.Stop()` to flush and stop the SpanBuffer
- The service struct already had a `buffer` field from the SpanBuffer implementation

### Shutdown Sequence Order
The correct shutdown order in `cmd/main.go`:
1. Signal received (SIGINT/SIGTERM)
2. HTTP server shutdown (`hs.Shutdown(ctx)`)
3. gRPC graceful stop (`gsrv.GracefulStop()`)
4. Service stop (`svc.Stop()`) — flushes buffer
5. Defers run LIFO: `c.Stop()`, `store.Exit()`, `db.Exit()`

This ensures:
- Servers stop accepting new requests
- SpanBuffer flushes all buffered spans to the database
- Database connection is closed last

### Environment Variables
- `BATCH_FLUSH_INTERVAL_MS`: Controls how often the buffer flushes (default: 500ms)
- `BATCH_MAX_SIZE`: Controls max buffer size before forced flush (default: 100)
- If env vars are not set, defaults are applied in `InitService`

### Code Changes Made
1. `internal/configs/models.go`: Added `Batch` struct and `Batch *Batch` field to `EnvVars`
2. `internal/service/service.go`: Added `Stop()` method to Service interface and implementation
3. `cmd/main.go`: Updated InitService call with env vars and added `svc.Stop()` to shutdown sequence

### Build Verification
- All packages build successfully with `go build ./...`
- No new errors or warnings introduced
