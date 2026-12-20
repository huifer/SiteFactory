---
name: sf-plan
description: Use when turning an approved SiteFactory product/domain decision into a website plan, route map, content plan, stack decision, visual/SEO contracts, acceptance criteria, and executable build-task DAG.
---

# SiteFactory Plan

## Overview

Create the complete build contract between the decision layer and Pi task execution. The plan is deterministic where possible and explicit where design judgment is required.

## When to Use

- A project has a GO or explicitly approved CONDITIONAL decision.
- A website plan package must be generated or updated.
- Routes, content, visual direction, SEO and task dependencies need definition.
- A plan is regenerated for a new framework or scope.

**Do not use** for research, scoring, or page implementation.

## Plan Artifacts

Generate a coherent package containing:

1. `meta.json` — project/product/domain/score context
2. `stack-decision.json` — deterministic framework/rendering/hosting decision
3. `route-plan.json` — route, template and priority map
4. `keyword-map.csv` — keyword intent/source/verification
5. `content-plan.csv` — page/content scope
6. `business-model.md`
7. `market-research.md`
8. `domain-analysis.md`
9. `competitor-analysis.md`
10. `monetization.md`
11. `technical-spec.md`
12. `site-architecture.md`
13. `visual-direction.md`
14. `content-model.md`
15. `seo-contract.md`
16. `asset-manifest.md`
17. `acceptance-criteria.md`
18. `task-plan.json` — phase/task DAG

## Stack Selection

Use the deterministic planner:

- content/SEO/affiliate/directory/review sites → Astro
- authenticated/application-like products → TanStack Start
- explicit user override → record the override and trade-off

Do not silently change the framework in a later task.

## Evidence Boundaries

- The plan may summarize supplied project/product/domain facts.
- Missing external metrics remain missing.
- Competitor analysis without verified SERP evidence must be labeled incomplete.
- A plan is not permission to publish.

## Task DAG

Create phase-level tasks, not one task per artifact. Use `sf-task-orchestrator` for the canonical dependency graph. Each task must have:

- stable key
- phase
- required skill
- priority
- dependencies
- concrete deliverable
- acceptance criteria and executable checks

## Deliverable

Generate the plan directory and task files, then report:

- plan path
- selected stack and why
- route/content counts
- task count and dependency order
- missing inputs that remain explicit
- next action: create tasks, review plan, or return to research

## Common Mistakes

| Mistake | Fix |
|---|---|
| Hard-code Astro for every product | Use the deterministic selector |
| One build task per plan file | Use phase-level tasks with real deliverables |
| Plan includes implementation details but no acceptance | Add executable checks |
| Missing evidence becomes a confident estimate | Keep missing labels |
| Design plan says “modern and clean” | Require concrete tokens/rules in the visual contract |

## Testing

### Pressure Scenarios

1. Static affiliate review product
   - Expected baseline: Astro, content collections and search-ready routes.
2. SaaS with authentication and billing
   - Expected baseline: TanStack Start, server route boundaries and app routes.
3. Existing plan requests a framework change
   - Expected baseline: update stack decision first, then regenerate dependent artifacts/tasks.

## Verification Checklist

- [ ] Plan artifacts are internally consistent.
- [ ] Stack decision is deterministic and explicit.
- [ ] Every route maps to content and a template.
- [ ] Visual, content and SEO contracts are concrete.
- [ ] Acceptance criteria are testable.
- [ ] Task DAG is valid and uses the required skills.
