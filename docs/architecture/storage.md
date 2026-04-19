# Storage

This document describes Tracer's storage architecture, including the PostgreSQL schema, Enterprise ORM integration, and auto-migration.

## Database Schema

Tracer uses PostgreSQL 18 as its primary data store. The schema consists of two main tables: `processes` and `spans`.

### Processes Table

The `processes` table stores information about service instances that generate spans.

```sql
CREATE TABLE processes (
    id UUID PRIMARY KEY,
    service_name VARCHAR(255) NOT NULL,
    name VARCHAR(255),
    host VARCHAR(255) NOT NULL,
    process_type VARCHAR(50) NOT NULL,
    tags JSONB,
    extra JSONB,
    created_at TIMESTAMP NOT NULL
);
```

#### Fields

- `id` — Unique process identifier (UUID)
- `service_name` — Name of the service (e.g., "user-service")
- `name` — Human-readable name (optional)
- `host` — Hostname or IP address of the service instance
- `process_type` — Either "endpoint" or "internal"
- `tags` — JSONB key-value metadata
- `extra` — JSONB arbitrary additional data
- `created_at` — Timestamp when the process was registered

#### Indexes

- Primary key on `id`
- Index on `service_name` for fast lookups by service name

### Spans Table

The `spans` table stores individual span records with full trace context.

```sql
CREATE TABLE spans (
    id UUID PRIMARY KEY,
    trace_id VARCHAR(255) NOT NULL,
    span_id VARCHAR(255) NOT NULL,
    parent_span_id VARCHAR(255),
    process_id UUID REFERENCES processes(id),
    operation VARCHAR(255) NOT NULL,
    name VARCHAR(255),
    span_type VARCHAR(50) NOT NULL,
    start_time TIMESTAMP NOT NULL,
    duration_ns BIGINT NOT NULL,
    tags JSONB,
    logs JSONB,
    extra JSONB,
    created_at TIMESTAMP NOT NULL
);
```

#### Fields

- `id` — Unique span identifier (UUID)
- `trace_id` — Trace identifier shared by all spans in a trace
- `span_id` — Unique span identifier (string)
- `parent_span_id` — Parent span ID for hierarchical relationships (optional)
- `process_id` — Foreign key to the `processes` table
- `operation` — Name of the operation being traced (e.g., "SELECT * FROM users")
- `name` — Human-readable span name (optional, defaults to operation)
- `span_type` — One of: "internal", "database", "internal-service", "middleware", "external-service"
- `start_time` — When the operation started
- `duration_ns` — Duration in nanoseconds
- `tags` — JSONB key-value metadata
- `logs` — JSONB array of log entries
- `extra` — JSONB arbitrary additional data
- `created_at` — Timestamp when the span was stored

#### Indexes

- Primary key on `id`
- Index on `trace_id` for efficient trace queries
- Index on `span_id` for single span lookups
- Index on `process_id` for filtering by service
- Index on `start_time` for time-range queries
- Composite index on `(process_id, span_type)` for service+type filtering
- Composite index on `(trace_id, span_id)` for trace queries

## Enterprise ORM

Tracer uses the [Enterprise ORM](https://github.com/MrSametBurgazoglu/enterprise) for type-safe database operations. The ORM provides:

### Model Generation

Models are generated from the database schema using the ORM's code generation:

```bash
make orm
```

This generates type-safe Go models in the `models/` directory with:

- Struct definitions matching database tables
- Query builder methods (Where, Order, Paging, etc.)
- Type-safe field accessors
- Automatic JSON marshaling for JSONB columns

### Model Example

```go
type span struct {
    ID          uuid.UUID
    TraceID     string
    SpanID      string
    ParentSpanID *string
    ProcessID   uuid.UUID
    Operation   string
    Name        *string
    SpanType    SpanType
    StartTime   time.Time
    DurationNs  int
    Tags        map[string]any
    Logs        map[string]any
    Extra       map[string]any
    CreatedAt   time.Time
}

// Query builder methods
func (s *spanList) IsTraceIDEqual(traceID string) *spanList
func (s *spanList) IsProcessIDEqual(processID uuid.UUID) *spanList
func (s *spanList) IsSpanTypeEqual(spanType SpanType) *spanList
func (s *spanList) StartTimeGreaterThan(t time.Time) *spanList
func (s *spanList) OrderDesc(field string) *spanList
func (s *spanList) Paging(offset, limit int) *spanList
func (s *spanList) List() error
```

### Usage Pattern

```go
// Create a new span list with context
spanList := models.NewspanList(ctx, db)

// Apply filters
spanList.Where(spanList.IsTraceIDEqual(traceID))
spanList.Where(spanList.IsSpanTypeEqual(models.SpanTypeDatabase))

// Apply ordering and pagination
spanList.OrderDesc("start_time")
spanList.Paging(0, 100)

// Execute query
if err := spanList.List(); err != nil {
    // handle error
}

// Access results
for _, span := range spanList.Items {
    fmt.Println(span.GetOperation())
}
```

## Auto-Migration

Tracer automatically applies database migrations on startup using the Enterprise ORM's migration system.

### Migration Process

In `cmd/main.go`:

```go
migrate.AutoApplyMigration(context.Background(), dbURL, "tracer_schema",
    db_models.Process(),
    db_models.Span(),
)
```

This ensures the database schema is always up to date without manual intervention.

### Migration Benefits

- Zero-downtime schema updates
- Automatic rollback on failure
- Idempotent operations (safe to run multiple times)
- No manual SQL scripts required
- Schema version tracking

### Schema Evolution

When modifying the database schema:

1. Update the model definitions in `db_models/`
2. Run `make orm` to regenerate models
3. Restart the server
4. Migration is applied automatically

## JSONB Storage

Tags, logs, and extra fields are stored as JSONB for flexibility:

### Tags

Key-value string pairs for metadata:

```json
{
  "db.system": "postgresql",
  "db.rows_affected": "42",
  "service.status_code": "200"
}
```

### Logs

Array of structured log entries:

```json
{
  "entries": [
    {
      "timestamp": "2026-04-19T10:30:00Z",
      "message": "Processing complete",
      "fields": {
        "user_count": "42",
        "cache_hit": "false"
      }
    }
  ]
}
```

### Extra

Arbitrary JSON data for custom use cases:

```json
{
  "request_headers": {
    "Content-Type": "application/json",
    "Authorization": "Bearer token"
  },
  "response_headers": {
    "Content-Type": "application/json"
  }
}
```

## Performance Considerations

### Query Optimization

- Time-range queries use the `start_time` index
- Service filtering uses the `(process_id, span_type)` composite index
- Trace queries use the `(trace_id, span_id)` composite index
- Pagination limits result set size

### Connection Pooling

The ORM maintains a connection pool to PostgreSQL:

- Default pool size: Configured by Go's database/sql package
- Max connections: Determined by database server
- Connection timeout: 3 seconds
- Query timeout: Configured per query

### Partitioning (Future)

For high-volume deployments, consider partitioning the `spans` table by time:

- Partition by month or week
- Automatically create new partitions
- Archive old partitions to cold storage

## Backup and Recovery

### Backup Strategy

```bash
# Full backup
pg_dump -h localhost -U tracer -d tracer > backup.sql

# Schema-only backup
pg_dump -h localhost -U tracer -d tracer --schema-only > schema.sql

# Data-only backup
pg_dump -h localhost -U tracer -d tracer --data-only > data.sql
```

### Restore Strategy

```bash
# Restore from backup
psql -h localhost -U tracer -d tracer < backup.sql
```

### Point-in-Time Recovery

Configure PostgreSQL for WAL archiving to enable point-in-time recovery:

```sql
ALTER SYSTEM SET wal_level = replica;
ALTER SYSTEM SET archive_mode = on;
ALTER SYSTEM SET archive_command = 'cp %p /path/to/archive/%f';
```

## Data Retention

Tracer does not automatically delete old data. Implement a retention policy based on your requirements:

```sql
-- Delete spans older than 30 days
DELETE FROM spans WHERE created_at < NOW() - INTERVAL '30 days';

-- Delete processes with no associated spans
DELETE FROM processes
WHERE id NOT IN (SELECT DISTINCT process_id FROM spans)
AND created_at < NOW() - INTERVAL '30 days';
```

Consider using PostgreSQL's `pg_cron` extension for automated cleanup.
