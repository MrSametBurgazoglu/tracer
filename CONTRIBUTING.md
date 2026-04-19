# Contributing to Tracer

Thanks for your interest in contributing to Tracer. We welcome contributions from everyone.

## Getting Started

### Prerequisites

- Go 1.25+
- Node.js 22+
- Docker and Docker Compose
- Protocol Buffers compiler (protoc) with Go plugins:
  ```bash
  go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
  go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
  ```

### Setup

1. Fork the repository
2. Clone your fork locally
   ```bash
   git clone https://github.com/YOUR_USERNAME/tracer.git
   cd tracer
   ```
3. Create a feature branch
   ```bash
   git checkout -b feature/your-feature-name
   ```
4. Copy the example environment file
   ```bash
   cp .env.example .env
   ```
5. Start the development environment
   ```bash
   docker compose up -d
   ```

## Development

### Building

Build the Go backend:
```bash
make build
```

Build the frontend:
```bash
cd web && npm run build
```

### Code Generation

Regenerate protobuf code:
```bash
make proto
```

Regenerate ORM models:
```bash
make orm
```

When modifying protobuf definitions or database models, run both commands:
```bash
make proto && make orm
```

### Running Locally

Run the backend server:
```bash
make run-server
```

Run an example:
```bash
make run-example
```

Run the frontend dev server:
```bash
cd web && npm run dev
```

## Code Style

### Go

- Format code with `gofmt`
- Run `go vet ./...` before committing
- Follow standard Go conventions

### Frontend

- Format code with `eslint`
- Run `cd web && npm run lint` before committing

## Testing

Run backend tests:
```bash
go test ./...
```

Run frontend tests:
```bash
cd web && npx vitest run
```

## Commit Convention

We follow conventional commits format:

- `feat:` New feature
- `fix:` Bug fix
- `docs:` Documentation changes
- `style:` Code style changes (formatting, no code changes)
- `refactor:` Code refactoring
- `test:` Adding or updating tests
- `chore:` Build process or auxiliary tool changes

Examples:
```
feat: add span aggregation endpoint
fix: handle nil pointer in query processor
docs: update contributing guidelines
test: add unit tests for proto parser
```

## Pull Request Process

1. Update documentation if needed
2. Ensure all tests pass
3. Update your branch with the latest main:
   ```bash
   git fetch upstream
   git rebase upstream/main
   ```
4. Push to your fork and create a pull request
5. Wait for review and address feedback

## Questions?

Feel free to open an issue for questions or discussion.
