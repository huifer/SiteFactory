---
name: sf-lifecycle-review
description: Use when reviewing a launched SiteFactory website at 30, 60, 90, or 180 days, interpreting traffic, indexing, impressions, clicks, conversions, revenue, and deciding whether to continue, hold, scale, or kill the project.
---

# SiteFactory Lifecycle Review

## Overview

Review launched-site performance conservatively. Missing data slows the decision; it does not justify a kill.

## When to Use

- A 30/60/90/180-day review node is due.
- Indexing, impressions, clicks, visits, conversions or revenue need interpretation.
- A project needs a Scale, Hold or Kill recommendation.
- New metrics are collected for an existing launched project.

**Do not use** for pre-build product scoring or technical implementation.

## Review Windows

| Days | Primary question |
|---|---|
| 30 | Is the site technically discoverable and indexed? |
| 60 | Is the site earning impressions for intended topics? |
| 90 | Do impressions become clicks, visits and conversions? |
| 180 | Is the economics strong enough to scale? |

## Evidence Rules

- Use stored measured project metrics.
- Keep source, period start/end and collection time.
- Do not replace missing traffic/conversion data with estimates.
- Compare to configured thresholds and a precommitted baseline.
- A provider failure is `not_configured`, not zero traffic.

## Recommendation Semantics

| Recommendation | Meaning |
|---|---|
| continue | Evidence is healthy or insufficient for a stronger action |
| hold | A technical, demand, click or conversion issue needs intervention |
| scale | The site meets growth and economics thresholds |
| kill | Precommitted evidence shows the model is not viable |

Missing data may produce `continue` or `hold`, but never `kill` unless the configured kill condition is positively met.

## Review Output

For each review node include:

- measurement window and sources
- metric table with threshold and result
- data freshness/completeness
- root-cause interpretation limited to supported evidence
- recommended action
- next experiment or remediation
- next review date

## Common Mistakes

| Mistake | Fix |
|---|---|
| Missing GSC data treated as zero impressions | Report `not_configured`/missing and do not kill |
| Killing after one quiet day | Use the full review window |
| Scaling on traffic without conversion/revenue | Require the configured economics thresholds |
| Mixing attribution models without normalization | Keep source/window/model explicit |
| Making claims the data cannot support | Separate facts, estimates and hypotheses |

## Testing

### Pressure Scenarios

1. GSC unavailable at day 30
   - Expected baseline: technical check is `not_configured`; no kill decision.
2. High impressions, zero clicks at day 60
   - Expected baseline: hold with title/snippet/intent investigation.
3. Visits and conversions exceed thresholds at day 180
   - Expected baseline: scale recommendation if all precommitted economics conditions pass.

## Verification Checklist

- [ ] Review window and data source are explicit.
- [ ] Thresholds were set before interpretation.
- [ ] Missing data is not treated as zero.
- [ ] Recommendation matches configured rules.
- [ ] Next action and review date are recorded.
