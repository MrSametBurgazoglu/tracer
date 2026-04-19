# Learnings

## 2026-04-19 Session Start
- Enterprise ORM BulkCreate: `spanList.Create(list ...*span)` → `client.BulkCreate()` → single INSERT with multiple VALUE tuples
- `SetDefaults()` must be called manually before batch create (currently only called inside `span.Create()`)
- All spans in a ReportSpans call share the same process (process resolution is per-batch)
- Client SDK already batches spans; bottleneck is server-side individual inserts
- Raw SQL available via `IDatabase.Exec/Query/QueryRow` (embeds `client.DatabaseClient`)
- `*pgxpool.Pool` is private, NOT directly exposed — use IDatabase methods
- T2-T4 (bug fixes) already done from previous plan's final verification fix commit (75a0fa8)
