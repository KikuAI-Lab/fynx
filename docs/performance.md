# Performance

## Benchmarks

### Single Text Classification

| Scenario | Latency (p50) | Latency (p99) | Throughput |
|----------|---------------|---------------|------------|
| Simple text, 1 pack | 0.5ms | 2ms | 10,000 req/s |
| Medium text, 3 packs | 2ms | 8ms | 5,000 req/s |
| Complex text, 10 rules | 5ms | 15ms | 2,000 req/s |
| Long text (10KB) | 10ms | 30ms | 1,000 req/s |

### Batch Classification

| Batch Size | Latency | Per-Item |
|------------|---------|----------|
| 10 items | 10ms | 1ms |
| 50 items | 40ms | 0.8ms |
| 100 items | 75ms | 0.75ms |

### Memory Usage

| Packs | Rules | Memory |
|-------|-------|--------|
| 3 | 30 | ~50MB |
| 10 | 100 | ~80MB |
| 50 | 500 | ~150MB |

## Optimization Tips

### 1. Use Keyword Matchers When Possible

Keyword matchers are faster than regex:

```yaml
# Fast - keyword_token
type: keyword_token
keywords: ["spam", "scam"]

# Slower - regex (but more flexible)
type: regex
pattern: '\b(spam|scam)\b'
```

**Performance comparison:**
- `keyword_token`: ~0.1ms per rule
- `keyword_substring`: ~0.2ms per rule
- `regex` (simple): ~0.5ms per rule
- `regex` (complex): ~2ms per rule

### 2. Order Rules by Frequency

Put frequently matching rules first in your pack. The engine stops checking a rule path after finding a match.

### 3. Use Specific Patterns

More specific patterns are faster:

```yaml
# Slower - broad pattern
pattern: '.*discount.*'

# Faster - specific pattern
pattern: '\b\d+%\s*(off|discount)\b'
```

### 4. Limit Text Size

Set appropriate text limits:

```bash
FYNX_MAX_TEXT_LENGTH=50000  # 50KB instead of 100KB
```

### 5. Use Batch Endpoint

Batch requests reduce overhead:

```python
# Slow - 100 individual requests
for text in texts:
    classify(text)

# Fast - 1 batch request
classify_batch(texts)
```

### 6. Enable Connection Pooling

Reuse HTTP connections:

```python
import requests

session = requests.Session()
session.headers["X-API-Key"] = "your-key"

# Reuse session for all requests
for text in texts:
    session.post(url, json={"text": text})
```

### 7. Deploy Close to Users

Reduce network latency by deploying in:
- Same region as your application
- Edge locations for global traffic
- Same VPC/network for internal services

## Scaling

### Horizontal Scaling

Fynx is stateless and scales horizontally:

```yaml
# Kubernetes HPA
spec:
  minReplicas: 2
  maxReplicas: 20
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 70
```

### Load Balancing

Use round-robin or least-connections:

```nginx
upstream fynx {
    least_conn;
    server fynx-1:8080;
    server fynx-2:8080;
    server fynx-3:8080;
}
```

### Resource Allocation

**Recommended per instance:**
- CPU: 0.5-1 core
- Memory: 256MB-512MB
- Replicas: 2+ for HA

**High volume (10k+ req/s):**
- CPU: 2-4 cores
- Memory: 1GB
- Replicas: 5-10

## Monitoring Performance

### Key Metrics

```
# Request latency histogram
fynx_request_duration_seconds_bucket{le="0.01"} 1500
fynx_request_duration_seconds_bucket{le="0.05"} 1800
fynx_request_duration_seconds_bucket{le="0.1"} 1850

# Throughput
rate(fynx_requests_total[1m])

# Error rate
rate(fynx_requests_total{status="error"}[1m]) / rate(fynx_requests_total[1m])
```

### Alerts

```yaml
# Alert on high latency
- alert: FynxHighLatency
  expr: histogram_quantile(0.99, rate(fynx_request_duration_seconds_bucket[5m])) > 0.1
  for: 5m

# Alert on low throughput
- alert: FynxLowThroughput
  expr: rate(fynx_requests_total[5m]) < 10
  for: 10m
```

### Profiling

Enable profiling endpoints for debugging:

```bash
FYNX_PPROF_ENABLED=true
```

Access at:
- `/debug/pprof/profile` - CPU profile
- `/debug/pprof/heap` - Memory profile
- `/debug/pprof/goroutine` - Goroutine stacks

## Caching

Fynx is deterministic, making caching effective:

### Response Caching

```nginx
proxy_cache_path /tmp/fynx_cache levels=1:2 keys_zone=fynx:10m max_size=100m;

location /v1/classify {
    proxy_cache fynx;
    proxy_cache_key "$request_body";
    proxy_cache_valid 200 1h;
    proxy_pass http://fynx;
}
```

### Application-Level Caching

```python
from functools import lru_cache
import hashlib

@lru_cache(maxsize=10000)
def classify_cached(text_hash):
    return classify(text_hash)

def classify(text):
    text_hash = hashlib.sha256(text.encode()).hexdigest()
    return classify_cached(text_hash)
```

## Running Benchmarks

```bash
# Built-in benchmarks
go test -bench=. -benchmem ./internal/engine/

# HTTP load testing with wrk
wrk -t4 -c100 -d30s -s benchmark.lua http://localhost:8080/v1/classify

# Vegeta load testing
echo 'POST http://localhost:8080/v1/classify
Content-Type: application/json
@payload.json' | vegeta attack -rate=1000 -duration=30s | vegeta report
```
