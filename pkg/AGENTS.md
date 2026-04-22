# PKG — Public Utility Packages

## OVERVIEW
Reusable Go packages for HTTP handling, caching, middleware, pagination, and string/config utilities. All importable by external consumers.

## WHERE TO LOOK
| Package | File | Purpose |
|---------|------|---------|
| `base_handler` | `base_handler/writer.go`, `base_handler/models.go` | JSON response writer + `{Data, ErrorMsg}` envelope |
| `cache` | `cache/cache.go` | In-memory TTL cache with background cleanup goroutine |
| `common` | `common/errors.go` | Typed error constructors: BadRequest/NotFound/InternalError/Unauthorized/Forbidden |
| `config` | `config/config.go` | godotenv + envconfig loading wrapper |
| `convert` | `convert/*.go` | Proto ↔ domain model converters (span, process, log) |
| `middleware` | `middleware/cors.go`, `middleware/auth.go` | CORS (HTTP) + API key interceptor (gRPC) |
| `paging` | `paging/paging.go` | Base64-encoded offset pagination tokens (EncodePageToken/DecodePageToken) |
| `strutil` | `strutil/*.go` | String utility functions |

## KEY PATTERNS
- **Error responses**: `common.NewBadRequest("msg")` → `ErrorResponse{StatusCode, Msg}`. Used in handlers via `base_handler.SetJSONResponse(w, r, data, errResp)`
- **Cache**: `cache.NewCache(ttl, maxSize)` → `Set(key, value)`, `Get(key) (interface{}, bool)`, `Delete(prefix)`. Uses `interface{}` values — callers must type-assert with comma-ok
- **CORS**: `middleware.CORS(allowedOrigins)` returns `func(http.Handler) http.Handler`
- **gRPC auth**: `middleware.APIKeyInterceptor` reads `TRACER_API_KEY` env on every request (not cached). Empty key = auth bypass
- **Pagination**: opaque tokens via `paging.EncodePageToken(offset int) string` → base64. Not cursor-based

## NOTES
- Cache uses `interface{}` values — all consumers do type assertions. Prefer comma-ok to avoid panics
- `convert/` handles proto↔domain conversion for both ingest (proto→ORM) and query (store model→DTO) paths
