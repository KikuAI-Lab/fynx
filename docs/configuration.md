# Configuration

Fynx is configured through environment variables.

## Environment Variables

### Server Configuration

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `PORT` | HTTP server port | `8080` | No |
| `HOST` | Bind address | `0.0.0.0` | No |
| `FYNX_PACKS_DIR` | Directory with compiled packs | `./packs` | Yes |
| `FYNX_PUBLIC_KEY` | Public key for signature verification | - | No |

### Authentication

| Variable | Description | Default |
|----------|-------------|---------|
| `FYNX_AUTH_TOKENS` | Comma-separated API tokens | - |
| `FYNX_AUTH_REQUIRED` | Require authentication | `false` |

### Rate Limiting

| Variable | Description | Default |
|----------|-------------|---------|
| `FYNX_RATE_LIMIT` | Default requests per minute | `100` |
| `FYNX_RATE_LIMIT_ENABLED` | Enable rate limiting | `true` |

### Monitoring

| Variable | Description | Default |
|----------|-------------|---------|
| `FYNX_METRICS_ENABLED` | Enable Prometheus metrics | `true` |
| `FYNX_METRICS_PATH` | Metrics endpoint path | `/metrics` |
| `FYNX_DASHBOARD_ENABLED` | Enable web dashboard | `true` |

### Limits

| Variable | Description | Default |
|----------|-------------|---------|
| `FYNX_MAX_TEXT_LENGTH` | Maximum text length (bytes) | `102400` |
| `FYNX_MAX_BATCH_SIZE` | Maximum batch items | `100` |
| `FYNX_REQUEST_TIMEOUT` | Request timeout | `30s` |

### Logging

| Variable | Description | Default |
|----------|-------------|---------|
| `FYNX_LOG_LEVEL` | Log level (debug/info/warn/error) | `info` |
| `FYNX_LOG_FORMAT` | Log format (json/text) | `json` |

### Hot Reload

| Variable | Description | Default |
|----------|-------------|---------|
| `FYNX_HOT_RELOAD` | Enable hot reload of packs | `false` |
| `FYNX_RELOAD_INTERVAL` | Check interval for changes | `30s` |

## Configuration Examples

### Development

```bash
export PORT=8080
export FYNX_PACKS_DIR=./packs
export FYNX_LOG_LEVEL=debug
export FYNX_DASHBOARD_ENABLED=true
export FYNX_AUTH_REQUIRED=false

./bin/fynx-server
```

### Production

```bash
export PORT=8080
export FYNX_PACKS_DIR=/var/lib/fynx/packs
export FYNX_PUBLIC_KEY=/etc/fynx/keys/fynx.pub
export FYNX_AUTH_REQUIRED=true
export FYNX_AUTH_TOKENS="${API_TOKENS}"
export FYNX_RATE_LIMIT=1000
export FYNX_LOG_LEVEL=info
export FYNX_LOG_FORMAT=json
export FYNX_METRICS_ENABLED=true
export FYNX_HOT_RELOAD=true
export FYNX_RELOAD_INTERVAL=60s

./bin/fynx-server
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
      - PORT=8080
      - FYNX_PACKS_DIR=/packs
      - FYNX_PUBLIC_KEY=/keys/fynx.pub
      - FYNX_AUTH_REQUIRED=true
      - FYNX_AUTH_TOKENS=${API_TOKENS}
      - FYNX_LOG_LEVEL=info
      - FYNX_METRICS_ENABLED=true
    volumes:
      - ./packs:/packs:ro
      - ./keys:/keys:ro
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:8080/healthz"]
      interval: 10s
      timeout: 5s
      retries: 3
```

### Kubernetes ConfigMap

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: fynx-config
data:
  PORT: "8080"
  FYNX_PACKS_DIR: "/packs"
  FYNX_LOG_LEVEL: "info"
  FYNX_LOG_FORMAT: "json"
  FYNX_METRICS_ENABLED: "true"
  FYNX_RATE_LIMIT: "1000"
  FYNX_HOT_RELOAD: "true"
  FYNX_RELOAD_INTERVAL: "60s"
```

## API Key Tiers

When using API key authentication, keys are assigned tiers:

| Tier | Rate Limit | Monthly Limit |
|------|------------|---------------|
| `free` | 10/min | 1,000 |
| `basic` | 100/min | 10,000 |
| `pro` | 1,000/min | 100,000 |
| `enterprise` | 10,000/min | Unlimited |

Configure keys programmatically or via API key management endpoints.

## Security Best Practices

1. **Never commit secrets** - Use environment variables or secret management
2. **Enable auth in production** - Set `FYNX_AUTH_REQUIRED=true`
3. **Use signature verification** - Set `FYNX_PUBLIC_KEY`
4. **Limit rate** - Configure appropriate rate limits
5. **Restrict network** - Use firewall/network policies
6. **Monitor logs** - Enable structured logging
7. **Rotate keys** - Regularly rotate API keys and signing keys
