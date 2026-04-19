# Development Setup

This guide covers setting up a development environment for contributing to Tracer.

## Prerequisites

- Go 1.25+
- Node.js 22+
- Docker and Docker Compose
- Protocol Buffers compiler (protoc) with Go plugins
- Git

## Installing Dependencies

### Go

Install Go 1.25 or later:

```bash
# On macOS
brew install go

# On Ubuntu/Debian
wget https://go.dev/dl/go1.25.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.25.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin
```

Verify installation:

```bash
go version
# Output: go version go1.25 linux/amd64
```

### Node.js

Install Node.js 22 or later:

```bash
# On macOS
brew install node

# On Ubuntu/Debian
curl -fsSL https://deb.nodesource.com/setup_22.x | sudo -E bash -
sudo apt-get install -y nodejs
```

Verify installation:

```bash
node --version
# Output: v22.0.0

npm --version
# Output: 10.0.0
```

### Docker

Install Docker and Docker Compose:

```bash
# On macOS
brew install --cask docker

# On Ubuntu/Debian
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh
sudo usermod -aG docker $USER
```

Verify installation:

```bash
docker --version
# Output: Docker version 24.0.0, build ...

docker compose version
# Output: Docker Compose version v2.20.0
```

### Protocol Buffers

Install protoc and Go plugins:

```bash
# Install protoc
# On macOS
brew install protobuf

# On Ubuntu/Debian
sudo apt-get install -y protobuf-compiler

# Install Go plugins
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Add to PATH
export PATH=$PATH:$(go env GOPATH)/bin
```

Verify installation:

```bash
protoc --version
# Output: libprotoc 24.0

protoc-gen-go --version
# Output: protoc-gen-go v1.30.0

protoc-gen-go-grpc --version
# Output: protoc-gen-go-grpc v1.3.0
```

## Setting Up the Repository

### Fork and Clone

1. Fork the repository on GitHub
2. Clone your fork locally:

```bash
git clone https://github.com/YOUR_USERNAME/tracer.git
cd tracer
```

3. Add the upstream remote:

```bash
git remote add upstream https://github.com/MrSametBurgazoglu/tracer.git
```

### Install Go Dependencies

```bash
go mod download
go mod verify
```

### Install Frontend Dependencies

```bash
cd web
npm install
cd ..
```

### Configure Environment

Copy the example environment file:

```bash
cp .env.example .env
```

Edit `.env` to match your local setup:

```bash
# .env
SERVICE_NAME=tracer
POSTGRES_SERVER=localhost
POSTGRES_PORT=5432
POSTGRES_USER=tracer
POSTGRES_PASSWORD=tracer
POSTGRES_DB=tracer
GRPC_PORT=4317
HTTP_PORT=:8080
```

## Starting the Development Environment

### Option 1: Using Docker Compose (Recommended)

Start all services with Docker Compose:

```bash
# Start all services
docker compose up -d

# View logs
docker compose logs -f

# Stop all services
docker compose down
```

This starts PostgreSQL, the Tracer server, and the web dashboard.

### Option 2: Local Development

Run components locally for faster iteration:

#### Start PostgreSQL

```bash
docker compose up -d postgres
```

#### Run the Server

```bash
make run-server
```

Or run directly:

```bash
go run ./cmd/main.go
```

The server will start on:
- gRPC: `localhost:4317`
- HTTP: `localhost:8080`

#### Run the Web Dashboard

In a new terminal:

```bash
cd web
npm run dev
```

The web dashboard will be available at `http://localhost:5173`

## Building

### Build the Backend

```bash
make build
```

Or manually:

```bash
go build -o bin/tracer ./cmd/main.go
```

### Build the Frontend

```bash
cd web
npm run build
```

Or use the Makefile:

```bash
make build-frontend
```

### Build Docker Images

```bash
# Build server image
docker build -t tracer:latest .

# Build web image
docker build -t tracer-web:latest ./web
```

## Code Generation

### Generate Protocol Buffer Code

Regenerate Go code from protobuf definitions:

```bash
make proto
```

Or manually:

```bash
mkdir -p gen/tracerv1
protoc --proto_path=proto \
    --go_out=gen --go_opt=paths=source_relative \
    --go-grpc_out=gen --go-grpc_opt=paths=source_relative \
    proto/common.proto proto/ingest.proto proto/query.proto
mv gen/*.pb.go gen/tracerv1/
```

### Generate ORM Models

Regenerate ORM models from database schema:

```bash
make orm
```

Or manually:

```bash
go run generate/main.go
```

### Regenerate Both

When modifying protobuf definitions or database models, regenerate both:

```bash
make proto && make orm
```

## Running Examples

### Basic Example

```bash
make run-example
```

Or run directly:

```bash
go run examples/basic/main.go
```

### Custom Example

Create your own example:

```go
package main

import (
    "log"
    "time"

    "github.com/MrSametBurgazoglu/tracer/client"
)

func main() {
    tracer, err := client.NewTracer(client.NewInternalConfig("my-service"))
    if err != nil {
        log.Fatal(err)
    }
    defer tracer.Close()

    span := tracer.StartDatabaseSpan("postgresql", "SELECT * FROM users")
    time.Sleep(10 * time.Millisecond)
    span.SetRowsAffected(42)
    span.Finish()

    time.Sleep(6 * time.Second)
    log.Println("Done!")
}
```

## Development Workflow

### 1. Create a Feature Branch

```bash
git checkout -b feature/your-feature-name
```

### 2. Make Your Changes

- Edit Go files in the `cmd/`, `internal/`, `client/`, or `pkg/` directories
- Edit frontend files in the `web/` directory
- Update protobuf files in `proto/` if needed
- Run `make proto && make orm` after schema changes

### 3. Test Your Changes

```bash
# Run Go tests
go test ./...

# Run frontend tests
cd web && npm test

# Run the example
make run-example

# Check the dashboard
open http://localhost:5173
```

### 4. Format Your Code

```bash
# Format Go code
gofmt -w .

# Format frontend code
cd web && npm run lint:fix
```

### 5. Commit Your Changes

```bash
git add .
git commit -m "feat: add your feature description"
```

### 6. Push to Your Fork

```bash
git push origin feature/your-feature-name
```

### 7. Create a Pull Request

1. Go to the Tracer repository on GitHub
2. Click "New Pull Request"
3. Select your feature branch
4. Add a description of your changes
5. Submit the pull request

## Code Style

### Go

Follow standard Go conventions:

- Use `gofmt` to format code
- Run `go vet ./...` before committing
- Use meaningful variable and function names
- Add comments for exported functions and types
- Handle errors properly

```bash
# Format code
gofmt -w .

# Lint code
go vet ./...

# Run static analysis
go install honnef.co/go/tools/cmd/staticcheck@latest
staticcheck ./...
```

### Frontend

Follow JavaScript/TypeScript best practices:

- Use `eslint` for linting
- Use `prettier` for formatting
- Follow React best practices
- Use TypeScript for type safety

```bash
# Lint code
cd web && npm run lint

# Format code
cd web && npm run format

# Type check
cd web && npm run type-check
```

## Directory Structure

```
tracer/
├── cmd/                 # Main application entry points
│   └── main.go         # Application startup
├── internal/           # Internal application code
│   ├── configs/       # Configuration loading
│   ├── handler/       # HTTP handlers
│   ├── service/       # Business logic
│   └── store/         # Data access layer
│       └── postgres/  # PostgreSQL implementation
├── client/            # Go client SDK
│   ├── tracer.go     # Main tracer client
│   ├── span.go       # Span implementation
│   ├── config.go     # Configuration
│   └── reporter.go   # Span reporting
├── pkg/               # Shared packages
│   ├── cache/        # In-memory cache
│   ├── convert/      # Type conversions
│   ├── middleware/   # HTTP middleware
│   └── paging/       # Pagination utilities
├── proto/             # Protocol buffer definitions
│   ├── common.proto
│   ├── ingest.proto
│   └── query.proto
├── gen/               # Generated code
│   └── tracerv1/     # Generated Go code
├── web/               # React web dashboard
│   ├── src/
│   │   ├── components/
│   │   ├── pages/
│   │   └── lib/
│   ├── package.json
│   └── vite.config.ts
├── models/            # Database models
├── db_models/         # Database model definitions
├── generate/          # Code generation scripts
├── examples/          # Example applications
├── docs/              # Documentation
├── Dockerfile         # Server Dockerfile
├── docker-compose.yml # Docker Compose configuration
├── Makefile           # Build targets
├── go.mod            # Go module definition
└── go.sum            # Go module checksums
```

## Debugging

### Debug the Server

Use Delve to debug the Go server:

```bash
# Install Delve
go install github.com/go-delve/delve/cmd/dlv@latest

# Debug the server
dlv debug ./cmd/main.go
```

Or use your IDE's debugger (VS Code, GoLand, etc.).

### Debug the Frontend

Use Chrome DevTools or React Developer Tools:

```bash
cd web
npm run dev
```

Open `http://localhost:5173` and use browser dev tools.

### Enable Debug Logging

Set the `LOG_LEVEL` environment variable:

```bash
LOG_LEVEL=debug go run ./cmd/main.go
```

## Common Tasks

### Add a New HTTP Endpoint

1. Add the handler in `internal/handler/`:

```go
func NewMyHandler(s service.Service) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        // Handler logic
    }
}
```

2. Register the route in `internal/handler/setup_endpoints.go`:

```go
mux.Handle("GET /api/my-endpoint", NewMyHandler(s))
```

3. Update the HTTP API documentation in `docs/api/http.md`

### Add a New gRPC RPC

1. Add the RPC definition in `proto/ingest.proto` or `proto/query.proto`:

```protobuf
service MyService {
  rpc MyRPC(MyRequest) returns (MyResponse);
}
```

2. Run `make proto` to regenerate code

3. Implement the RPC in the appropriate service

4. Update the gRPC API documentation in `docs/api/grpc.md`

### Add a New Span Type

1. Add the span type to the enum in `proto/common.proto`:

```protobuf
enum SpanType {
  // ... existing types
  SPAN_TYPE_MY_TYPE = 5;
}
```

2. Run `make proto` to regenerate code

3. Add a builder method in `client/tracer.go`:

```go
func (t *Tracer) StartMySpan(operation string) *Span {
    return t.newSpan(SpanTypeMyType, operation)
}
```

4. Update the client SDK documentation in `docs/client-sdk/spans.md`

### Update Database Schema

1. Modify the model definitions in `db_models/`

2. Run `make orm` to regenerate models

3. The migration will be applied automatically on next startup

4. Update the storage documentation in `docs/architecture/storage.md`

## Troubleshooting

### Go Build Errors

```bash
# Clear module cache
go clean -modcache

# Re-download dependencies
go mod download

# Verify dependencies
go mod verify
```

### Frontend Build Errors

```bash
# Clear node modules
cd web
rm -rf node_modules package-lock.json

# Re-install dependencies
npm install
```

### Database Connection Errors

```bash
# Check PostgreSQL is running
docker compose ps postgres

# Check PostgreSQL logs
docker compose logs postgres

# Test connection
docker compose exec postgres psql -U tracer -d tracer
```

### Port Already in Use

```bash
# Find process using the port
lsof -i :8080  # HTTP port
lsof -i :4317  # gRPC port
lsof -i :5173  # Web dashboard port

# Kill the process
kill -9 <PID>
```

### Docker Compose Issues

```bash
# Rebuild containers
docker compose up -d --build

# Remove all containers and volumes
docker compose down -v

# Recreate containers
docker compose up -d --force-recreate
```

## Getting Help

- Check the [documentation](https://github.com/MrSametBurgazoglu/tracer/tree/main/docs)
- Search existing [issues](https://github.com/MrSametBurgazoglu/tracer/issues)
- Join the [discussions](https://github.com/MrSametBurgazoglu/tracer/discussions)
- Create a new issue if you find a bug
