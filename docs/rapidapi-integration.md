# RapidAPI Integration Guide

This guide covers publishing Fynx to RapidAPI and other API marketplaces.

## Prerequisites

1. A deployed Fynx instance (public URL required)
2. RapidAPI account with API Provider access
3. SSL certificate (HTTPS required for production)

## API Specification

Fynx provides an OpenAPI 3.1 specification at:
- File: `internal/api/openapi.yaml`
- Endpoint: `GET /v1/openapi.yaml` (if enabled)

## RapidAPI Setup

### 1. Create API on RapidAPI

1. Go to [RapidAPI Provider Dashboard](https://rapidapi.com/provider)
2. Click "Add New API"
3. Fill in details:
   - **Name**: Fynx Content Classifier
   - **Category**: Text Analysis / Content Moderation
   - **Description**: See below

### 2. Recommended API Description

```
Fynx - Deterministic Content Classification API

Classify text content using pattern-based rules. Perfect for:
- Content moderation
- Spam detection
- Review quality analysis
- Trust & Safety workflows

Key Features:
- Deterministic results (same input = same output every time)
- Evidence-based (see exactly what triggered each classification)
- No ML black box - transparent rule-based system
- Multi-label support with hierarchical categories
- Batch processing for high volume

Use Cases:
- Detect spam, abuse, and scam content
- Filter promotional content from reviews
- Assess content quality
- Pre-screen UGC before human review

Response includes:
- Labels: Hierarchical categories with severity levels
- Evidence: Exact text spans that triggered each rule
- Metadata: Version info for reproducibility
```

### 3. Configure Base URL

Set your base URL in RapidAPI:
```
https://your-domain.com/v1
```

### 4. Define Endpoints

#### Classify Text (Primary)
- **Endpoint**: POST /classify
- **Description**: Classify a single text
- **Headers**:
  - X-RapidAPI-Key (auto-added by RapidAPI)
  - X-RapidAPI-Host (auto-added by RapidAPI)

#### Batch Classify
- **Endpoint**: POST /classify/batch
- **Description**: Classify up to 100 texts in one request
- **Note**: Higher rate limits recommended

#### List Packs
- **Endpoint**: GET /packs
- **Description**: List available policy packs

### 5. Configure Pricing Tiers

Recommended pricing structure:

| Tier | Monthly Price | Requests/Month | Rate Limit |
|------|--------------|----------------|------------|
| Free | $0 | 1,000 | 10/min |
| Basic | $29 | 10,000 | 100/min |
| Pro | $99 | 100,000 | 1,000/min |
| Enterprise | Custom | Unlimited | 10,000/min |

### 6. Request/Response Examples

Add these examples in RapidAPI:

**Request:**
```json
{
  "text": "Buy now! Limited offer! Call 555-1234",
  "include_matched_text": true
}
```

**Response:**
```json
{
  "labels": [
    {"path": "spam.promotional", "severity": "high"},
    {"path": "spam.contact", "severity": "medium"}
  ],
  "evidence": [
    {
      "path": "spam.promotional",
      "rule_id": "spam-001",
      "rationale": "Contains promotional spam patterns",
      "spans": [{"start": 0, "end": 8, "text": "Buy now!"}],
      "pack_id": "spam",
      "pack_version": "1.0.0"
    }
  ],
  "meta": {
    "engine_version": "0.1.0",
    "pack_versions": ["spam@1.0.0"]
  }
}
```

## Fynx Server Configuration

Configure Fynx to work with RapidAPI:

### Environment Variables

```bash
# Required
PORT=8080
FYNX_PACKS_DIR=/path/to/packs

# Optional - if you want additional auth
FYNX_AUTH_TOKENS=your-internal-token

# For RapidAPI, use their proxy auth
# RapidAPI sends X-RapidAPI-Proxy-Secret header
```

### RapidAPI Proxy Authentication

RapidAPI proxies all requests. To verify requests come from RapidAPI:

```go
// In your middleware, verify the secret header
secret := r.Header.Get("X-RapidAPI-Proxy-Secret")
if secret != os.Getenv("RAPIDAPI_PROXY_SECRET") {
    // Reject request
}
```

### Rate Limiting

Fynx includes built-in rate limiting. For RapidAPI:

1. Let RapidAPI handle rate limiting (recommended)
2. Or configure per-key limits in Fynx

## Deployment Options

### Option 1: Direct Deployment

Deploy Fynx directly and point RapidAPI to your URL:

```
https://api.yourcompany.com/v1
```

### Option 2: AWS API Gateway + Lambda

Use API Gateway as a proxy:

1. Deploy Fynx as Lambda (using container)
2. Create API Gateway
3. Configure routes to match Fynx endpoints
4. Point RapidAPI to API Gateway URL

### Option 3: Cloudflare Workers

Use Cloudflare as a proxy for caching and protection.

## Testing

### Test with RapidAPI

1. Go to your API on RapidAPI
2. Use the built-in API explorer
3. Test each endpoint

### Test Rate Limits

```bash
# Quick rate limit test
for i in {1..20}; do
  curl -s -o /dev/null -w "%{http_code}\n" \
    -X POST https://your-api.p.rapidapi.com/classify \
    -H "X-RapidAPI-Key: your-key" \
    -H "Content-Type: application/json" \
    -d '{"text": "test"}'
done
```

## Monitoring

### Metrics Endpoint

Fynx provides Prometheus metrics at `/metrics`:

```
fynx_requests_total
fynx_texts_classified_total
fynx_latency_avg_ms
fynx_packs_loaded
```

### RapidAPI Analytics

RapidAPI provides:
- Request counts
- Error rates
- Response times
- Geographic distribution

## Error Handling

Fynx returns standard HTTP error codes:

| Code | Meaning |
|------|---------|
| 400 | Invalid request (missing text, bad JSON) |
| 401 | Unauthorized (invalid API key) |
| 413 | Payload too large (text > 100KB) |
| 429 | Rate limited |
| 500 | Internal error |

Error response format:
```json
{
  "error": "text is required",
  "code": "INVALID_REQUEST"
}
```

## Support

For marketplace listings, provide:

1. **Documentation URL**: Link to your docs
2. **Support Email**: support@yourcompany.com
3. **Status Page**: status.yourcompany.com
4. **Terms of Service**: Required for commercial APIs
5. **Privacy Policy**: Required for GDPR compliance
