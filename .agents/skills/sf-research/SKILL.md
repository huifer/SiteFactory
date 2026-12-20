---
name: sf-research
description: Use when researching products, markets, keywords, competitors, domains, or demand evidence for SiteFactory; triggers on product discovery, market analysis, keyword demand, SERP evidence, domain history, trademark risk, and evidence collection.
---

# SiteFactory Research

## Overview

Collect decision-grade evidence with explicit provenance. Research prepares the product/domain decision; it must not become a source of fabricated certainty.

## When to Use

- A product candidate needs demand and market validation.
- Keyword volume, CPC, competition or intent must be collected.
- Competitor, domain, history or trademark evidence is needed.
- A SiteFactory provider needs to be queried or integrated.

**Do not use** for visual design or website implementation.

## Evidence Contract

Every external value must be stored with:

- metric and value
- unit
- source/provider
- market and language
- confidence
- verification status: `VERIFIED`, `ESTIMATED`, `AI_JUDGMENT`, `MISSING`, or `STALE`
- collection timestamp

## Provider Rules

- Query only configured providers.
- A disabled provider or missing credential returns `not_configured`.
- Do not replace missing data with model estimates.
- Preserve raw provider response and metadata in the provider run.
- External metrics are only `VERIFIED` when a provider response and collection metadata are stored.

## Research Sequence

1. Define the product category, market, language and business model.
2. Collect keyword demand and intent evidence.
3. Map competitors from actual SERP evidence.
4. Verify available supply and monetization terms.
5. Check domain ownership, history and trademark risk through appropriate providers.
6. Store evidence and compute deterministic scores/gates with SiteFactory tools.
7. Present uncertainty explicitly.

## Deliverable

Produce a research summary containing:

- product and audience definition
- market/language scope
- verified demand evidence table
- competitor/SERP evidence table
- domain evidence table
- monetization assumptions and missing terms
- confidence and freshness by claim
- recommended next decision, not an unsupported certainty

## Common Mistakes

| Mistake | Fix |
|---|---|
| Treat model knowledge as search-volume evidence | Label as `AI_JUDGMENT` or omit |
| Mark every sourced value `VERIFIED` | Verify provider response and metadata |
| Ignore market/language boundaries | Scope every metric |
| Hide unavailable providers | Report `not_configured` |
| Use competitor traffic estimates as facts | Use source-labeled estimates only |
| Generate a domain decision without ownership evidence | Run required provider/manual checks |

## Testing

### Pressure Scenarios

1. GSC credentials absent
   - Expected baseline: performance provider is `not_configured`; no fabricated impressions.
2. Keyword tool returns a country-specific result
   - Expected baseline: market and language are stored with the result.
3. Domain RDAP is unavailable
   - Expected baseline: ownership remains unchecked and the gate does not silently pass.

## Verification Checklist

- [ ] Every metric has source, market, language and verification state.
- [ ] Raw provider responses are retained where available.
- [ ] Missing providers are explicit.
- [ ] Scores use stored evidence through deterministic tools.
- [ ] Uncertainty and freshness are visible.
