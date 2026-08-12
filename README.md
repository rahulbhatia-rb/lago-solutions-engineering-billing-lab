# Lago Solutions Engineering Billing Lab

Independent proof-of-concept inspired by Lago's public Solutions Engineer role and open-source billing platform.

This is not a clone of Lago. It is a lightweight **prospect evaluation lab** showing how a Solutions Engineer can translate a prospect's pricing model and integration constraints into:

- a concrete pricing configuration
- sample usage events
- invoice calculations
- webhook/API integration checks
- implementation risks
- a concise technical/commercial debrief

The goal is to make technical evaluations repeatable without turning every deal into bespoke engineering.

## Why this maps to Lago's SE role

The role calls for technical discovery, bespoke demos, cloud trials, API-level workarounds, implementation ownership, billing/pricing curiosity, clear deal debriefs, and internal tooling/automation. This repo models that workflow directly.

## Demo workflow

```text
Prospect discovery
      |
      v
pricing + event contract
      |
      v
billing lab
  |       |       |
meter   invoice   webhook
  |       |       |
  +-------+-------+
          |
          v
technical result
          |
          v
deal / implementation debrief
```

## Run locally

```bash
go test ./...
go vet ./...
go run ./cmd/lab -scenario examples/ai-api-hybrid.json
```

## Example scenario

A prospect sells an AI API with a €2,000 monthly platform fee, 10 million tokens included, €0.15 per extra 1,000 tokens, month-end invoicing, and webhook notification after invoice finalization. The lab accepts the model as JSON, calculates a representative invoice, and produces an implementation debrief.

## What a Solutions Engineer should be able to answer

1. Can Lago model this pricing?
2. What events must the customer send?
3. What should the metric/aggregation semantics be?
4. What integration risks exist?
5. What product gaps or workarounds need validation?
6. What should the AE/founder team know before the next call?

## Repository layout

```text
cmd/lab/                  demo CLI
internal/billing/         pricing/metering calculation
internal/debrief/         prospect implementation analysis
examples/                 customer scenarios
scripts/                  demo automation
docs/discovery.md         technical discovery framework
docs/demo-runbook.md      bespoke demo workflow
docs/deal-debrief.md      written debrief format
docs/implementation.md    onboarding checklist
.github/workflows/        CI
```

## Disclaimer

Independent proof-of-work based only on Lago's public product and job description.
