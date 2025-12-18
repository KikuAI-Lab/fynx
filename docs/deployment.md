# Deployment

## Docker

### Build Image

```bash
docker build -t fynx-server:latest .
```

### Run Container

```bash
docker run -d \
  --name fynx \
  -p 8080:8080 \
  -v $(pwd)/packs:/packs:ro \
  -v $(pwd)/keys:/keys:ro \
  -e FYNX_PACKS_DIR=/packs \
  -e FYNX_PUBLIC_KEY=/keys/fynx.pub \
  -e FYNX_AUTH_TOKENS="${API_TOKENS}" \
  fynx-server:latest
```

### Docker Compose

```yaml
version: '3.8'

services:
  fynx:
    image: fynx-server:latest
    ports:
      - "8080:8080"
    environment:
      - FYNX_PACKS_DIR=/packs
      - FYNX_PUBLIC_KEY=/keys/fynx.pub
      - FYNX_AUTH_REQUIRED=true
      - FYNX_AUTH_TOKENS=${API_TOKENS}
      - FYNX_METRICS_ENABLED=true
    volumes:
      - ./packs:/packs:ro
      - ./keys:/keys:ro
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "wget", "-q", "--spider", "http://localhost:8080/healthz"]
      interval: 10s
      timeout: 5s
      retries: 3
    deploy:
      resources:
        limits:
          memory: 256M
          cpus: '0.5'
        reservations:
          memory: 128M
          cpus: '0.25'

  prometheus:
    image: prom/prometheus:latest
    ports:
      - "9090:9090"
    volumes:
      - ./prometheus.yml:/etc/prometheus/prometheus.yml
    command:
      - '--config.file=/etc/prometheus/prometheus.yml'
```

## Kubernetes

### Deployment

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: fynx
  labels:
    app: fynx
spec:
  replicas: 3
  selector:
    matchLabels:
      app: fynx
  template:
    metadata:
      labels:
        app: fynx
      annotations:
        prometheus.io/scrape: "true"
        prometheus.io/port: "8080"
        prometheus.io/path: "/metrics"
    spec:
      containers:
        - name: fynx
          image: fynx-server:latest
          ports:
            - containerPort: 8080
              name: http
          env:
            - name: FYNX_PACKS_DIR
              value: /packs
            - name: FYNX_PUBLIC_KEY
              value: /keys/fynx.pub
            - name: FYNX_AUTH_TOKENS
              valueFrom:
                secretKeyRef:
                  name: fynx-secrets
                  key: api-tokens
          volumeMounts:
            - name: packs
              mountPath: /packs
              readOnly: true
            - name: keys
              mountPath: /keys
              readOnly: true
          resources:
            requests:
              memory: "128Mi"
              cpu: "100m"
            limits:
              memory: "256Mi"
              cpu: "500m"
          livenessProbe:
            httpGet:
              path: /healthz
              port: 8080
            initialDelaySeconds: 5
            periodSeconds: 10
          readinessProbe:
            httpGet:
              path: /readyz
              port: 8080
            initialDelaySeconds: 5
            periodSeconds: 5
      volumes:
        - name: packs
          configMap:
            name: fynx-packs
        - name: keys
          secret:
            secretName: fynx-keys
```

### Service

```yaml
apiVersion: v1
kind: Service
metadata:
  name: fynx
  labels:
    app: fynx
spec:
  type: ClusterIP
  ports:
    - port: 80
      targetPort: 8080
      protocol: TCP
      name: http
  selector:
    app: fynx
```

### Ingress

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: fynx
  annotations:
    kubernetes.io/ingress.class: nginx
    cert-manager.io/cluster-issuer: letsencrypt-prod
spec:
  tls:
    - hosts:
        - api.fynx.example.com
      secretName: fynx-tls
  rules:
    - host: api.fynx.example.com
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: fynx
                port:
                  number: 80
```

### HorizontalPodAutoscaler

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: fynx
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: fynx
  minReplicas: 2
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

### Secrets

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: fynx-secrets
type: Opaque
stringData:
  api-tokens: "token1,token2,token3"
---
apiVersion: v1
kind: Secret
metadata:
  name: fynx-keys
type: Opaque
data:
  fynx.pub: <base64-encoded-public-key>
```

## AWS

### ECS Task Definition

```json
{
  "family": "fynx",
  "containerDefinitions": [
    {
      "name": "fynx",
      "image": "your-ecr-repo/fynx-server:latest",
      "portMappings": [
        {
          "containerPort": 8080,
          "protocol": "tcp"
        }
      ],
      "environment": [
        {"name": "FYNX_PACKS_DIR", "value": "/packs"},
        {"name": "FYNX_METRICS_ENABLED", "value": "true"}
      ],
      "secrets": [
        {
          "name": "FYNX_AUTH_TOKENS",
          "valueFrom": "arn:aws:secretsmanager:region:account:secret:fynx/api-tokens"
        }
      ],
      "healthCheck": {
        "command": ["CMD-SHELL", "wget -q --spider http://localhost:8080/healthz || exit 1"],
        "interval": 10,
        "timeout": 5,
        "retries": 3
      },
      "logConfiguration": {
        "logDriver": "awslogs",
        "options": {
          "awslogs-group": "/ecs/fynx",
          "awslogs-region": "us-east-1",
          "awslogs-stream-prefix": "fynx"
        }
      }
    }
  ],
  "cpu": "256",
  "memory": "512"
}
```

### Lambda (Coming Soon)

Fynx can run as an AWS Lambda function for serverless deployments.

## GCP

### Cloud Run

```bash
# Build and push
gcloud builds submit --tag gcr.io/PROJECT_ID/fynx-server

# Deploy
gcloud run deploy fynx \
  --image gcr.io/PROJECT_ID/fynx-server \
  --platform managed \
  --allow-unauthenticated \
  --memory 256Mi \
  --set-env-vars "FYNX_PACKS_DIR=/packs" \
  --set-secrets "FYNX_AUTH_TOKENS=fynx-api-tokens:latest"
```

## Monitoring

### Prometheus

```yaml
# prometheus.yml
scrape_configs:
  - job_name: 'fynx'
    static_configs:
      - targets: ['fynx:8080']
    metrics_path: /metrics
    scrape_interval: 15s
```

### Grafana Dashboard

Import the Fynx dashboard from `examples/grafana/dashboard.json`.

Key metrics:
- `fynx_requests_total` - Total requests by status
- `fynx_request_duration_seconds` - Request latency histogram
- `fynx_classifications_total` - Classifications by pack and label
- `fynx_packs_loaded` - Number of loaded packs

### Alerts

```yaml
groups:
  - name: fynx
    rules:
      - alert: FynxHighErrorRate
        expr: rate(fynx_requests_total{status="error"}[5m]) > 0.1
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: High error rate in Fynx

      - alert: FynxHighLatency
        expr: histogram_quantile(0.99, rate(fynx_request_duration_seconds_bucket[5m])) > 0.1
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: High latency in Fynx (p99 > 100ms)
```

## Health Checks

| Endpoint | Purpose | Response |
|----------|---------|----------|
| `GET /healthz` | Liveness | `{"status":"ok"}` |
| `GET /readyz` | Readiness | `{"status":"ok","packs_loaded":3}` |
| `GET /health` | General | `{"status":"ok"}` |

Configure probes to use `/healthz` for liveness and `/readyz` for readiness.
