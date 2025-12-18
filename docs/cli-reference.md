# CLI Reference

The `fynx` CLI tool manages policy packs and signing keys.

## Installation

```bash
# Build from source
go build -o bin/fynx ./cmd/fynx

# Or use make
make build-cli
```

## Commands

### fynx keygen

Generate Ed25519 signing key pair.

```bash
fynx keygen --out <prefix>
```

**Options:**
| Flag | Description | Default |
|------|-------------|---------|
| `--out`, `-o` | Output file prefix | `fynx` |

**Output:**
- `<prefix>.key` - Private key (keep secure!)
- `<prefix>.pub` - Public key

**Example:**
```bash
fynx keygen --out keys/production
# Creates: keys/production.key, keys/production.pub
```

### fynx pack build

Compile a YAML pack to signed JSON.

```bash
fynx pack build <source.yaml> -o <output> --key <private.key>
```

**Options:**
| Flag | Description | Required |
|------|-------------|----------|
| `-o`, `--output` | Output path prefix | Yes |
| `--key`, `-k` | Private key file | Yes |

**Output:**
- `<output>.json` - Compiled pack
- `<output>.sig` - Signature file

**Example:**
```bash
fynx pack build examples/packs/spam.yaml -o packs/spam --key keys/fynx.key
```

### fynx pack verify

Verify pack signature.

```bash
fynx pack verify <pack.json> --key <public.key>
```

**Options:**
| Flag | Description | Required |
|------|-------------|----------|
| `--key`, `-k` | Public key file | Yes |

**Example:**
```bash
fynx pack verify packs/spam.json --key keys/fynx.pub
# Output: Pack signature valid
```

### fynx pack inspect

Display pack metadata and rules.

```bash
fynx pack inspect <pack.json>
```

**Example:**
```bash
fynx pack inspect packs/spam.json
```

**Output:**
```json
{
  "id": "spam",
  "name": "Spam Detection",
  "version": "1.0.0",
  "description": "Detect spam and promotional content",
  "author": "Fynx Team",
  "rules_count": 10,
  "hash": "sha256:abc123...",
  "signed_at": "2024-01-15T10:30:00Z"
}
```

### fynx version

Display CLI version.

```bash
fynx version
```

## Environment Variables

| Variable | Description |
|----------|-------------|
| `FYNX_KEY_PATH` | Default private key path |
| `FYNX_PUBKEY_PATH` | Default public key path |

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | General error |
| 2 | Invalid arguments |
| 3 | File not found |
| 4 | Validation error |
| 5 | Signature verification failed |

## Examples

### Full Workflow

```bash
# 1. Generate keys (one-time)
fynx keygen --out keys/prod

# 2. Create pack source
cat > my-pack.yaml << 'EOF'
id: my-pack
name: My Pack
version: "1.0.0"

rules:
  - id: rule-001
    path: custom.category
    severity: high
    rationale: Custom detection
    type: keyword_token
    keywords:
      - "bad word"
EOF

# 3. Compile and sign
fynx pack build my-pack.yaml -o packs/my-pack --key keys/prod.key

# 4. Verify
fynx pack verify packs/my-pack.json --key keys/prod.pub

# 5. Inspect
fynx pack inspect packs/my-pack.json
```

### Batch Compilation

```bash
for pack in examples/packs/*.yaml; do
  name=$(basename "$pack" .yaml)
  fynx pack build "$pack" -o "packs/$name" --key keys/fynx.key
done
```

### CI/CD Integration

```yaml
# GitHub Actions example
- name: Build Packs
  run: |
    for pack in packs/source/*.yaml; do
      name=$(basename "$pack" .yaml)
      ./bin/fynx pack build "$pack" -o "packs/compiled/$name" --key ${{ secrets.PACK_SIGNING_KEY }}
    done

- name: Verify Packs
  run: |
    for pack in packs/compiled/*.json; do
      ./bin/fynx pack verify "$pack" --key keys/public.key
    done
```
