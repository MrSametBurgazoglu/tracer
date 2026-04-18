# Decisions

## 2026-04-17 Architecture
- Write-through cache: PostgreSQL first, then cache
- Batch defaults: 100 spans / 5s flush / 10K max buffer
- Cache TTL: 7 days, cleanup every 1 hour, 100K max items
- Auth: single API key from TRACER_API_KEY env var
- gRPC port: 4317 (default)
- Process auto-registration on first span batch
