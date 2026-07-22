# Fynx Quickstart Guide

Get Fynx running in under 10 minutes.

## Prerequisites

- Go 1.21+ (for building from source)
- Docker (optional, for containerized deployment)

## Step 1: Build Fynx

```bash
git clone https://github.com/kiku-jw/fynx.git
cd fynx
make build
```

This creates two binaries in `bin/`:
- `fynx` - CLI tool for managing packs
- `fynx-server` - REST API server

## Step 2: Generate Signing Keys

Policy packs are cryptographically signed for integrity. Generate a key pair:

```bash
./bin/fynx keygen --out keys/fynx
```

This creates:
- `keys/fynx.key` - Private key (keep secret!)
- `keys/fynx.pub` - Public key (distribute with server)

## Step 3: Create Your First Pack

Create a file `my-packs/spam.yaml`:

```yaml
id: spam
name: Basic Spam Detection
version: "1.0.0"

rules:
  - id: spam-promo-001
    path: spam.promotional
    severity: high
    rationale: Aggressive promotional language detected
    type: keyword_token
    keywords:
      - "buy now"
      - "limited offer"
      - "act fast"
      - "click here"
      - "free gift"

  - id: spam-contact-001
    path: spam.contact
    severity: medium
    rationale: Contact information solicitation
    type: regex
    pattern: '\b(call|text|whatsapp)\s*(me|us)?\s*(at)?\s*[\+\d\s\-]{7,}'
    case_sensitive: false

  - id: spam-url-001
    path: spam.suspicious_url
    severity: medium
    rationale: Suspicious domain detected
    type: regex
    pattern: '\bhttps?://[\w\-]+\.(xyz|top|click|loan)\b'
```

## Step 4: Compile the Pack

```bash
./bin/fynx pack build my-packs/spam.yaml \
  -o packs/spam \
  --key keys/fynx.key
```

Output:
```
Built pack:
  ID:      spam
  Version: 1.0.0
  Rules:   3
  Hash:    a1b2c3d4...
  Output:  packs/spam.json, packs/spam.sig
```

## Step 5: Verify the Pack (Optional)

```bash
./bin/fynx pack verify packs/spam.json --pubkey keys/fynx.pub
```

## Step 6: Run the Server

```bash
FYNX_PACKS_DIR=./packs \
FYNX_PUBLIC_KEY=./keys/fynx.pub \
./bin/fynx-server
```

Server starts on port 8080.

## Step 7: Test Classification

```bash
# Test with spam content
curl -s -X POST http://localhost:8080/classify \
  -H "Content-Type: application/json" \
  -d '{"text": "Buy now! Limited offer! Call me at 555-1234"}' | jq

# Test with clean content
curl -s -X POST http://localhost:8080/classify \
  -H "Content-Type: application/json" \
  -d '{"text": "This product is great, highly recommend!"}' | jq
```

## Step 8: Add Authentication (Production)

```bash
FYNX_AUTH_TOKENS="secret-token-1,secret-token-2" \
FYNX_PACKS_DIR=./packs \
./bin/fynx-server
```

Now requests require the `Authorization` header:

```bash
curl -X POST http://localhost:8080/classify \
  -H "Authorization: Bearer secret-token-1" \
  -H "Content-Type: application/json" \
  -d '{"text": "Test content"}'
```

## Step 9: Deploy with Docker

```bash
# Build image
make docker

# Run container
docker run -d \
  -p 8080:8080 \
  -v $(pwd)/packs:/packs:ro \
  -e FYNX_PACKS_DIR=/packs \
  fynx-server:latest
```

## Next Steps

1. **Create more packs** - See `examples/packs/` for templates
2. **Set up monitoring** - Scrape `/metrics` with Prometheus
3. **Configure CI/CD** - Automate pack compilation and deployment
4. **Scale horizontally** - Run multiple instances behind a load balancer

## Troubleshooting

### "no packs loaded"

Check that `FYNX_PACKS_DIR` points to a directory with `.json` pack files.

### "invalid pack signature"

Ensure `FYNX_PUBLIC_KEY` matches the private key used to sign the packs.

### "text too long"

Default limit is 100KB. Truncate or split large texts.

## Architecture

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│   Client    │────▶│ fynx-server │────▶│   Engine    │
└─────────────┘     └─────────────┘     └─────────────┘
                           │                   │
                           ▼                   ▼
                    ┌─────────────┐     ┌─────────────┐
                    │   Metrics   │     │ Pack Loader │
                    └─────────────┘     └─────────────┘
                                               │
                                               ▼
                                        ┌─────────────┐
                                        │ Policy Packs│
                                        │ (signed)    │
                                        └─────────────┘
```
