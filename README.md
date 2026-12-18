# SiteFactory

Local-first website opportunity, domain and launch decision engine powered by **Go + React + SQLite + Pi RPC**.

SiteFactory helps you move from:

```text
idea → evidence → product score → domain match → site score → gate decision → plan → Pi build task → lifecycle review
```

The project is designed to be self-hosted and open source. It does not require a hosted database or a mandatory third-party API.

## What is implemented

- Deterministic Product, Domain and Site scoring from versioned YAML rules.
- Hard gates that can veto a high numerical score.
- Product × domain many-to-many matching model.
- Evidence records with `VERIFIED`, `ESTIMATED`, `AI_JUDGMENT`, `MISSING` and `STALE` states.
- SQLite storage with migrations created at startup.
- Provider boundary with safe `not_configured` responses:
  - CSV/manual offline input.
  - RDAP domain lookup.
  - Wayback history lookup.
  - Google Search Console performance adapter.
  - Bing Webmaster performance adapter.
  - Explicit Google Ads and Amazon adapter boundaries for credentials/API-specific integration.
- Lifecycle state machine: Idea → Research → Approved → Building → Launched → Growth → Scale/Hold/Kill.
- 30/60/90/180 day review nodes and conservative recommendations.
- Pi RPC task execution with:
  - `agent_settled` completion handling.
  - structured JSON result extraction.
  - safe workspace file application.
  - command allowlist.
  - acceptance command execution.
  - retry and execution logs.
- REST API and OpenAPI description.
- React UI for dashboard, products, domains, matching, evaluation, Pi workspace and settings.
- Docker, GitHub Actions, environment configuration, SQLite backup command and tests.

## Quick start

### Local development

Requirements:

- Go 1.22+
- Node.js 20+
- Pi installed and available as `pi` if agent execution is needed

```bash
cp .env.example .env
make test
make build
make run-api
```

The API starts at `http://localhost:8080`. Start the frontend separately:

```bash
cd web
npm install
npm run dev
```

The Vite UI starts at `http://localhost:5173`.

### Docker

```bash
docker compose up --build
```

- API: `http://localhost:8080`
- UI: `http://localhost:5173`

Pi execution is disabled in the container unless you provide a Pi binary and configure a compatible runtime. The scoring and provider-status API remains usable without Pi.

## CLI

```bash
# Deterministic scoring
./bin/sitefactory score product --json '{"search_volume":60000,"trend_direction":"rising","cpc":2.5,"affiliate_commission_pct":8,"product_price":350,"keyword_difficulty":20,"serp_big_brands":30,"supply_availability":9,"mvp_effort_days":5,"content_pages_estimate":150,"market_countries":4,"payback_months":5}'

# Gate decision
./bin/sitefactory gates --json '{"has_product":true,"business_model":"Affiliate","domain_ownership":"owned","domain_registered":true,"trademark_risk":false,"history_status":"clean","expected_market":"Global","project_market":"US","has_verified_kw":true}'

# Start API
./bin/sitefactory serve

# Generate a plan after storing a project, product and domain
./bin/sitefactory plan --project 1 --product 1 --domain 1 --out ./exports/project-1-plan

# Generate Pi task files
./bin/sitefactory tasks --project 1 --plan ./exports/project-1-plan --out ./tasks

# Backup SQLite
./bin/sitefactory-backup --db ./data/sitefactory.db --out ./backups/sitefactory.db

# API description
./bin/sitefactory openapi > docs/openapi.yaml
```

## Configuration

All runtime configuration uses `SITEFACTORY_*` variables. See [.env.example](.env.example).

Provider credentials are never committed. A provider that is disabled or missing required credentials returns `not_configured`; SiteFactory never turns a missing external value into a fabricated metric.

## Pi integration

The canonical project-local extension is [.pi/extensions/sitefactory.ts](.pi/extensions/sitefactory.ts). It registers tools for deterministic scoring and provider status. The Go server starts Pi with:

```text
pi --mode rpc --no-session
```

Use a custom Pi binary or arguments with:

```bash
export SITEFACTORY_PI_BINARY=/path/to/pi
export SITEFACTORY_PI_ARGS='--mode rpc --no-session --extension .pi/extensions/sitefactory.ts'
```

The extension runs with the same OS permissions as Pi. Review it before enabling Pi execution in an environment that contains sensitive files.

## API

The API is documented in [docs/openapi.yaml](docs/openapi.yaml). Important endpoints:

- `GET /healthz`
- `GET /api/v1/provider-status`
- `GET|POST /api/v1/projects`
- `POST /api/v1/projects/{id}/transition`
- `POST /api/v1/projects/{id}/metrics`
- `GET /api/v1/projects/{id}/lifecycle`
- `POST /api/v1/domains/import`
- `POST /api/v1/domains/{domain}/lookup`
- `POST /api/v1/research/keywords`
- `POST /api/v1/score/{product|domain|site}`
- `POST /api/v1/gates`
- `GET /api/v1/tasks`
- `POST /api/v1/tasks/{id}/run`

## Rules

Rules live in `backend/rules/`:

- `product.yaml`
- `domain.yaml`
- `site.yaml`
- `hard-gates.yaml`
- `matching.yaml`
- `thresholds.yaml`

The scoring engine is deterministic. Pi and external providers may supply evidence or explanations, but they do not calculate the score.

## Project layout

```text
backend/
  cmd/sitefactory/          CLI + API server
  cmd/sitefactory-backup/   SQLite backup utility
  internal/config/          environment configuration
  internal/providers/       provider interfaces and adapters
  internal/scoring/         deterministic scoring and gates
  internal/lifecycle/       state machine and review recommendations
  internal/piagent/         Pi RPC client and task executor
  internal/server/          REST API and OpenAPI
  internal/store/           SQLite schema and repositories
  rules/                    versioned scoring policy
web/                        React + Vite UI
.pi/extensions/             project-local Pi extension
.github/workflows/          CI
scripts/                    repository checks
```

## Contributing

1. Fork the repository and create a focused branch.
2. Run `make check` before opening a pull request.
3. Add tests for scoring, lifecycle, provider parsing or task execution changes.
4. Do not commit credentials, databases, generated binaries or machine-specific paths.
5. Do not claim external data is verified unless the provider response and collection metadata are stored.

See [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md) and [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

## License

MIT. See [LICENSE](LICENSE).
