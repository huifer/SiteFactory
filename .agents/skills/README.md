# SiteFactory skills layout

Two skill locations exist with different roles — do not duplicate content between them:

- **`.agents/skills/`** (canonical, tracked in git): the 15 `sf-*` workflow skills loaded by the Pi task executor. Each task prompt embeds its required skill's full SKILL.md. Edit these.
- **`docs/skills/`** (short prose summaries): human-readable workflow overviews for contributors. Keep them minimal and point back to `.agents/skills/` for the contract.

The canonical runtime integration is the project-local Pi extension at
`.pi/extensions/sitefactory.ts`. It registers deterministic scoring, gates,
planning, task and provider-status tools and invokes the `sitefactory` CLI
through environment configuration.

## Project-local build skills

The `.agents/skills/` directory is the portable, project-scoped skill set used
by Pi task execution:

- `sf-sitefactory` — end-to-end product-to-site workflow router
- `sf-research` — evidence-backed product/market/keyword/domain research
- `sf-decision` — deterministic score and hard-gate decision
- `sf-plan` — plan package and executable build-task DAG
- `sf-stack-selector` — Astro/TanStack Start selection
- `sf-visual-direction` — visual system and responsive design contract
- `sf-content-model` — typed content and route model
- `sf-implementation` — production Astro/TanStack implementation
- `sf-seo-structured-data` — metadata, JSON-LD, sitemap, robots and llms.txt
- `sf-performance-assets` — asset pipeline, runtime and Core Web Vitals
- `sf-quality-gate` — release quality gate, placeholder scan and evidence report
- `sf-release` — preview, production, rollback and post-launch checks
- `sf-task-orchestrator` — dependency-aware task execution
- `sf-build` — safe Pi execution contract
- `sf-lifecycle-review` — 30/60/90/180-day review

The task executor embeds the required skill into every task prompt and blocks
a task when its upstream dependency is not `done`.