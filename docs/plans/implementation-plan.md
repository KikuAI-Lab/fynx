# Fynx v1 Implementation Plan

## Milestones

| Phase | Name | Duration |
|-------|------|----------|
| M0 | Project skeleton + CI + Docker | 1-2 days |
| M1 | Pack compiler (YAML -> .fynxpack) | 3-5 days |
| M2 | Engine runtime (matching + evidence) | 5-7 days |
| M3 | Server REST API | 2-3 days |
| M4 | Registry MVP | 2-3 days |
| M5 | Auto-update + rollback | 2-3 days |
| M6 | Docs + example packs | 2-3 days |

---

## Phase M0: Skeleton (1-2 days)

### Deliverables
- `cmd/fynx-server/main.go`
- `internal/engine/` module placeholder
- `internal/packs/` placeholder
- Build: Makefile (lint/test/build/docker)
- CI: go test, gofmt, golangci-lint
- Dockerfile: multi-stage, distroless

### DoD
- `docker run fynx-server` boots and `/healthz` returns 200

---

## Phase M1: Pack Pipeline (3-5 days)

### Goals
Make packs safe, deterministic, signed, immutable

### .fynxpack Layout
```
manifest.json    # pack_id, version, schema_version, engine_min_version, channel, created_at, hashes
taxonomy.json    # optional
rules.json       # canonical JSON
signature.sig    # Ed25519 over pack_hash
```

### Compiler Steps
1. Validate YAML via schema
2. Normalize (canonical field order, stable arrays)
3. Ensure stable rule_id (explicit IDs required)
4. Compute hashes:
   - `rule_hash` per rule
   - `pack_hash` over canonical bytes
5. Sign pack_hash with Ed25519 private key
6. Emit tar.gz

### CLI
```bash
fynx pack build ./packs/spam -o spam-1.0.0.fynxpack
fynx pack verify spam-1.0.0.fynxpack --pubkey ...
```

### DoD
- Build and verify commands work
- pack_hash stable across rebuilds if inputs unchanged

---

## Phase M2: Engine Runtime (5-7 days)

### Core Components
- **PackLoader**: reads .fynxpack, verifies signature, parses JSON
- **RuleCompiler**: compiles regex/keyword rules into matchers
- **Matcher**: runs rules, collects evidence, emits labels

### Evidence Structure
```go
type Evidence struct {
    Path        string   `json:"path"`
    RuleID      string   `json:"rule_id"`
    Rationale   string   `json:"rationale"`
    Spans       []Span   `json:"spans"`
    PackID      string   `json:"pack_id"`
    PackVersion string   `json:"pack_version"`
}

type Span struct {
    Start int    `json:"start"` // Unicode codepoint offset
    End   int    `json:"end"`
    Text  string `json:"text,omitempty"` // optional
}
```

### Determinism Rules
- Stable iteration order:
  - Packs sorted by pack_id then version
  - Rules sorted by rule_id
- Output ordering:
  - Labels: path asc, severity desc
  - Evidence: path asc, rule_id asc, span start asc

### DoD
- Golden tests: fixed input -> exact output JSON
- Load 3 packs and merge works
- Throughput: 1k texts/sec on 500-5000 rules

---

## Phase M3: fynx-server REST (2-3 days)

### Endpoints
| Method | Path | Description |
|--------|------|-------------|
| POST | /classify | Main classification endpoint |
| GET | /healthz | Liveness probe |
| GET | /readyz | Readiness probe |
| GET | /metrics | Prometheus metrics |
| GET | /version | Engine and pack versions |

### Request/Response
```json
// POST /classify
{
  "text": "...",
  "content_type": "review",
  "locale": "en",
  "request_id": "optional-trace-id"
}

// Response
{
  "labels": [...],
  "evidence": [...],
  "meta": {...}
}
```

### Server Concerns
- Auth: token-based (static tokens in config v1)
- Rate limit: per token
- Request limits: max text length, timeouts
- Logging: trace_id + pack_versions + latency
- Zero storage: never persist text

### DoD
- k8s-ready probes
- Structured JSON logs
- Prometheus metrics: requests_total, latency_seconds, errors_total

---

## Phase M4: Registry MVP (2-3 days)

### Simplest Registry
Static HTTP with predictable paths:
```
/packs/{pack_id}/{version}/pack.fynxpack
/channels/stable/index.json
/channels/latest/index.json
```

### Server Behavior
1. On boot: fetch stable index.json
2. Download packs listed in config
3. Verify signatures
4. Activate

### DoD
- Pull & activate works
- Invalid signature -> rejected

---

## Phase M5: Auto-update + Rollback (2-3 days)

### Mechanism
1. Periodic refresh (every N minutes) for stable channel
2. Download new pack set to staging
3. Verify all, compile all
4. Atomically swap active engine snapshot
5. Keep last-known-good; rollback on errors

### DoD
- Update doesn't drop requests (graceful swap)
- Rollback tested

---

## Phase M6: Docs + Examples (2-3 days)

### Documentation
- Pack authoring guide
- Rule patterns cookbook
- Deployment recipes (docker, k8s)

### Example Packs
- `spam-baseline` (200 rules)
- `abuse-baseline`
- `quality-baseline`

### DoD
- New user can run demo end-to-end in <10 min
