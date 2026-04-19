# Docker Deployment

Tracer provides Docker and Docker Compose configurations for easy deployment and development. This guide covers running Tracer with Docker.

## Prerequisites

- Docker 20.10+
- Docker Compose 2.0+

## Quick Start

### Using Docker Compose (Recommended)

The fastest way to get started is using Docker Compose:

```bash
# Clone the repository
git clone https://github.com/MrSametBurgazoglu/tracer.git
cd tracer

# Start all services
docker compose up -d

# View logs
docker compose logs -f

# Stop all services
docker compose down
```

This starts:

- **PostgreSQL** on port 5432
- **Tracer Server** (gRPC: 4317, HTTP: 8080)
- **Web Dashboard** on port 5173

### Access the Dashboard

Open your browser to:

```
http://localhost:5173
```

## Docker Compose Configuration

The `docker-compose.yml` file defines three services:

### PostgreSQL

```yaml
postgres:
  image: postgres:18-alpine
  environment:
    POSTGRES_USER: tracer
    POSTGRES_PASSWORD: tracer
    POSTGRES_DB: tracer
  ports:
    - "5432:5432"
  volumes:
    - pgdata:/var/lib/postgresql/data
  healthcheck:
    test: ["CMD-SHELL", "pg_isready -U tracer"]
    interval: 2s
    timeout: 5s
    retries: 10
```

**Configuration:**

| Environment Variable | Default | Description |
|---------------------|---------|-------------|
| `POSTGRES_USER` | `tracer` | PostgreSQL user |
| `POSTGRES_PASSWORD` | `tracer` | PostgreSQL password |
| `POSTGRES_DB` | `tracer` | Database name |

**Volumes:**

- `pgdata` — Persistent data storage

### Tracer Server

```yaml
server:
  build:
    context: .
    dockerfile: Dockerfile
  ports:
    - "8080:8080"
    - "4317:4317"
  environment:
    SERVICE_NAME: tracer
    POSTGRES_SERVER: postgres
    POSTGRES_PORT: "5432"
    POSTGRES_USER: tracer
    POSTGRES_PASSWORD: tracer
    POSTGRES_DB: tracer
    GRPC_PORT: "4317"
    HTTP_PORT: ":8080"
  depends_on:
    postgres:
      condition: service_healthy
```

**Configuration:**

| Environment Variable | Default | Description |
|---------------------|---------|-------------|
| `SERVICE_NAME` | `tracer` | Service identifier |
| `POSTGRES_SERVER` | `postgres` | PostgreSQL host |
| `POSTGRES_PORT` | `5432` | PostgreSQL port |
| `POSTGRES_USER` | `tracer` | PostgreSQL user |
| `POSTGRES_PASSWORD` | `tracer` | PostgreSQL password |
| `POSTGRES_DB` | `tracer` | Database name |
| `GRPC_PORT` | `4317` | gRPC port |
| `HTTP_PORT` | `:8080` | HTTP port |

### Web Dashboard

```yaml
web:
  build:
    context: ./web
    dockerfile: Dockerfile
  ports:
    - "5173:80"
  environment:
    VITE_API_URL: http://localhost:8080
  depends_on:
    - server
```

**Configuration:**

| Environment Variable | Default | Description |
|---------------------|---------|-------------|
| `VITE_API_URL` | `http://localhost:8080` | Tracer server API URL |

## Customizing Docker Compose

### Change Ports

Edit `docker-compose.yml` to expose different ports:

```yaml
server:
  ports:
    - "9080:8080"   # HTTP on port 9080
    - "5317:4317"   # gRPC on port 5317

web:
  ports:
    - "3000:80"     # Web UI on port 3000
```

### Use External PostgreSQL

Configure the server to use an external PostgreSQL instance:

```yaml
server:
  environment:
    POSTGRES_SERVER: external-postgres.example.com
    POSTGRES_PORT: "5432"
    POSTGRES_USER: myuser
    POSTGRES_PASSWORD: mypassword
    POSTGRES_DB: mydb
```

Remove the PostgreSQL service from `docker-compose.yml`.

### Add Environment Variables

Create a `.env` file:

```bash
# .env
POSTGRES_PASSWORD=mysecretpassword
GRPC_PORT=5317
HTTP_PORT=:9080
```

Update `docker-compose.yml`:

```yaml
server:
  environment:
    POSTGRES_PASSWORD: ${POSTGRES_PASSWORD}
    GRPC_PORT: ${GRPC_PORT}
    HTTP_PORT: ${HTTP_PORT}
```

### Add Resource Limits

Add resource constraints:

```yaml
server:
  deploy:
    resources:
      limits:
        cpus: '2'
        memory: 2G
      reservations:
        cpus: '1'
        memory: 1G

postgres:
  deploy:
    resources:
      limits:
        cpus: '2'
        memory: 4G
      reservations:
        cpus: '1'
        memory: 2G
```

## Building Images

### Build Server Image

```bash
docker build -t tracer:latest .
```

The `Dockerfile` uses a multi-stage build:

```dockerfile
# Build stage
FROM golang:1.25 AS builder
WORKDIR /app
COPY go.* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o tracer ./cmd

# Runtime stage
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/tracer .
EXPOSE 8080 4317
CMD ["./tracer"]
```

### Build Web Image

```bash
cd web
docker build -t tracer-web:latest .
```

The web `Dockerfile` uses a multi-stage build:

```dockerfile
# Build stage
FROM node:22 AS builder
WORKDIR /app
COPY package*.json ./
RUN npm install
COPY . .
RUN npm run build

# Runtime stage
FROM nginx:alpine
COPY --from=builder /app/dist /usr/share/nginx/html
COPY nginx.conf /etc/nginx/nginx.conf
EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
```

## Running Individual Services

### PostgreSQL Only

```bash
docker compose up -d postgres
```

### Server Only (requires external PostgreSQL)

```bash
docker compose up -d server
```

### Web Dashboard Only (requires running server)

```bash
docker compose up -d web
```

## Docker Compose Commands

### Start Services

```bash
# Start all services in background
docker compose up -d

# Start with logs
docker compose up

# Start specific service
docker compose up -d postgres
```

### Stop Services

```bash
# Stop all services
docker compose down

# Stop and remove volumes
docker compose down -v

# Stop specific service
docker compose stop server
```

### View Logs

```bash
# Follow all logs
docker compose logs -f

# Follow specific service logs
docker compose logs -f server

# View last 100 lines
docker compose logs --tail=100

# View logs since specific time
docker compose logs --since 2026-04-19T10:00:00
```

### Restart Services

```bash
# Restart all services
docker compose restart

# Restart specific service
docker compose restart server
```

### Update Services

```bash
# Rebuild and restart
docker compose up -d --build

# Pull latest images and restart
docker compose pull
docker compose up -d
```

### Execute Commands

```bash
# Execute command in container
docker compose exec server sh

# Run database query
docker compose exec postgres psql -U tracer -d tracer -c "SELECT COUNT(*) FROM spans;"

# View container environment
docker compose exec server env
```

## Docker Network

Services communicate via a Docker network:

```bash
# List networks
docker network ls

# Inspect network
docker network inspect tracer_default

# Connect external container
docker network connect tracer_default my-container
```

## Docker Volumes

PostgreSQL data is persisted in a Docker volume:

```bash
# List volumes
docker volume ls

# Inspect volume
docker volume inspect tracer_pgdata

# Backup volume
docker run --rm -v tracer_pgdata:/data -v $(pwd):/backup \
  alpine tar czf /backup/pgdata-backup.tar.gz /data

# Restore volume
docker run --rm -v tracer_pgdata:/data -v $(pwd):/backup \
  alpine tar xzf /backup/pgdata-backup.tar.gz -C /
```

## Troubleshooting

### Container Won't Start

Check logs:

```bash
docker compose logs server
```

Common issues:

- **Port already in use**: Change port mappings in `docker-compose.yml`
- **Database connection error**: Ensure PostgreSQL is healthy
- **Environment variables missing**: Check `.env` file or `docker-compose.yml`

### Database Connection Issues

Test PostgreSQL connection:

```bash
docker compose exec postgres psql -U tracer -d tracer
```

Check PostgreSQL health:

```bash
docker compose ps postgres
```

### Web Dashboard Can't Connect to API

Check API URL:

```bash
docker compose exec web env | grep VITE_API_URL
```

Ensure the web container can reach the server:

```bash
docker compose exec web wget -O- http://server:8080/health
```

### High Memory Usage

Check container resource usage:

```bash
docker stats
```

Add resource limits to `docker-compose.yml`:

```yaml
deploy:
  resources:
    limits:
      memory: 2G
```

### Data Not Persisting

Check volume status:

```bash
docker volume ls
docker volume inspect tracer_pgdata
```

Ensure volumes are not removed:

```bash
# Don't use -v flag
docker compose down  # Preserves volumes
docker compose down -v  # Removes volumes
```

## Production Considerations

For production deployment, consider:

1. **Use external PostgreSQL** for better scalability and backup options
2. **Configure resource limits** to prevent resource exhaustion
3. **Use environment variables** for sensitive configuration
4. **Set up log aggregation** (e.g., ELK, CloudWatch)
5. **Enable health checks** and monitoring
6. **Use secrets management** for API keys and passwords
7. **Configure backups** for PostgreSQL data
8. **Use a reverse proxy** (nginx, traefik) for SSL termination
9. **Set up high availability** with multiple instances

See [Production Deployment](production.md) for more details.
