# Production Deployment

This guide covers deploying Tracer in a production environment with considerations for scalability, reliability, and security.

## Architecture Overview

```mermaid
graph TB
    subgraph "Load Balancer"
        LB[Nginx/Traefik]
    end

    subgraph "Web Layer"
        WEB1[Web Dashboard 1]
        WEB2[Web Dashboard 2]
    end

    subgraph "API Layer"
        API1[Tracer Server 1]
        API2[Tracer Server 2]
        API3[Tracer Server 3]
    end

    subgraph "Database Layer"
        PG[(PostgreSQL Primary)]
        REPLICA1[(PostgreSQL Replica 1)]
        REPLICA2[(PostgreSQL Replica 2)]
    end

    subgraph "Infrastructure"
        PROM[Prometheus]
        GRAF[Grafana]
        ALERT[Alertmanager]
    end

    Client[Client SDKs] --> LB
    LB --> WEB1
    LB --> WEB2
    WEB1 --> API1
    WEB2 --> API2
    API1 --> PG
    API2 --> PG
    API3 --> PG
    PG --> REPLICA1
    PG --> REPLICA2
    API1 --> PROM
    API2 --> PROM
    API3 --> PROM
    PROM --> GRAF
    PROM --> ALERT
```

## Prerequisites

- Kubernetes 1.25+ (or equivalent container orchestration)
- PostgreSQL 14+ with replication
- Load balancer (nginx, traefik, AWS ALB, etc.)
- SSL/TLS certificates
- Monitoring stack (Prometheus, Grafana)
- Log aggregation (ELK, CloudWatch, Loki)

## Deployment Strategies

### Kubernetes Deployment

#### Namespace

Create a dedicated namespace:

```yaml
# namespace.yaml
apiVersion: v1
kind: Namespace
metadata:
  name: tracing
```

Apply:

```bash
kubectl apply -f namespace.yaml
```

#### ConfigMap

Create a ConfigMap for configuration:

```yaml
# configmap.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: tracer-config
  namespace: tracing
data:
  SERVICE_NAME: "tracer"
  POSTGRES_SERVER: "postgres-service.tracing.svc.cluster.local"
  POSTGRES_PORT: "5432"
  POSTGRES_DB: "tracer"
  GRPC_PORT: "4317"
  HTTP_PORT: ":8080"
```

#### Secret

Create a Secret for sensitive data:

```yaml
# secret.yaml
apiVersion: v1
kind: Secret
metadata:
  name: tracer-secrets
  namespace: tracing
type: Opaque
stringData:
  POSTGRES_USER: "tracer"
  POSTGRES_PASSWORD: "your-secure-password"
  API_KEY: "your-api-key"
```

Generate secure secrets:

```bash
kubectl create secret generic tracer-secrets \
  --from-literal=POSTGRES_PASSWORD=$(openssl rand -base64 32) \
  --from-literal=API_KEY=$(openssl rand -hex 16) \
  -n tracing
```

#### PostgreSQL Deployment

Use a managed PostgreSQL service or deploy with replication:

```yaml
# postgres-statefulset.yaml
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: postgres
  namespace: tracing
spec:
  serviceName: postgres-service
  replicas: 3
  selector:
    matchLabels:
      app: postgres
  template:
    metadata:
      labels:
        app: postgres
    spec:
      containers:
      - name: postgres
        image: postgres:18-alpine
        env:
        - name: POSTGRES_USER
          valueFrom:
            secretKeyRef:
              name: tracer-secrets
              key: POSTGRES_USER
        - name: POSTGRES_PASSWORD
          valueFrom:
            secretKeyRef:
              name: tracer-secrets
              key: POSTGRES_PASSWORD
        - name: POSTGRES_DB
          valueFrom:
            configMapKeyRef:
              name: tracer-config
              key: POSTGRES_DB
        - name: PGDATA
          value: /var/lib/postgresql/data/pgdata
        ports:
        - containerPort: 5432
        volumeMounts:
        - name: postgres-data
          mountPath: /var/lib/postgresql/data
        resources:
          requests:
            memory: "2Gi"
            cpu: "1000m"
          limits:
            memory: "4Gi"
            cpu: "2000m"
        livenessProbe:
          exec:
            command:
            - pg_isready
            - -U
            - $(POSTGRES_USER)
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          exec:
            command:
            - pg_isready
            - -U
            - $(POSTGRES_USER)
          initialDelaySeconds: 5
          periodSeconds: 5
  volumeClaimTemplates:
  - metadata:
      name: postgres-data
    spec:
      accessModes: [ "ReadWriteOnce" ]
      resources:
        requests:
          storage: 100Gi
```

#### Service

```yaml
# postgres-service.yaml
apiVersion: v1
kind: Service
metadata:
  name: postgres-service
  namespace: tracing
spec:
  selector:
    app: postgres
  ports:
  - port: 5432
    targetPort: 5432
  clusterIP: None
```

#### Tracer Server Deployment

```yaml
# server-deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: tracer-server
  namespace: tracing
spec:
  replicas: 3
  selector:
    matchLabels:
      app: tracer-server
  template:
    metadata:
      labels:
        app: tracer-server
    spec:
      containers:
      - name: tracer-server
        image: tracer:latest
        imagePullPolicy: Always
        env:
        - name: SERVICE_NAME
          valueFrom:
            configMapKeyRef:
              name: tracer-config
              key: SERVICE_NAME
        - name: POSTGRES_SERVER
          valueFrom:
            configMapKeyRef:
              name: tracer-config
              key: POSTGRES_SERVER
        - name: POSTGRES_PORT
          valueFrom:
            configMapKeyRef:
              name: tracer-config
              key: POSTGRES_PORT
        - name: POSTGRES_USER
          valueFrom:
            secretKeyRef:
              name: tracer-secrets
              key: POSTGRES_USER
        - name: POSTGRES_PASSWORD
          valueFrom:
            secretKeyRef:
              name: tracer-secrets
              key: POSTGRES_PASSWORD
        - name: POSTGRES_DB
          valueFrom:
            configMapKeyRef:
              name: tracer-config
              key: POSTGRES_DB
        - name: GRPC_PORT
          valueFrom:
            configMapKeyRef:
              name: tracer-config
              key: GRPC_PORT
        - name: HTTP_PORT
          valueFrom:
            configMapKeyRef:
              name: tracer-config
              key: HTTP_PORT
        - name: API_KEY
          valueFrom:
            secretKeyRef:
              name: tracer-secrets
              key: API_KEY
        ports:
        - containerPort: 8080
          name: http
        - containerPort: 4317
          name: grpc
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 10
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
        resources:
          requests:
            memory: "1Gi"
            cpu: "500m"
          limits:
            memory: "2Gi"
            cpu: "1000m"
```

#### Server Service

```yaml
# server-service.yaml
apiVersion: v1
kind: Service
metadata:
  name: tracer-server
  namespace: tracing
spec:
  selector:
    app: tracer-server
  ports:
  - name: http
    port: 8080
    targetPort: 8080
  - name: grpc
    port: 4317
    targetPort: 4317
  type: ClusterIP
```

#### Web Dashboard Deployment

```yaml
# web-deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: tracer-web
  namespace: tracing
spec:
  replicas: 2
  selector:
    matchLabels:
      app: tracer-web
  template:
    metadata:
      labels:
        app: tracer-web
    spec:
      containers:
      - name: tracer-web
        image: tracer-web:latest
        imagePullPolicy: Always
        env:
        - name: VITE_API_URL
          value: "https://tracer.example.com/api"
        ports:
        - containerPort: 80
        livenessProbe:
          httpGet:
            path: /
            port: 80
          initialDelaySeconds: 10
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /
            port: 80
          initialDelaySeconds: 5
          periodSeconds: 5
        resources:
          requests:
            memory: "128Mi"
            cpu: "100m"
          limits:
            memory: "256Mi"
            cpu: "200m"
```

#### Ingress

```yaml
# ingress.yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: tracer-ingress
  namespace: tracing
  annotations:
    cert-manager.io/cluster-issuer: "letsencrypt-prod"
    nginx.ingress.kubernetes.io/ssl-redirect: "true"
spec:
  ingressClassName: nginx
  tls:
  - hosts:
    - tracer.example.com
    secretName: tracer-tls
  rules:
  - host: tracer.example.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: tracer-web
            port:
              number: 80
      - path: /api
        pathType: Prefix
        backend:
          service:
            name: tracer-server
            port:
              number: 8080
```

### Deploy

```bash
# Apply all manifests
kubectl apply -f namespace.yaml
kubectl apply -f configmap.yaml
kubectl apply -f secret.yaml
kubectl apply -f postgres-statefulset.yaml
kubectl apply -f postgres-service.yaml
kubectl apply -f server-deployment.yaml
kubectl apply -f server-service.yaml
kubectl apply -f web-deployment.yaml
kubectl apply -f ingress.yaml

# Check status
kubectl get all -n tracing
```

## Scaling

### Horizontal Pod Autoscaling

Configure HPA for the Tracer server:

```yaml
# hpa.yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: tracer-server-hpa
  namespace: tracing
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: tracer-server
  minReplicas: 3
  maxReplicas: 10
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
  - type: Resource
    resource:
      name: memory
      target:
        type: Utilization
        averageUtilization: 80
```

### Vertical Pod Autoscaling

Configure VPA for resource optimization:

```yaml
# vpa.yaml
apiVersion: autoscaling.k8s.io/v1
kind: VerticalPodAutoscaler
metadata:
  name: tracer-server-vpa
  namespace: tracing
spec:
  targetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: tracer-server
  updatePolicy:
    updateMode: "Auto"
  resourcePolicy:
    containerPolicies:
    - containerName: tracer-server
      minAllowed:
        cpu: "500m"
        memory: "1Gi"
      maxAllowed:
        cpu: "2000m"
        memory: "4Gi"
```

## Monitoring

### Prometheus Metrics

Tracer exposes metrics on the `/metrics` endpoint. Configure Prometheus to scrape:

```yaml
# prometheus-scrape-config.yaml
- job_name: 'tracer'
  kubernetes_sd_configs:
  - role: pod
    namespaces:
      names:
      - tracing
  relabel_configs:
  - source_labels: [__meta_kubernetes_pod_label_app]
    regex: tracer-server
    action: keep
  - source_labels: [__meta_kubernetes_pod_ip]
    target_label: __address__
    replacement: $1:8080
  - source_labels: [__meta_kubernetes_pod_name]
    target_label: pod
```

### Grafana Dashboards

Import a Grafana dashboard for Tracer:

1. Go to Grafana → Dashboards → Import
2. Upload the dashboard JSON
3. Select the Prometheus datasource

Key metrics to monitor:

- `tracer_spans_ingested_total` — Total spans ingested
- `tracer_spans_ingested_duration_seconds` — Span ingestion latency
- `tracer_cache_hits_total` — Cache hit count
- `tracer_cache_misses_total` — Cache miss count
- `tracer_database_query_duration_seconds` — Database query latency
- `go_goroutines` — Active goroutines
- `go_memstats_heap_alloc_bytes` — Heap memory allocation

### Alerting

Configure alerts in Prometheus:

```yaml
# alerts.yaml
groups:
- name: tracer
  rules:
  - alert: HighSpanIngestionLatency
    expr: histogram_quantile(0.99, rate(tracer_spans_ingested_duration_seconds_bucket[5m])) > 1
    for: 5m
    labels:
      severity: warning
    annotations:
      summary: "High span ingestion latency"
      description: "99th percentile latency is {{ $value }}s"

  - alert: HighCacheMissRate
    expr: rate(tracer_cache_misses_total[5m]) / rate(tracer_cache_hits_total[5m]) > 0.5
    for: 5m
    labels:
      severity: warning
    annotations:
      summary: "High cache miss rate"
      description: "Cache miss rate is {{ $value }}"

  - alert: HighDatabaseQueryLatency
    expr: histogram_quantile(0.99, rate(tracer_database_query_duration_seconds_bucket[5m])) > 5
    for: 5m
    labels:
      severity: critical
    annotations:
      summary: "High database query latency"
      description: "99th percentile query latency is {{ $value }}s"
```

## Security

### Network Policies

Restrict network access:

```yaml
# network-policy.yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: tracer-network-policy
  namespace: tracing
spec:
  podSelector:
    matchLabels:
      app: tracer-server
  policyTypes:
  - Ingress
  - Egress
  ingress:
  - from:
    - namespaceSelector:
        matchLabels:
          name: tracing
    ports:
    - protocol: TCP
      port: 8080
    - protocol: TCP
      port: 4317
  egress:
  - to:
    - podSelector:
        matchLabels:
          app: postgres
    ports:
    - protocol: TCP
      port: 5432
```

### Secrets Management

Use a secrets manager:

```yaml
# Using External Secrets Operator
apiVersion: external-secrets.io/v1beta1
kind: ExternalSecret
metadata:
  name: tracer-secrets
  namespace: tracing
spec:
  refreshInterval: 1h
  secretStoreRef:
    name: aws-secrets-manager
    kind: SecretStore
  target:
    name: tracer-secrets
    creationPolicy: Owner
  data:
  - secretKey: POSTGRES_PASSWORD
    remoteRef:
      key: tracer/postgres-password
  - secretKey: API_KEY
    remoteRef:
      key: tracer/api-key
```

### RBAC

Configure role-based access control:

```yaml
# rbac.yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: tracer-reader
  namespace: tracing
rules:
- apiGroups: [""]
  resources: ["pods", "services"]
  verbs: ["get", "list", "watch"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: tracer-reader-binding
  namespace: tracing
subjects:
- kind: ServiceAccount
  name: tracer-sa
  namespace: tracing
roleRef:
  kind: Role
  name: tracer-reader
  apiGroup: rbac.authorization.k8s.io
```

## Backup and Recovery

### PostgreSQL Backups

Configure automated backups:

```bash
# Backup script
kubectl exec -n tracing postgres-0 -- pg_dump -U tracer tracer > backup.sql

# Restore
cat backup.sql | kubectl exec -i -n tracing postgres-0 -- psql -U tracer tracer
```

### Volume Snapshots

Use Kubernetes volume snapshots:

```yaml
# volumesnapshot.yaml
apiVersion: snapshot.storage.k8s.io/v1
kind: VolumeSnapshot
metadata:
  name: postgres-snapshot
  namespace: tracing
spec:
  volumeSnapshotClassName: csi-hostpath-snapclass
  source:
    persistentVolumeClaimName: postgres-data-postgres-0
```

### Disaster Recovery

1. **Regular Backups** — Schedule daily backups
2. **Point-in-Time Recovery** — Configure WAL archiving
3. **Multi-Region Deployment** — Deploy across multiple regions
4. **Failover Testing** — Regularly test failover procedures

## Performance Optimization

### Database Optimization

- Create appropriate indexes
- Partition tables by time
- Use connection pooling
- Tune PostgreSQL configuration

### Caching

- Increase cache size for high-traffic deployments
- Consider using Redis for distributed caching
- Configure cache TTL based on data freshness requirements

### Load Balancing

- Use a load balancer for the web dashboard
- Configure gRPC load balancing for client SDKs
- Use session affinity if needed

## Troubleshooting

### Common Issues

#### High Memory Usage

```bash
# Check pod resource usage
kubectl top pods -n tracing

# Check container logs
kubectl logs -n tracing deployment/tracer-server

# Check memory usage in containers
kubectl exec -n tracing deployment/tracer-server -- ps aux
```

#### Database Connection Issues

```bash
# Test database connection
kubectl exec -n tracing deployment/tracer-server -- pg_isready -h postgres-service.tracing.svc.cluster.local

# Check database logs
kubectl logs -n tracing statefulset/postgres

# Check connection pool
kubectl exec -n tracing deployment/tracer-server -- env | grep POSTGRES
```

#### Slow Queries

```bash
# Enable query logging
kubectl exec -n tracing statefulset/postgres-0 -- psql -U tracer -c "ALTER SYSTEM SET log_min_duration_statement = 1000;"
kubectl exec -n tracing statefulset/postgres-0 -- psql -U tracer -c "SELECT pg_reload_conf();"

# Check slow query log
kubectl logs -n tracing statefulset/postgres | grep "duration:"
```

### Debug Mode

Enable debug logging:

```yaml
env:
- name: LOG_LEVEL
  value: "debug"
```

## Cost Optimization

1. **Right-Size Resources** — Use VPA to optimize resource allocation
2. **Use Spot Instances** — For non-critical workloads
3. **Implement Data Retention** — Delete old traces automatically
4. **Compress Old Data** — Archive old traces to cold storage
5. **Use Auto-scaling** — Scale down during low-traffic periods
