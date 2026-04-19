# Installation

This guide covers different ways to install and run Tracer.

## Prerequisites

Before installing Tracer, ensure you have:

- **Docker** 20.10+ and **Docker Compose** 2.0+ (for Docker deployment)
- **Go** 1.25+ (for building from source)
- **Node.js** 22+ (for building the web dashboard)
- **PostgreSQL** 14+ (if not using Docker)
- **git** (for cloning the repository)

## Installation Methods

### Method 1: Docker Compose (Recommended)

The easiest way to get started is using Docker Compose, which sets up all components automatically.

#### Step 1: Clone the Repository

```bash
git clone https://github.com/MrSametBurgazoglu/tracer.git
cd tracer
```

#### Step 2: Start All Services

```bash
docker compose up -d
```

This starts:
- PostgreSQL on port 5432
- Tracer Server (gRPC: 4317, HTTP: 8080)
- Web Dashboard on port 5173

#### Step 3: Verify Installation

Open your browser to `http://localhost:5173` to see the web dashboard.

#### Step 4: Stop Services

```bash
docker compose down
```

**Pros:**
- Zero configuration required
- All dependencies included
- Easy to start and stop
- Isolated environment

**Cons:**
- Requires Docker
- Not suitable for production without modifications

### Method 2: Binary Installation

If you prefer to run the server directly without Docker, you can build from source.

#### Step 1: Clone the Repository

```bash
git clone https://github.com/MrSametBurgazoglu/tracer.git
cd tracer
```

#### Step 2: Install Go

Ensure Go 1.25+ is installed:

```bash
go version
# Output: go version go1.25 linux/amd64
```

If not installed, download from [go.dev](https://go.dev/dl/).

#### Step 3: Build the Server

```bash
make build
```

Or manually:

```bash
go build -o bin/tracer ./cmd/main.go
```

This creates a binary at `bin/tracer`.

#### Step 4: Set Up PostgreSQL

Ensure PostgreSQL 14+ is installed and running.

Create a database:

```bash
createdb tracer
```

Or use psql:

```sql
CREATE DATABASE tracer;
```

#### Step 5: Configure Environment

Create a `.env` file:

```bash
cp .env.example .env
```

Edit `.env`:

```bash
SERVICE_NAME=tracer
POSTGRES_SERVER=localhost
POSTGRES_PORT=5432
POSTGRES_USER=your_postgres_user
POSTGRES_PASSWORD=your_postgres_password
POSTGRES_DB=tracer
GRPC_PORT=4317
HTTP_PORT=:8080
```

#### Step 6: Run the Server

```bash
./bin/tracer
```

Or using the Makefile:

```bash
make run-server
```

**Pros:**
- Direct control over the server
- No Docker overhead
- Easier to debug

**Cons:**
- Manual database setup required
- Need to manage dependencies

### Method 3: From Source

For development or customization, build and run from source.

#### Step 1: Clone the Repository

```bash
git clone https://github.com/MrSametBurgazoglu/tracer.git
cd tracer
```

#### Step 2: Install Dependencies

```bash
# Go dependencies
go mod download

# Frontend dependencies (optional, for web dashboard)
cd web
npm install
cd ..
```

#### Step 3: Build Components

```bash
# Build server
make build

# Build frontend (optional)
make build-frontend
```

#### Step 4: Run Components

```bash
# Start PostgreSQL (using Docker)
docker compose up -d postgres

# Start server
make run-server

# Start web dashboard (in another terminal)
cd web
npm run dev
```

**Pros:**
- Full control over all components
- Easy to modify and debug
- Latest changes from repository

**Cons:**
- More complex setup
- Requires multiple dependencies

### Method 4: Kubernetes Production

For production deployment, use Kubernetes manifests.

#### Step 1: Clone the Repository

```bash
git clone https://github.com/MrSametBurgazoglu/tracer.git
cd tracer
```

#### Step 2: Build Docker Images

```bash
docker build -t tracer:latest .
docker build -t tracer-web:latest ./web
```

Push to your registry:

```bash
docker tag tracer:latest your-registry/tracer:latest
docker tag tracer-web:latest your-registry/tracer-web:latest
docker push your-registry/tracer:latest
docker push your-registry/tracer-web:latest
```

#### Step 3: Deploy to Kubernetes

```bash
kubectl apply -f k8s/namespace.yaml
kubectl apply -f k8s/configmap.yaml
kubectl apply -f k8s/secret.yaml
kubectl apply -f k8s/postgres.yaml
kubectl apply -f k8s/server.yaml
kubectl apply -f k8s/web.yaml
kubectl apply -f k8s/ingress.yaml
```

#### Step 4: Verify Deployment

```bash
kubectl get pods -n tracing
kubectl get svc -n tracing
```

**Pros:**
- Production-ready
- Scalable
- High availability

**Cons:**
- Complex setup
- Requires Kubernetes cluster

See [Production Deployment](../deployment/production.md) for details.

## Verifying Installation

### Check Server Health

```bash
curl http://localhost:8080/health
```

Expected response:

```json
{
  "status": "ok"
}
```

### Check gRPC Service

Use grpcurl to test the gRPC service:

```bash
# Install grpcurl
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest

# List services
grpcurl -plaintext localhost:4317 list

# Describe service
grpcurl -plaintext localhost:4311 describe tracer.v1.IngestService
```

### Check Web Dashboard

Open your browser to `http://localhost:5173` and verify the dashboard loads.

### Run Example Application

```bash
make run-example
```

Or run directly:

```bash
go run examples/basic/main.go
```

Then check the web dashboard to see the traces.

## Upgrading

### Docker Compose

```bash
# Pull latest changes
git pull origin main

# Rebuild and restart
docker compose up -d --build
```

### Binary Installation

```bash
# Pull latest changes
git pull origin main

# Rebuild
make build

# Restart server
./bin/tracer
```

### From Source

```bash
# Pull latest changes
git pull origin main

# Update dependencies
go mod download
cd web && npm install && cd ..

# Rebuild
make build
make build-frontend
```

### Kubernetes

```bash
# Pull latest changes
git pull origin main

# Build and push new images
docker build -t your-registry/tracer:latest .
docker build -t your-registry/tracer-web:latest ./web
docker push your-registry/tracer:latest
docker push your-registry/tracer-web:latest

# Update deployment
kubectl rollout restart deployment/tracer-server -n tracing
kubectl rollout restart deployment/tracer-web -n tracing
```

## Uninstallation

### Docker Compose

```bash
# Stop and remove containers
docker compose down

# Remove volumes (deletes data)
docker compose down -v

# Remove images
docker rmi tracer tracer-web postgres:18-alpine
```

### Binary Installation

```bash
# Stop the server
pkill tracer

# Remove binary
rm bin/tracer

# Optionally remove database
dropdb tracer
```

### From Source

```bash
# Remove build artifacts
make clean
rm -rf bin/

# Remove repository
cd ..
rm -rf tracer
```

### Kubernetes

```bash
# Remove all resources
kubectl delete -f k8s/

# Remove namespace
kubectl delete namespace tracing
```

## Troubleshooting

### Port Already in Use

If you see "port already in use" errors:

```bash
# Find process using the port
lsof -i :8080  # HTTP
lsof -i :4317  # gRPC
lsof -i :5173  # Web dashboard

# Kill the process
kill -9 <PID>
```

Or change the port in `.env`:

```bash
HTTP_PORT=:9080
GRPC_PORT=5317
```

### Database Connection Errors

If the server can't connect to PostgreSQL:

```bash
# Check PostgreSQL is running
docker compose ps postgres

# Check PostgreSQL logs
docker compose logs postgres

# Test connection
docker compose exec postgres psql -U tracer -d tracer
```

### Docker Build Failures

If Docker build fails:

```bash
# Clear Docker cache
docker system prune -a

# Rebuild without cache
docker compose build --no-cache
```

### Missing Dependencies

If you see "module not found" errors:

```bash
# Go dependencies
go mod download
go mod tidy

# Frontend dependencies
cd web
rm -rf node_modules package-lock.json
npm install
```

### Permission Denied

If you get permission errors:

```bash
# Linux/Mac
chmod +x bin/tracer

# Or run with sudo (not recommended)
sudo ./bin/tracer
```

## Next Steps

After installation:

1. Read the [Quick Start](quick-start.md) guide
2. Learn about [Configuration](configuration.md)
3. Explore the [Client SDK](../client-sdk/getting-started.md)
4. Check the [API Reference](../api/grpc.md)
5. Review the [Architecture](../architecture/overview.md)
