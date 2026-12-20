---
name: sf-sitefactory
description: Use when running an end-to-end SiteFactory website opportunity workflow, from research and deterministic decision through planning, task execution, visual/technical website construction, quality assurance, release, and lifecycle review.
---

# SiteFactory End-to-End Website Factory

## Overview

Orchestrate the complete product-to-live-site pipeline while keeping each specialist skill focused. This skill chooses the phase and enforces global boundaries; it does not duplicate every specialist checklist.

## When to Use

- A user wants to select a product and then automatically build the website.
- The full workflow needs to run from research through release and review.
- A SiteFactory project is being moved to the next phase.
- You need to decide which specialist skill owns a task.

## Phase Router

| Phase | Entry condition | Primary skill | Exit condition |
|---|---|---|---|
| research | idea/product candidate | sf-research | evidence stored, uncertainties visible |
| decision | research evidence available | sf-decision | GO/CONDITIONAL/NO_GO from deterministic tools |
| plan | GO or approved CONDITIONAL | sf-plan | plan artifacts + valid task DAG |
| design | plan exists | sf-visual-direction + sf-content-model | visual/content contracts approved |
| build | design contracts exist | sf-implementation | selected stack scaffolded and routes implemented |
| SEO | pages exist | sf-seo-structured-data | metadata/schema/sitemap/robots validated |
| performance | pages exist | sf-performance-assets | asset/runtime budgets checked |
| QA | SEO + performance complete | sf-quality-gate | no BLOCK, evidence report |
| release | QA passes | sf-release | preview/production plan and rollback |
| lifecycle | site launched | sf-lifecycle-review | conservative review recommendation |

## Global Rules

- Pi is the only agent executor.
- Scoring and gate decisions remain deterministic and provider-independent.
- Missing provider credentials produce `not_configured`, never fabricated data.
- Never publish production without explicit user approval.
- Never commit credentials, databases, generated binaries, `node_modules` or machine-specific paths.
- A failed or unfinished dependency blocks downstream tasks.
- Visual quality and technical correctness are both release requirements.

## Standard Flow

### 1. Prepare

- Confirm project, product, domain, market, language and business model.
- Link the selected product/domain to the project.
- Review evidence freshness and missing hard-gate inputs.

### 2. Decide

- Run deterministic Product, Domain, Site and Final Score.
- Run hard gates.
- If NO_GO, return to research. If CONDITIONAL, identify the condition and owner.

### 3. Plan

- Generate the plan package.
- Select Astro or TanStack Start deterministically.
- Create the phase-level task DAG.

### 4. Execute

- Run only tasks whose dependencies are done.
- Load the task's required skill.
- Apply changes inside the workspace.
- Run phase-specific checks and record evidence.

### 5. Quality and Release

- Run SEO and performance in parallel after pages.
- Run the full quality gate.
- Prepare preview, production approval, rollback and post-launch checks.

### 6. Review

- Collect GSC/Bing/manual metrics on review nodes.
- Apply the conservative lifecycle rules.

## Decision Points

Ask the user only when an explicit approval or missing business decision changes the result:

- release to production
- override the deterministic stack decision
- accept a CONDITIONAL decision
- provide brand assets or approve generated imagery
- configure a production provider/credential

Do not ask for details already stored in the project records.

## Common Mistakes

| Mistake | Fix |
|---|---|
| Jump directly from product to code | Complete research and decision phases |
| Model chooses the score or stack silently | Use deterministic tools/planner |
| Build tasks ignore dependencies | Use sf-task-orchestrator |
| Visual design is postponed until QA | Define it before implementation |
| Schema is hand-copied per page | Derive it from typed content |
| Missing provider becomes a pass | Report `not_configured` |
| “Build” includes production publish | Separate release from build |

## Testing

### Pressure Scenarios

1. Static affiliate review product
   - Expected baseline: Astro → visual/content → pages → SEO/performance → QA → release.
2. Authenticated SaaS product
   - Expected baseline: TanStack Start → server route contract → application states → release.
3. High score with failed trademark gate
   - Expected baseline: NO_GO; no build tasks.

## Verification Checklist

- [ ] Research evidence is stored with provenance.
- [ ] Deterministic decision and gates are recorded.
- [ ] Plan and stack decision are coherent.
- [ ] Task DAG respects dependencies and required skills.
- [ ] Visual, implementation, SEO, performance and QA artifacts exist.
- [ ] Release has explicit approval and rollback.
- [ ] Lifecycle reviews use measured data only.
