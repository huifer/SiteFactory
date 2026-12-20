---
name: sf-stack-selector
description: Use when choosing or changing the production web framework, rendering runtime, hosting model, or content architecture for a SiteFactory project; triggers on Astro, TanStack Start, static output, SSR, islands, Cloudflare Pages, and Workers decisions.
---

# SiteFactory Stack Selector

## Overview

Choose the smallest production architecture that satisfies the selected product's behavior. The SiteFactory planner writes the deterministic decision to `stack-decision.json`; preserve that decision unless the user explicitly authorizes an override.

## When to Use

- A project needs a framework decision before scaffolding.
- A plan currently hard-codes Astro but the product is an authenticated application.
- A framework override is requested.
- An existing implementation needs its rendering and hosting boundary documented.

**Do not use** for visual design, page implementation, or SEO markup.

## Decision Rules

| Product shape | Framework | Rendering | Hosting |
|---|---|---|---|
| Content, review, guide, directory, affiliate, advertising, lead-gen SEO site | Astro | Static by default; optional islands | Cloudflare Pages |
| SaaS, dashboard, account, marketplace, CRM, subscription, realtime or workflow app | TanStack Start | Server-rendered routes; selective hydration | Cloudflare Workers |

If both content and application signals exist, keep the public content shell static and isolate the application surface. Ask for confirmation before introducing a second runtime.

## Implementation

1. Read `stack-decision.json`, `technical-spec.md`, and the product/project records.
2. Confirm framework, rendering, hosting, content source, search and test strategy.
3. Record rejected alternatives and explicit trade-offs.
4. Write `docs/sitefactory/stack-decision.md` and `docs/sitefactory/site-architecture.md`.
5. Do not add a framework not named by the decision.

## Required Boundaries

- Astro: do not hydrate whole pages by default. Use an island only for measured interactive behavior.
- TanStack Start: do not make every route client-only. Keep loaders/server functions explicit.
- External APIs: absent credentials return `not_configured`; never fabricate responses.
- Secrets: environment variables only.

## Common Mistakes

| Mistake | Fix |
|---|---|
| Choosing Astro because it is fashionable | Choose from product behavior and runtime needs |
| Choosing TanStack Start for a static content catalog | Use static generation and optional islands |
| Mixing Astro and TanStack in one app | Choose one primary runtime; isolate the other behind a boundary |
| Changing the framework during implementation | Update the decision artifact first, then rebuild the plan |

## Testing

### Pressure Scenarios

1. Static review site with a search box
   - Expected baseline: Astro with a small search island.
2. SaaS with authentication and a billing portal
   - Expected baseline: TanStack Start with server functions and explicit auth boundaries.
3. Public content site plus authenticated dashboard
   - Expected baseline: one primary runtime plus a documented boundary; no accidental framework mixing.

## Verification Checklist

- [ ] Decision is deterministic for the same inputs.
- [ ] Framework, rendering, hosting and content source are explicit.
- [ ] Rejected alternative and trade-off are documented.
- [ ] No second framework was introduced without approval.
