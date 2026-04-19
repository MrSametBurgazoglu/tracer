# gRPC API

The gRPC API provides a high-performance binary interface for ingesting trace data. It runs on port 4317, following the OTLP (OpenTelemetry Protocol) standard for compatibility with observability tools.

## Service Definition

The gRPC API is defined in `proto/ingest.proto`:

```protobuf
service IngestService {
  rpc ReportSpans(ReportSpansRequest) returns (ReportSpansResponse);
  rpc RegisterProcess(RegisterProcessRequest) returns (RegisterProcessResponse);
}
```

## Connection

### Endpoint

```
grpc://localhost:4317
```

### Authentication

The gRPC service uses an API key interceptor. Configure the `API_KEY` environment variable or set it in your client configuration.

### Client Example (Go)

```go
import (
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
    tracerv1 "github.com/MrSametBurgazoglu/tracer/gen/tracerv1"
)

conn, err := grpc.Dial("localhost:4317",
    grpc.WithTransportCredentials(insecure.NewCredentials()),
)
if err != nil {
    log.Fatal(err)
}
defer conn.Close()

client := tracerv1.NewIngestServiceClient(conn)
```

## ReportSpans

Submit one or more spans to the tracer server.

### Request

```protobuf
message ReportSpansRequest {
  Process process = 1;
  repeated Span spans = 2;
}
```

#### Process

```protobuf
message Process {
  string id = 1;
  string service_name = 2;
  string host = 3;
  ProcessType type = 4;
  map<string, string> tags = 5;
  string extra = 6;
  string name = 7;
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `id` | string | No | Process ID (generated if not provided) |
| `service_name` | string | Yes | Name of the service |
| `host` | string | Yes | Hostname or IP address |
| `type` | ProcessType | Yes | `PROCESS_TYPE_ENDPOINT` or `PROCESS_TYPE_INTERNAL` |
| `tags` | map<string, string> | No | Key-value metadata |
| `extra` | string | No | Arbitrary JSON string |
| `name` | string | No | Human-readable name |

#### Span

```protobuf
message Span {
  string trace_id = 1;
  string span_id = 2;
  string parent_span_id = 3;
  string operation = 4;
  SpanType type = 5;
  google.protobuf.Timestamp start_time = 6;
  int64 duration_ns = 7;
  map<string, string> tags = 8;
  repeated LogEntry logs = 9;
  string extra = 10;
  string name = 11;
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `trace_id` | string | Yes | Trace identifier |
| `span_id` | string | Yes | Unique span identifier |
| `parent_span_id` | string | No | Parent span ID |
| `operation` | string | Yes | Operation name |
| `type` | SpanType | Yes | Span type enum |
| `start_time` | Timestamp | Yes | Start time |
| `duration_ns` | int64 | Yes | Duration in nanoseconds |
| `tags` | map<string, string> | No | Key-value metadata |
| `logs` | repeated LogEntry | No | Log entries |
| `extra` | string | No | Arbitrary JSON string |
| `name` | string | No | Human-readable name |

#### SpanType Enum

```protobuf
enum SpanType {
  SPAN_TYPE_INTERNAL = 0;
  SPAN_TYPE_DATABASE = 1;
  SPAN_TYPE_INTERNAL_SERVICE = 2;
  SPAN_TYPE_MIDDLEWARE = 3;
  SPAN_TYPE_EXTERNAL_SERVICE = 4;
}
```

#### LogEntry

```protobuf
message LogEntry {
  google.protobuf.Timestamp timestamp = 1;
  string message = 2;
  map<string, string> fields = 3;
}
```

### Response

```protobuf
message ReportSpansResponse {
  int32 accepted_count = 1;
}
```

| Field | Type | Description |
|-------|------|-------------|
| `accepted_count` | int32 | Number of spans accepted |

### Example

```go
import (
    "time"
    "google.golang.org/protobuf/types/known/timestamppb"
    tracerv1 "github.com/MrSametBurgazoglu/tracer/gen/tracerv1"
)

req := &tracerv1.ReportSpansRequest{
    Process: &tracerv1.Process{
        ServiceName: "user-service",
        Host:        "localhost",
        Type:        tracerv1.ProcessType_PROCESS_TYPE_ENDPOINT,
    },
    Spans: []*tracerv1.Span{
        {
            TraceId:    "trace-123",
            SpanId:     "span-456",
            Operation:  "GetUserProfile",
            Type:       tracerv1.SpanType_SPAN_TYPE_INTERNAL_SERVICE,
            StartTime:  timestamppb.New(time.Now()),
            DurationNs: 5000000, // 5ms
            Tags: map[string]string{
                "service.name": "user-service",
                "user.id":      "42",
            },
        },
    },
}

resp, err := client.ReportSpans(ctx, req)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Accepted %d spans\n", resp.AcceptedCount)
```

## RegisterProcess

Register a new service process. If a process with the same service name already exists, the existing process ID is returned.

### Request

```protobuf
message RegisterProcessRequest {
  Process process = 1;
}
```

The `Process` message is the same as in `ReportSpansRequest`.

### Response

```protobuf
message RegisterProcessResponse {
  string process_id = 1;
}
```

| Field | Type | Description |
|-------|------|-------------|
| `process_id` | string | Process ID (UUID) |

### Example

```go
req := &tracerv1.RegisterProcessRequest{
    Process: &tracerv1.Process{
        ServiceName: "user-service",
        Host:        "localhost",
        Type:        tracerv1.ProcessType_PROCESS_TYPE_INTERNAL,
        Tags: map[string]string{
            "version": "1.0.0",
            "env":     "production",
        },
    },
}

resp, err := client.RegisterProcess(ctx, req)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Process ID: %s\n", resp.ProcessId)
```

## Error Handling

### Common Errors

| Status | Description |
|--------|-------------|
| `InvalidArgument` | Missing required fields or invalid data |
| `NotFound` | Referenced process does not exist |
| `Internal` | Server-side error |

### Error Example

```go
resp, err := client.ReportSpans(ctx, req)
if err != nil {
    st, ok := status.FromError(err)
    if ok {
        switch st.Code() {
        case codes.InvalidArgument:
            log.Printf("Invalid argument: %v", st.Message())
        case codes.NotFound:
            log.Printf("Not found: %v", st.Message())
        default:
            log.Printf("Error: %v", st.Message())
        }
    }
    return
}
```

## Best Practices

### Batching

Send multiple spans in a single `ReportSpans` call to reduce network overhead:

```go
// Good: Batch multiple spans
req := &tracerv1.ReportSpansRequest{
    Process: process,
    Spans:   []*tracerv1.Span{span1, span2, span3, span4, span5},
}

// Avoid: Sending spans one at a time
for _, span := range spans {
    req := &tracerv1.ReportSpansRequest{
        Process: process,
        Spans:   []*tracerv1.Span{span},
    }
    client.ReportSpans(ctx, req)
}
```

### Process Reuse

Register a process once and reuse the process ID for subsequent `ReportSpans` calls:

```go
// Register process once
processResp, _ := client.RegisterProcess(ctx, &tracerv1.RegisterProcessRequest{
    Process: process,
})
processID := processResp.ProcessId

// Reuse process ID in ReportSpans
req := &tracerv1.ReportSpansRequest{
    Process: &tracerv1.Process{
        Id: processID, // Reuse existing process
    },
    Spans: spans,
}
```

### Trace Context

Maintain trace context across service boundaries:

```go
// Parent service
parentSpan := &tracerv1.Span{
    TraceId:    uuid.New().String(),
    SpanId:     uuid.New().String(),
    Operation:  "ProcessRequest",
    Type:       tracerv1.SpanType_SPAN_TYPE_INTERNAL_SERVICE,
    StartTime:  timestamppb.New(time.Now()),
    DurationNs: 10000000,
}

// Child service
childSpan := &tracerv1.Span{
    TraceId:      parentSpan.TraceId, // Same trace ID
    ParentSpanId: parentSpan.SpanId,  // Parent span ID
    SpanId:       uuid.New().String(),
    Operation:    "DatabaseQuery",
    Type:         tracerv1.SpanType_SPAN_TYPE_DATABASE,
    StartTime:    timestamppb.New(time.Now()),
    DurationNs:   5000000,
}
```

## Query Service

The gRPC query service provides additional RPCs for querying trace data. See `proto/query.proto` for the full definition.

### Available RPCs

- `GetTrace` — Get all spans for a specific trace
- `ListTraces` — List traces with filtering and pagination
- `GetSpan` — Get a single span by ID
- `ListProcesses` — List registered processes
- `GetProcess` — Get a single process by ID

Note: The query service is primarily used by the web dashboard. For most use cases, prefer the HTTP Query API.
