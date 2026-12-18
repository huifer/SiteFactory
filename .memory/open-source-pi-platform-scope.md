---
name: open-source-pi-platform-scope
description: SiteFactory is being prepared as a public open-source Go + React platform whose agent execution is Pi-only; external providers are optional and must report unconfigured state instead of fabricating data.
type: decision
---

## Why

The project will be published on GitHub as an open-source SiteFactory. The requested missing capabilities are being filled as a deployable foundation: provider interfaces and safe adapters, Pi task execution, lifecycle review, and engineering operations.

## How to apply

- Keep Pi as the only agent executor. Do not add Codex as a runtime dependency.
- Keep scoring deterministic and independent from providers or model output.
- Provider credentials and endpoints come from environment variables or configuration; absent credentials must produce an explicit `not_configured` result.
- Never commit databases, node_modules, generated binaries, provider credentials, or machine-specific paths.
- Treat API adapters as optional: CSV/manual adapters remain usable without credentials.

## Related

[[sitefactory-scoring-engine]]
