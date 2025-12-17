# Fynx v1 Design Freeze

## Core Identity
- Deterministic content intelligence layer
- Explainability > Recall
- Evidence-first classification
- Hierarchical taxonomy + multi-label at leaves
- Severity вместо confidence (no pseudo-ML)

## Architecture
- fynx-engine (Go, RE2-based matching, compiled packs)
- fynx-server (Go, thin REST)
- Policy Registry (signed packs, channels stable/latest)

Data flow:
```
fynx-engine -> fynx-server -> clients
packs delivered via registry and hot-swapped by server
```

## API Contract (v1)

Endpoint: `POST /classify`

Response:
```json
{
  "labels": [{ "path": "abuse.spam", "severity": "high" }],
  "evidence": [{
    "path": "abuse.spam",
    "rule_id": "spam-001",
    "spans": [{ "start": 10, "end": 25 }],
    "rationale": "Known spam phrase detected",
    "pack_id": "spam",
    "pack_version": "1.0.0"
  }],
  "meta": {
    "engine_version": "0.1.0",
    "pack_versions": ["spam@1.0.0", "abuse@1.0.0"],
    "trace_id": "abc123"
  }
}
```

Notes:
- Deterministic ordering of labels and evidence
- No confidence scores
- No text mutation; spans refer to original input offsets (Unicode codepoints)

## Severity Levels

Fixed enum: `info | low | medium | high | critical`

## Boundaries of Responsibility

- **Fynx Core** = deterministic classification + evidence
- **Evidence** = matched_rules + spans + versioning
- **Policy Layer** = optional action mapping (separate module, not core)

## Delivery Model

- Hybrid from day 1 (same Docker image)
- SaaS default, on-prem enterprise tier
- Billing: policy packs subscription + volume cap

## Policy Pack Format

### Source (authoring)
- YAML, git-friendly, reviewed by humans

### Delivery (runtime artifact)
- `.fynxpack` = tar.gz
- Canonical JSON inside
- Ed25519 signature over pack_hash
- Channels: `stable` / `latest`

### Composition
- Multi-pack, parallel load
- Merged labels (no single "winner")
- Each pack owns its taxonomy subtree and versions it

## Rule Types

### Keywords
```yaml
type: token      # tokenized exact match
type: substring  # contains match
```

### Regex
- RE2-compatible only (no catastrophic backtracking)
- Safe by design

## Evidence Output

Default: `spans + rule_id + rationale` (without matched_text)

Optional flag: `include_matched_text: true` for UI use cases

## Pack Selection (Server Config)

```yaml
packs:
  - spam@stable
  - abuse@stable
  - quality@stable
```

## Determinism & Audit Guarantees

- Every response includes: engine_version + pack_versions
- Packs are immutable by version; registry serves content-addressed artifacts
- Signature verification is mandatory before activation
- Stable ordering of outputs:
  - Labels: sorted by path asc, then severity desc
  - Evidence: sorted by path asc, then rule_id asc, then span start asc

## Non-goals (v1)

- Full pipeline orchestration (queues, webhooks, ETL)
- ML/LLM fallbacks
- Dependency graph between packs
- SDKs beyond REST (embedded library is v2+)
- matched_text in evidence by default (PII risk)
