# Policy Packs

Policy Packs are versioned, signed bundles of classification rules. Each pack targets a specific content domain.

## Built-in Packs

### spam.yaml

Detects spam and promotional content.

**Categories:**
- `spam.promotional` - Discount offers, sales pitches
- `spam.contact` - Phone numbers, contact solicitation
- `spam.url` - Suspicious URLs, link spam
- `spam.crypto` - Cryptocurrency promotions
- `spam.repetitive` - Repeated characters, patterns
- `spam.shouting` - ALL CAPS text

**Example Matches:**
```
"Buy now! 50% off!" → spam.promotional (high)
"Call me at 555-1234" → spam.contact (high)
"Visit bit.ly/xxx" → spam.url (medium)
```

### abuse.yaml

Detects harassment, threats, and abusive content.

**Categories:**
- `abuse.threats` - Violence threats
- `abuse.harassment` - Personal attacks, bullying
- `abuse.profanity` - Offensive language
- `abuse.scam` - Fraud, phishing
- `abuse.hate` - Discriminatory content
- `abuse.doxxing` - Personal information exposure

**Example Matches:**
```
"I will find you and hurt you" → abuse.threats (critical)
"You're such an idiot" → abuse.harassment (medium)
"Send $500 to unlock" → abuse.scam (high)
```

### quality.yaml

Assesses content quality signals.

**Categories:**
- `quality.low.empty` - Empty or whitespace-only
- `quality.low.short` - Very short content (<10 chars)
- `quality.low.nonsense` - Random characters, keyboard mashing
- `quality.low.repetitive` - Excessive repetition
- `quality.fake.review` - Fake review indicators
- `quality.copied` - Duplicate/template content

**Example Matches:**
```
"" → quality.low.empty (info)
"asdfghjkl" → quality.low.nonsense (low)
"Great product! Highly recommend!" → quality.fake.review (medium)
```

## Pack Structure

### YAML Source

```yaml
id: my-pack
name: My Custom Pack
version: "1.0.0"
description: Custom classification rules
author: Your Name
channel: stable

rules:
  - id: rule-001
    path: category.subcategory
    severity: high
    rationale: Human-readable explanation
    type: regex
    pattern: '\bpattern\b'
    case_sensitive: false
```

### Compiled Pack

After compilation, a pack consists of:

```
packs/
├── my-pack.json     # Compiled rules (JSON)
└── my-pack.sig      # Ed25519 signature
```

The JSON file contains:
- Metadata (id, name, version, etc.)
- Compiled rules with pre-compiled matchers
- Deterministic hash for integrity
- Timestamp

## Pack Versioning

Packs use semantic versioning:

```
major.minor.patch
  │     │     │
  │     │     └── Bug fixes, pattern updates
  │     └──────── New rules, category additions
  └────────────── Breaking changes, restructuring
```

### Version Examples

- `1.0.0` → Initial release
- `1.1.0` → Added new spam category
- `1.1.1` → Fixed false positive in regex
- `2.0.0` → Restructured taxonomy

## Pack Signing

All packs are signed with Ed25519 for integrity verification.

### Generate Keys

```bash
./bin/fynx keygen --out keys/fynx
# Creates: keys/fynx.key (private), keys/fynx.pub (public)
```

### Sign Pack

```bash
./bin/fynx pack build source.yaml -o pack-name --key keys/fynx.key
```

### Verify Pack

```bash
./bin/fynx pack verify packs/pack-name.json --key keys/fynx.pub
```

## Pack Channels

Packs can be distributed through channels:

| Channel | Description | Use Case |
|---------|-------------|----------|
| `stable` | Production-ready | Default |
| `beta` | Pre-release testing | Staging |
| `canary` | Experimental | Development |
| `custom` | Organization-specific | Enterprise |

## Loading Packs

### From Directory

```bash
FYNX_PACKS_DIR=./packs ./bin/fynx-server
```

### From a Self-Hosted Registry

Fynx's internal registry client can fetch compiled packs from a compatible
self-hosted endpoint. It expects:

- `GET /channels/<channel>/index.json`
- `GET /packs/<pack-id>/<version>/pack.json`
- `GET /packs/<pack-id>/<version>/pack.sig`

Example channel index:

```json
{
  "channel": "stable",
  "updated_at": "2026-07-22T00:00:00Z",
  "packs": [
    { "pack_id": "spam", "version": "1.0.0" },
    { "pack_id": "abuse", "version": "1.0.0" }
  ]
}
```

The packs in `examples/packs/` are local source templates that you compile and
sign yourself. The default server loads packs from `FYNX_PACKS_DIR`; this
repository does not publish an official hosted registry.

## Creating Custom Packs

See [Pack Authoring Guide](./pack-authoring.md) for detailed instructions on creating your own packs.

## Best Practices

1. **Version Everything** - Use semantic versioning consistently
2. **Test Before Deploy** - Validate packs against test corpus
3. **Keep Keys Secure** - Never commit private keys
4. **Document Rules** - Write clear rationales
5. **Use Hierarchical Paths** - Enable granular filtering
6. **Monitor False Positives** - Iterate on patterns
