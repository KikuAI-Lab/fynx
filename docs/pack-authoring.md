# Policy Pack Authoring Guide

This guide covers creating and maintaining policy packs for Fynx.

## Pack Structure

A policy pack is a YAML file with the following structure:

```yaml
# Required fields
id: my-pack                    # Unique identifier (lowercase, hyphens)
version: "1.0.0"               # Semantic version

# Optional metadata
name: My Detection Pack        # Human-readable name
description: Detects things    # Brief description
schema_version: "1.0"          # Pack schema version
engine_min_version: "0.1.0"    # Minimum engine version
channel: stable                # Release channel

# Optional: explicit taxonomy (auto-generated if omitted)
taxonomy:
  - category
  - category.subcategory

# Rules (required, at least one)
rules:
  - id: rule-001
    path: category.subcategory
    severity: high
    rationale: Why this rule exists
    type: keyword_token
    keywords: [word1, word2]
```

## Rule Types

### keyword_token

Matches whole words using tokenization. Best for single words or short phrases that should match as complete tokens.

```yaml
- id: spam-keywords
  path: spam.promotional
  severity: medium
  rationale: Common spam keywords
  type: keyword_token
  keywords:
    - buy
    - free
    - winner
    - urgent
  case_sensitive: false  # default: false
```

**Matching behavior:**
- "buy this" → matches "buy"
- "buying" → NO match (different token)
- "BUY" → matches (case insensitive)

### keyword_substring

Matches keywords anywhere in text, including within words. Best for phrases or partial matches.

```yaml
- id: spam-phrases
  path: spam.promotional
  severity: high
  rationale: Spam phrases detected
  type: keyword_substring
  keywords:
    - "buy now"
    - "limited time"
    - "act fast"
  case_sensitive: false
```

**Matching behavior:**
- "Please buy now!" → matches "buy now"
- "buynow" → NO match (substring must match exactly)

### regex

Matches RE2 regular expressions. Most powerful but requires care.

```yaml
- id: discount-pattern
  path: spam.discount
  severity: medium
  rationale: Discount percentage pattern
  type: regex
  pattern: '\b\d{1,3}%\s*(off|discount|sale)\b'
  case_sensitive: false
```

**Important:**
- Fynx uses RE2 (no backtracking) for safety
- No lookahead/lookbehind support
- Always test patterns thoroughly

## Severity Levels

Choose severity based on business impact:

| Level | Use When |
|-------|----------|
| `info` | Informational only, no action needed |
| `low` | Minor quality issue, may review later |
| `medium` | Moderate concern, should review |
| `high` | Significant issue, requires attention |
| `critical` | Severe violation, immediate action |

## Path Hierarchy

Paths create a hierarchical taxonomy. Use dots to separate levels:

```yaml
rules:
  - id: abuse-threat-001
    path: abuse.threat.physical
    # ...
  - id: abuse-threat-002
    path: abuse.threat.verbal
    # ...
  - id: abuse-harassment-001
    path: abuse.harassment
    # ...
```

This creates:
- `abuse`
- `abuse.threat`
- `abuse.threat.physical`
- `abuse.threat.verbal`
- `abuse.harassment`

Benefits:
- Group related issues
- Aggregate by parent category
- Configure actions per branch

## Best Practices

### 1. Use Descriptive IDs

```yaml
# Good
- id: spam-crypto-investment-scam

# Bad
- id: rule-47
```

### 2. Write Clear Rationales

The rationale appears in evidence. Make it useful for reviewers:

```yaml
# Good
rationale: Contains cryptocurrency investment scam patterns

# Bad
rationale: Crypto stuff
```

### 3. Prefer Specific Over Broad

```yaml
# Good - specific pattern
pattern: '\b(bitcoin|ethereum|crypto)\s+investment\b'

# Bad - too broad, false positives
pattern: '\bcrypto\b'
```

### 4. Test Edge Cases

Before deploying, test with:
- Empty text
- Very long text
- Unicode/emoji
- Mixed case
- Partial matches

### 5. Version Your Packs

Use semantic versioning:
- Major: Breaking changes (removed rules, changed paths)
- Minor: New rules, new features
- Patch: Bug fixes, pattern improvements

### 6. Document Changes

Keep a changelog in pack comments:

```yaml
# Changelog:
# 1.1.0 - Added crypto scam rules
# 1.0.1 - Fixed false positive in discount pattern
# 1.0.0 - Initial release
```

## Disabling Rules

Temporarily disable a rule without removing it:

```yaml
- id: experimental-rule
  path: test.experimental
  severity: low
  rationale: Testing new pattern
  type: regex
  pattern: 'test'
  enabled: false  # Rule is skipped during compilation
```

## Testing Packs

### Compile and Inspect

```bash
# Compile
./bin/fynx pack build my-pack.yaml -o test-pack --key fynx.key

# Inspect compiled output
./bin/fynx pack inspect test-pack.json
```

### Test Against Sample Content

```bash
# Start server with test pack
FYNX_PACKS_DIR=. ./bin/fynx-server &

# Test classification
curl -s -X POST http://localhost:8080/classify \
  -d '{"text": "your test content"}' | jq

# Include matched text for debugging
curl -s -X POST http://localhost:8080/classify \
  -d '{"text": "test", "include_matched_text": true}' | jq
```

## Common Patterns

### Email Detection

```yaml
- id: contact-email
  path: contact.email
  severity: low
  rationale: Email address detected
  type: regex
  pattern: '\b[\w\.\-]+@[\w\.\-]+\.\w{2,}\b'
```

### Phone Number Detection

```yaml
- id: contact-phone
  path: contact.phone
  severity: low
  rationale: Phone number detected
  type: regex
  pattern: '\b(\+\d{1,3}[\s\-]?)?\(?\d{3}\)?[\s\-]?\d{3}[\s\-]?\d{4}\b'
```

### URL Detection

```yaml
- id: content-url
  path: content.url
  severity: info
  rationale: URL detected
  type: regex
  pattern: '\bhttps?://[\w\-\.]+\.[a-z]{2,}(/[\w\-\./?%&=]*)?\b'
```

### ALL CAPS Detection

```yaml
- id: quality-shouting
  path: quality.formatting.caps
  severity: low
  rationale: Excessive capitalization (shouting)
  type: regex
  pattern: '\b[A-Z]{5,}\b'
```

### Repeated Characters

```yaml
- id: quality-repetition
  path: quality.spam.repetition
  severity: medium
  rationale: Excessive character repetition
  type: regex
  pattern: '(.)\1{4,}'
```
