# API Reference

Base URL: `http://localhost:8080`

## Authentication

API requests require authentication via API key:

```bash
# Header authentication (recommended)
curl -H "X-API-Key: your-api-key" http://localhost:8080/v1/classify

# Query parameter (for testing)
curl "http://localhost:8080/v1/classify?api_key=your-api-key"

# Bearer token
curl -H "Authorization: Bearer your-api-key" http://localhost:8080/v1/classify
```

## Endpoints

### Classification

#### POST /v1/classify

Classify a single text.

**Request:**

```json
{
  "text": "Content to classify",
  "packs": ["spam", "abuse"],
  "request_id": "optional-trace-id",
  "include_matched_text": false
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `text` | string | Yes | Text to classify (max 100KB) |
| `packs` | string[] | No | Filter to specific packs |
| `request_id` | string | No | Custom trace ID |
| `include_matched_text` | bool | No | Include matched text in spans |

**Response:**

```json
{
  "labels": [
    {
      "path": "spam.promotional",
      "severity": "high"
    }
  ],
  "evidence": [
    {
      "path": "spam.promotional",
      "rule_id": "spam-001",
      "rationale": "Contains promotional spam keywords",
      "spans": [
        {
          "start": 0,
          "end": 8,
          "text": "Buy now!"
        }
      ],
      "pack_id": "spam",
      "pack_version": "1.0.0"
    }
  ],
  "meta": {
    "engine_version": "0.1.0",
    "pack_versions": ["spam@1.0.0", "abuse@1.0.0"],
    "trace_id": "request-id"
  }
}
```

#### POST /v1/classify/batch

Classify multiple texts in one request.

**Request:**

```json
{
  "items": [
    {"id": "1", "text": "First text to classify"},
    {"id": "2", "text": "Second text to classify"}
  ],
  "packs": ["spam"],
  "include_matched_text": false
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `items` | array | Yes | Array of items (max 100) |
| `items[].id` | string | Yes | Unique item ID |
| `items[].text` | string | Yes | Text to classify |
| `packs` | string[] | No | Filter to specific packs |
| `include_matched_text` | bool | No | Include matched text |

**Response:**

```json
{
  "results": [
    {
      "id": "1",
      "labels": [...],
      "evidence": [...]
    },
    {
      "id": "2",
      "labels": [...],
      "evidence": [...]
    }
  ],
  "meta": {
    "total": 2,
    "processed": 2,
    "duration_ms": 5
  }
}
```

### Packs

#### GET /v1/packs

List all loaded policy packs.

**Response:**

```json
{
  "packs": [
    {
      "id": "spam",
      "name": "Spam Detection",
      "version": "1.0.0",
      "rule_count": 10
    },
    {
      "id": "abuse",
      "name": "Abuse Detection",
      "version": "1.0.0",
      "rule_count": 10
    }
  ]
}
```

#### GET /v1/packs/{id}

Get pack details including taxonomy.

**Response:**

```json
{
  "id": "spam",
  "name": "Spam Detection",
  "version": "1.0.0",
  "description": "Detect spam and promotional content",
  "author": "Fynx Team",
  "rule_count": 10,
  "taxonomy": {
    "spam": {
      "promotional": {},
      "contact": {},
      "url": {}
    }
  },
  "rules": [
    {
      "id": "spam-001",
      "path": "spam.promotional",
      "severity": "high",
      "rationale": "Contains promotional spam"
    }
  ]
}
```

### Usage

#### GET /v1/usage

Get API usage statistics for current API key.

**Response:**

```json
{
  "period": "2024-01",
  "requests": 1523,
  "texts_classified": 15230,
  "limit": 100000,
  "remaining": 84770,
  "reset_at": "2024-02-01T00:00:00Z"
}
```

### Health & Monitoring

#### GET /health

Basic health check.

```json
{"status": "ok"}
```

#### GET /healthz

Kubernetes liveness probe.

```json
{"status": "ok"}
```

#### GET /readyz

Kubernetes readiness probe (includes pack status).

```json
{
  "status": "ok",
  "packs_loaded": 3
}
```

#### GET /version

Engine and pack versions.

```json
{
  "engine_version": "0.1.0",
  "pack_versions": ["spam@1.0.0", "abuse@1.0.0", "quality@1.0.0"]
}
```

#### GET /metrics

Prometheus metrics endpoint.

```
# HELP fynx_requests_total Total number of classification requests
# TYPE fynx_requests_total counter
fynx_requests_total{status="success"} 1523

# HELP fynx_request_duration_seconds Request duration histogram
# TYPE fynx_request_duration_seconds histogram
fynx_request_duration_seconds_bucket{le="0.01"} 1500
```

### Dashboard

#### GET /dashboard

Interactive web dashboard for testing and monitoring.

## Error Responses

All errors follow this format:

```json
{
  "code": "ERROR_CODE",
  "error": "Human-readable error message"
}
```

### Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| `INVALID_REQUEST` | 400 | Invalid JSON or missing fields |
| `UNAUTHORIZED` | 401 | Missing or invalid API key |
| `FORBIDDEN` | 403 | API key lacks permission |
| `NOT_FOUND` | 404 | Resource not found |
| `METHOD_NOT_ALLOWED` | 405 | Wrong HTTP method |
| `PAYLOAD_TOO_LARGE` | 413 | Text exceeds 100KB limit |
| `RATE_LIMITED` | 429 | Rate limit exceeded |
| `INTERNAL_ERROR` | 500 | Server error |

## Rate Limits

Rate limits are per API key:

| Tier | Requests/min | Monthly Limit |
|------|--------------|---------------|
| Free | 10 | 1,000 |
| Basic | 100 | 10,000 |
| Pro | 1,000 | 100,000 |
| Enterprise | 10,000 | Unlimited |

Rate limit headers:

```
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 95
X-RateLimit-Reset: 1704067200
```

## SDK Examples

### cURL

```bash
curl -X POST http://localhost:8080/v1/classify \
  -H "Content-Type: application/json" \
  -H "X-API-Key: your-api-key" \
  -d '{"text": "Buy now! Limited offer!", "include_matched_text": true}'
```

### Python

```python
import requests

response = requests.post(
    "http://localhost:8080/v1/classify",
    headers={"X-API-Key": "your-api-key"},
    json={
        "text": "Buy now! Limited offer!",
        "include_matched_text": True
    }
)

result = response.json()
for label in result["labels"]:
    print(f"{label['path']}: {label['severity']}")
```

### Node.js

```javascript
const response = await fetch("http://localhost:8080/v1/classify", {
  method: "POST",
  headers: {
    "Content-Type": "application/json",
    "X-API-Key": "your-api-key"
  },
  body: JSON.stringify({
    text: "Buy now! Limited offer!",
    include_matched_text: true
  })
});

const result = await response.json();
result.labels.forEach(label => {
  console.log(`${label.path}: ${label.severity}`);
});
```

### Go

```go
package main

import (
    "bytes"
    "encoding/json"
    "net/http"
)

type ClassifyRequest struct {
    Text               string `json:"text"`
    IncludeMatchedText bool   `json:"include_matched_text"`
}

func classify(text string) (*ClassifyResponse, error) {
    reqBody, _ := json.Marshal(ClassifyRequest{
        Text:               text,
        IncludeMatchedText: true,
    })
    
    req, _ := http.NewRequest("POST", "http://localhost:8080/v1/classify", bytes.NewBuffer(reqBody))
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("X-API-Key", "your-api-key")
    
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    var result ClassifyResponse
    json.NewDecoder(resp.Body).Decode(&result)
    return &result, nil
}
```

## OpenAPI Specification

Full OpenAPI 3.1 specification is available at:
- File: `internal/api/openapi.yaml`
- Runtime: `GET /openapi.yaml`
