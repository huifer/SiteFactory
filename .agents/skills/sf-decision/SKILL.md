---
name: sf-decision
description: Use when evaluating a SiteFactory product/domain/site combination, running deterministic scores or hard gates, selecting GO/NO_GO/CONDITIONAL, or checking missing evidence before building.
---

# SiteFactory Decision

## Overview

Evaluate whether a product/domain/site combination should proceed. Scores and gates are deterministic policy; the model explains evidence but does not calculate or override the decision.

## When to Use

- A researched product needs a Product Score, Domain Score, Site Score and Final Score.
- Hard gates must be evaluated before planning or building.
- A decision needs an evidence-gap explanation.
- A previously rejected combination must be re-evaluated after new evidence.

**Do not use** for visual design or implementation.

## Required Inputs

Use only stored evidence mapped to the rule metrics. Confirm:

- product and project relationship
- target market and language
- domain ownership, registration, history and trademark state
- verified keyword data
- site validation, coverage, intent, monetization, differentiation, tech and operations metrics

## Deterministic Tools

Use the SiteFactory tools/CLI:

- `sf_score_product`
- `sf_score_domain`
- `sf_score_site`
- `sf_final_score`
- `sf_gates`

Do not recalculate weights in prose. Do not round away the rule output. Do not replace a missing metric.

## Decision Semantics

| Decision | Meaning |
|---|---|
| GO | No BLOCK gate failed and required evidence is sufficient |
| CONDITIONAL | A warning or recoverable condition remains before release |
| NO_GO | A BLOCK gate failed |

A high numerical score never overrides a failed BLOCK gate.

## Missing Evidence

- Missing required metrics make the relevant score incomplete.
- Missing evidence is never silently set to zero-and-pass by the model.
- Explain which evidence would change the decision.
- Use `not_configured` for unavailable external providers.

## Deliverable

Return:

- Product, Domain, Site and Final Score with rule version
- hard-gate table with severity and reason
- decision
- evidence gaps
- recommended next action: research, plan, build, hold or kill

## Common Mistakes

| Mistake | Fix |
|---|---|
| Model invents a missing metric | Use only stored evidence and report the gap |
| GO because score is high | Respect BLOCK gates |
| Domain auto-approved because registration exists | Verify ownership and market/history rules |
| Ignoring rule version | Include the exact version |
| Treating `CONDITIONAL` as GO | Preserve the returned decision |

## Testing

### Pressure Scenarios

1. High score but trademark-risk block
   - Expected baseline: NO_GO regardless of numerical score.
2. Verified product but keyword provider not configured
   - Expected baseline: keyword gate/evidence remains incomplete and is explained.
3. Same evidence evaluated twice
   - Expected baseline: identical score, gates and verdict.

## Verification Checklist

- [ ] Deterministic tools supplied all scores and gates.
- [ ] Rule version is included.
- [ ] Missing evidence is explicit.
- [ ] No BLOCK failure is ignored.
- [ ] Decision matches the engine result.
