# Generated Code

This project contains auto-generated code tracked in git. **Do not manually edit these files.**

## Generated Directories

| Directory | Source | Contents |
|-----------|--------|----------|
| `gen/tracerv1/` | `proto/*.proto` | Go protobuf message types and gRPC service stubs |
| `models/` | `db_models/` | Go ORM model files generated from schema definitions |

## Regeneration

### Protobuf (gen/)

```bash
make proto
```

Prerequisites:
- `protoc` (Protocol Buffers compiler)
- `protoc-gen-go` plugin
- `protoc-gen-go-grpc` plugin

All three must be in your `PATH`.

### ORM models (models/)

```bash
make orm
```

Runs `generate/main.go` which reads schema definitions from `db_models/` and outputs Go models to `models/`.

## Warning

Never edit files in `gen/` or `models/` directly. Change the source definitions instead and regenerate:

- For `gen/` changes → edit files in `proto/`
- For `models/` changes → edit files in `db_models/`
