# SiteFactory skills

The canonical runtime integration is the project-local Pi extension at
`.pi/extensions/sitefactory.ts`. It registers deterministic scoring and
provider-status tools and invokes the `sitefactory` CLI through environment
configuration.

Workflow guidance remains in `docs/skills/`.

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
- `sf-seo-structured-data` — metadata, JSON-LD, sitemap and robots
- `sf-performance-assets` — asset pipeline, runtime and Core Web Vitals
- `sf-quality-gate` — release quality gate and evidence report
- `sf-release` — preview, production, rollback and post-launch checks
- `sf-task-orchestrator` — dependency-aware task execution
- `sf-build` — safe Pi execution contract
- `sf-lifecycle-review` — 30/60/90/180-day review

The task executor loads the required skill before each phase and blocks a task
when its upstream dependency is not `done`.
