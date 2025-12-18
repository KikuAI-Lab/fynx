# Introduction

## What is Fynx?

Fynx is a deterministic, pattern-based content classification engine designed for Trust & Safety teams, content moderation platforms, and compliance systems. Unlike ML-based classifiers, Fynx provides:

- **100% Deterministic Results** - Same input always produces the same output
- **Full Explainability** - Every classification includes evidence with exact text spans
- **Audit Trail** - Complete version tracking for compliance requirements
- **Sub-10ms Latency** - Blazing fast classification at scale
- **No Training Required** - Rule-based approach, no ML models to train

## Use Cases

### Content Moderation
Detect spam, abuse, harassment, and policy violations in user-generated content.

### Marketplace Trust & Safety
Classify product listings, reviews, and seller communications for fraud and policy compliance.

### Comment/Review Analysis
Analyze sentiment indicators, quality signals, and spam patterns in feedback.

### Compliance Screening
Screen content against regulatory requirements with auditable evidence.

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────┐
│                        Fynx Server                          │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐  │
│  │  REST API   │  │  Dashboard  │  │  Prometheus Metrics │  │
│  └──────┬──────┘  └──────┬──────┘  └──────────┬──────────┘  │
│         │                │                     │             │
│         └────────────────┼─────────────────────┘             │
│                          │                                   │
│                   ┌──────▼──────┐                            │
│                   │   Engine    │                            │
│                   │  Classifier │                            │
│                   └──────┬──────┘                            │
│                          │                                   │
│         ┌────────────────┼────────────────┐                  │
│         │                │                │                  │
│    ┌────▼────┐     ┌─────▼─────┐    ┌─────▼─────┐           │
│    │  Regex  │     │  Keyword  │    │  Keyword  │           │
│    │ Matcher │     │   Token   │    │ Substring │           │
│    └─────────┘     └───────────┘    └───────────┘           │
│                                                              │
├─────────────────────────────────────────────────────────────┤
│                      Policy Packs                            │
│  ┌─────────┐  ┌─────────┐  ┌─────────┐  ┌─────────────────┐ │
│  │  spam   │  │  abuse  │  │ quality │  │  custom packs   │ │
│  │ @1.0.0  │  │ @1.0.0  │  │ @1.0.0  │  │    @x.y.z       │ │
│  └─────────┘  └─────────┘  └─────────┘  └─────────────────┘ │
└─────────────────────────────────────────────────────────────┘
```

## Core Concepts

### Policy Packs
Versioned, signed bundles of classification rules. Each pack targets a specific domain (spam, abuse, quality).

### Rules
Individual classification patterns with:
- **Path** - Hierarchical label (e.g., `spam.promotional.discount`)
- **Type** - Pattern matcher (regex, keyword_token, keyword_substring)
- **Severity** - Impact level (info, low, medium, high, critical)
- **Rationale** - Human-readable explanation

### Labels
Classification results with hierarchical paths and severity levels.

### Evidence
Detailed match information including:
- Exact text spans (Unicode codepoint offsets)
- Rule ID and rationale
- Pack ID and version

## Why Not ML?

| Aspect | Fynx (Rule-based) | ML Classifiers |
|--------|-------------------|----------------|
| Determinism | ✅ 100% reproducible | ❌ May vary |
| Explainability | ✅ Exact evidence | ❌ Black box |
| Latency | ✅ <10ms | ⚠️ 50-500ms |
| Auditability | ✅ Version controlled | ❌ Model drift |
| Updates | ✅ Instant rule deploy | ❌ Retrain required |
| Edge cases | ✅ Precise control | ❌ Unpredictable |

## Getting Started

1. [Quick Start Guide](./quickstart.md) - Get running in 5 minutes
2. [Installation](./installation.md) - Detailed setup instructions
3. [API Reference](./api-reference.md) - Complete API documentation
