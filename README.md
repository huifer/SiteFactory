<div align="center">

# SiteFactory

**Local-first website opportunity and launch decision engine**

**本地优先的网站机会与上线决策引擎**

[![CI](https://github.com/huifer/SiteFactory/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/huifer/SiteFactory/actions/workflows/ci.yml)
[![License](https://img.shields.io/github/license/huifer/SiteFactory)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![React](https://img.shields.io/badge/React-18-61DAFB?logo=react&logoColor=20232A)](https://react.dev/)
[![Vite](https://img.shields.io/badge/Vite-5-646CFF?logo=vite&logoColor=white)](https://vitejs.dev/)
[![SQLite](https://img.shields.io/badge/SQLite-embedded-003B57?logo=sqlite&logoColor=white)](https://sqlite.org/)
[![Docker](https://img.shields.io/badge/Docker-ready-2496ED?logo=docker&logoColor=white)](Dockerfile)
[![Pi RPC](https://img.shields.io/badge/Agent-Pi%20RPC-7C3AED)](.pi/extensions/sitefactory.ts)

[English](#english) · [中文](#中文) · [Quick start](#quick-start) · [快速开始](#快速开始)

</div>

> **Project tags / 项目标签**<br>
> `local-first` `self-hosted` `open-source` `website-opportunity` `domain-research` `decision-engine` `deterministic-scoring` `pi-rpc` `golang` `react` `sqlite`

> **Repository topics / GitHub Topics 建议**<br>
> `go` · `golang` · `react` · `vite` · `sqlite` · `docker` · `self-hosted` · `open-source` · `decision-engine` · `domain-research` · `product-research` · `pi-agent`

### Navigation / 导航

- [English](#english): product overview, setup, CLI, API, configuration, and contribution guide.
- [中文](#中文)：项目介绍、安装、CLI、API、配置和贡献指南。
- [Showcase / 案例演示](#showcase-case-study)
- [Quick start / 快速开始](#quick-start)
- [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · [OpenAPI](docs/openapi.yaml) · [License](LICENSE)

<a id="english"></a>

## English

SiteFactory is a local first website opportunity and launch decision engine built with Go, React, SQLite, and Pi RPC.

It turns an idea and its evidence into a repeatable decision flow:

```text
idea → evidence → product score → domain match → site score → gates → plan → Pi task → lifecycle review
```

SiteFactory is designed for self hosted and open source use. The core scoring workflow works without a hosted database or mandatory third party API credentials.

### Features

- Deterministic Product, Domain, and Site scoring driven by versioned YAML rules.
- Hard gates that can block an opportunity even when its numerical score is high.
- Product and domain many to many matching.
- Evidence records with `VERIFIED`, `ESTIMATED`, `AI_JUDGMENT`, `MISSING`, and `STALE` verification states.
- SQLite storage with startup migrations.
- Optional provider boundary with explicit `not_configured` responses when a provider is disabled or credentials are missing:
  - CSV and manual domain import.
  - RDAP domain lookup.
  - Internet Archive Wayback history lookup.
  - Google Search Console performance lookup.
  - Bing Webmaster performance lookup.
  - Google Ads and Amazon provider boundaries reserved for credential and API specific implementation.
- Lifecycle state machine:
  `Idea → Research → Approved → Building → Launched → Growth → Scale / Hold / Kill`.
- Scheduled 30, 60, 90, and 180 day review nodes with conservative recommendations.
- Pi RPC task execution with structured result extraction, safe workspace file application, command allowlists, acceptance checks, retries, and execution logs.
- REST API with an OpenAPI description.
- React UI for projects, products, domains, matching, evaluation, Pi tasks, and settings.
- Docker, GitHub Actions, environment based configuration, and SQLite backup support.

### Requirements

- Go 1.26 or newer.
- Node.js 20 or newer and npm.
- Pi installed as `pi` when Pi task execution is needed.
- Docker and Docker Compose are optional.

<a id="showcase-case-study"></a>

### Showcase: End-to-End Case Study

The following demonstrates a complete workflow from product research to Pi task dispatch using real data stored in SQLite.

**Case:** *Everclaw Pet Reviews* — an affiliate content site for **Automatic Cat Litter Box** in the US market, paired with domain **everclaw.com**.

#### 1. Evidence collected (VERIFIED / ESTIMATED)

| Metric | Value | Unit | Source | Verification |
|---|---:|---|---|---|
| `search_volume` | 60,000 | monthly searches | Keyword research export | VERIFIED |
| `trend_direction` | rising | direction | Trend snapshot | ESTIMATED |
| `cpc` | 2.5 | USD | Keyword research export | VERIFIED |
| `affiliate_commission_pct` | 8 | % | Affiliate program terms | VERIFIED |
| `product_price` | 350 | USD | Market sample median | ESTIMATED |
| `keyword_difficulty` | 20 | score (0–100, lower better) | Keyword research export | VERIFIED |
| `serp_big_brands` | 30 | % | SERP review | ESTIMATED |
| `supply_availability` | 9 | score (0–10) | Affiliate availability review | VERIFIED |
| `mvp_effort_days` | 5 | person-days | Implementation estimate | ESTIMATED |
| `content_pages_estimate` | 150 | pages | Content map estimate | ESTIMATED |
| `market_countries` | 4 | countries | Market expansion plan | ESTIMATED |
| `payback_months` | 5 | months | Unit economics estimate | ESTIMATED |
| `validation_score` | 88 | score | Manual + keyword research export | VERIFIED |
| `keyword_coverage` | 120 | keywords | Keyword map export | VERIFIED |
| `intent_clarity` | 90 | score | SERP intent review | ESTIMATED |
| `launch_page_count` | 24 | pages | Content plan | ESTIMATED |
| `monetization_score` | 86 | score | Affiliate program terms review | VERIFIED |
| `differentiation_score` | 82 | score | Competitor content gap analysis | ESTIMATED |
| `tech_score` | 92 | score | Astro + CF Pages estimate | VERIFIED |
| `operational_score` | 80 | score | Content operations plan | ESTIMATED |

#### 2. Deterministic scores (rules version `rules-v1-b8f0c3f5`)

| Dimension | Weight | Score | Verdict |
|---|---:|---:|---|
| **Product Score** | 40% | **88.4** | 强烈推荐 |
| **Domain Score** | 25% | **88.0** | 非常匹配 |
| **Site Score** | 35% | **94.8** | 可上线 |
| **Final Score** (P×0.4 + D×0.25 + S×0.35) | 100% | **90.5** | **GO** |

All three scores are `COMPLETE` (no missing metrics).

#### 3. Hard-gate evaluation

All 8 gates pass:

| Gate | Severity | Status | Detail |
|---|---|---|---|
| 有明确产品/用户需求 | BLOCK | PASS | 项目已关联产品 |
| 有可行商业模式 | BLOCK | PASS | 商业模式: Affiliate |
| 域名已注册且自有可控 | BLOCK | PASS | 域名自有且已注册 |
| 无重大商标冲突 | BLOCK | PASS | 无商标风险标记 |
| 无历史垃圾站风险 | WARN | PASS | 历史状态: clean |
| 无严重拼写歧义 | WARN | PASS | 拼写可接受 |
| 域名与目标市场/语言匹配 | WARN | PASS | 市场匹配 |
| 关键词数据存在（不允许 AI 编造） | BLOCK | PASS | 存在已验证关键词数据 |

**Decision: GO** — no BLOCK failures, zero WARNs.

#### 4. Generated planning package

```bash
./bin/sitefactory plan --project 1 --product 1 --domain 1 \
  --out docs/showcase/everclaw-plan
```

Output: `docs/showcase/everclaw-plan/` containing 12 artifacts:

| File | Description |
|---|---|
| `meta.json` | Project, product, domain, final score (90.5), tech stack (Astro, Cloudflare Pages, R2, Pagefind) |
| `route-plan.json` | 10 routes: home, reviews, best-list, review-detail, compare, guides, deals, about |
| `keyword-map.csv` | Initial keywords with intent, source, verification status |
| `content-plan.csv` | 3 MVP pages: best-list, review-detail, how-to guide |
| `business-model.md` | Affiliate model with commission validation |
| `market-research.md` | Target market, users, core need |
| `domain-analysis.md` | everclaw.com (.com, owned, clean history, Global) |
| `competitor-analysis.md` | Placeholder for verified SERP evidence |
| `monetization.md` | Affiliate terms, disclosure, stop condition |
| `technical-spec.md` | Astro, TypeScript strict, CF Pages, R2, Pagefind, JSON-LD |
| `acceptance-criteria.md` | 8 MVP acceptance checks |
| `site-architecture.md` | Home → Category → Review/Guide → Conversion |

#### 5. Pi task dispatch

```bash
./bin/sitefactory tasks --project 1 \
  --plan docs/showcase/everclaw-plan \
  --out docs/showcase/tasks
```

12 tasks created in `docs/showcase/tasks/1/` (one per plan artifact), each with:
- Agent: `pi`
- Skill: `sf-build`
- Acceptance: `go test ./...` + `npm run build`
- Status: `pending` → executed via Pi RPC

#### 6. Lifecycle & reviews

After a hypothetical launch (transition to `launched`), the scheduler automatically creates 4 review nodes:

| Node | Days | Recommendation logic |
|---|---:|---|
| `indexing_and_technical` | 30 | Hold if 0 indexed pages |
| `impressions_and_keywords` | 60 | Hold if impressions < 500 (configurable) |
| `traffic_and_conversion` | 90 | Hold if impressions > 0 but clicks = 0 |
| `scale_hold_kill` | 180 | Kill if visits < 50/mo; Scale if visits ≥ 50 + conversions/revenue > 0 |

Recommendations are **conservative**: missing data never triggers `kill`.

---

**Source data files** (committed for reproducibility):

- Evaluation JSON: [docs/showcase/everclaw-evaluation.json](docs/showcase/everclaw-evaluation.json)
- Plan result: [docs/showcase/everclaw-plan-result.json](docs/showcase/everclaw-plan-result.json)
- Plan meta: [docs/showcase/everclaw-plan/meta.json](docs/showcase/everclaw-plan/meta.json)
- Tasks: [docs/showcase/everclaw-tasks.json](docs/showcase/everclaw-tasks.json)

Run the full workflow yourself:

```bash
cp .env.example .env
make build
make run-api
# in another terminal:
cd web && npm ci && npm run dev
# then:
./bin/sitefactory eval --project 1 --product 1 --domain 1
./bin/sitefactory plan --project 1 --product 1 --domain 1 --out ./exports/project-1-plan
./bin/sitefactory tasks --project 1 --plan ./exports/project-1-plan --out ./tasks
```

#### UI Screenshots / 界面截图

| Dashboard | Products | Domains |
|---|---|---|
| ![Dashboard](docs/showcase/dashboard.png) | ![Products](docs/showcase/products.png) | ![Domains](docs/showcase/domains.png) |

| Matching | Evaluation | AI Workspace |
|---|---|---|
| ![Matching](docs/showcase/matching.png) | ![Evaluation](docs/showcase/evaluation.png) | ![AI Workspace](docs/showcase/ai-workspace.png) |

<a id="quick-start"></a>

### Quick start

The following demonstrates a complete workflow from product research to Pi task dispatch using real data stored in SQLite.

**Case:** *Everclaw Pet Reviews* — an affiliate content site for **Automatic Cat Litter Box** in the US market, paired with domain **everclaw.com**.

#### 1. Evidence collected (VERIFIED / ESTIMATED)

| Metric | Value | Unit | Source | Verification |
|---|---:|---|---|---|
| `search_volume` | 60,000 | monthly searches | Keyword research export | VERIFIED |
| `trend_direction` | rising | direction | Trend snapshot | ESTIMATED |
| `cpc` | 2.5 | USD | Keyword research export | VERIFIED |
| `affiliate_commission_pct` | 8 | % | Affiliate program terms | VERIFIED |
| `product_price` | 350 | USD | Market sample median | ESTIMATED |
| `keyword_difficulty` | 20 | score (0–100, lower better) | Keyword research export | VERIFIED |
| `serp_big_brands` | 30 | % | SERP review | ESTIMATED |
| `supply_availability` | 9 | score (0–10) | Affiliate availability review | VERIFIED |
| `mvp_effort_days` | 5 | person-days | Implementation estimate | ESTIMATED |
| `content_pages_estimate` | 150 | pages | Content map estimate | ESTIMATED |
| `market_countries` | 4 | countries | Market expansion plan | ESTIMATED |
| `payback_months` | 5 | months | Unit economics estimate | ESTIMATED |
| `validation_score` | 88 | score | Manual + keyword research export | VERIFIED |
| `keyword_coverage` | 120 | keywords | Keyword map export | VERIFIED |
| `intent_clarity` | 90 | score | SERP intent review | ESTIMATED |
| `launch_page_count` | 24 | pages | Content plan | ESTIMATED |
| `monetization_score` | 86 | score | Affiliate program terms review | VERIFIED |
| `differentiation_score` | 82 | score | Competitor content gap analysis | ESTIMATED |
| `tech_score` | 92 | score | Astro + CF Pages estimate | VERIFIED |
| `operational_score` | 80 | score | Content operations plan | ESTIMATED |

#### 2. Deterministic scores (rules version `rules-v1-b8f0c3f5`)

| Dimension | Weight | Score | Verdict |
|---|---:|---:|---|
| **Product Score** | 40% | **88.4** | 强烈推荐 |
| **Domain Score** | 25% | **88.0** | 非常匹配 |
| **Site Score** | 35% | **94.8** | 可上线 |
| **Final Score** (P×0.4 + D×0.25 + S×0.35) | 100% | **90.5** | **GO** |

All three scores are `COMPLETE` (no missing metrics).

#### 3. Hard-gate evaluation

All 8 gates pass:

| Gate | Severity | Status | Detail |
|---|---|---|---|
| 有明确产品/用户需求 | BLOCK | PASS | 项目已关联产品 |
| 有可行商业模式 | BLOCK | PASS | 商业模式: Affiliate |
| 域名已注册且自有可控 | BLOCK | PASS | 域名自有且已注册 |
| 无重大商标冲突 | BLOCK | PASS | 无商标风险标记 |
| 无历史垃圾站风险 | WARN | PASS | 历史状态: clean |
| 无严重拼写歧义 | WARN | PASS | 拼写可接受 |
| 域名与目标市场/语言匹配 | WARN | PASS | 市场匹配 |
| 关键词数据存在（不允许 AI 编造） | BLOCK | PASS | 存在已验证关键词数据 |

**Decision: GO** — no BLOCK failures, zero WARNs.

#### 4. Generated planning package

```bash
./bin/sitefactory plan --project 1 --product 1 --domain 1 \
  --out docs/showcase/everclaw-plan
```

Output: `docs/showcase/everclaw-plan/` containing 12 artifacts:

| File | Description |
|---|---|
| `meta.json` | Project, product, domain, final score (90.5), tech stack (Astro, Cloudflare Pages, R2, Pagefind) |
| `route-plan.json` | 10 routes: home, reviews, best-list, review-detail, compare, guides, deals, about |
| `keyword-map.csv` | Initial keywords with intent, source, verification status |
| `content-plan.csv` | 3 MVP pages: best-list, review-detail, how-to guide |
| `business-model.md` | Affiliate model with commission validation |
| `market-research.md` | Target market, users, core need |
| `domain-analysis.md` | everclaw.com (.com, owned, clean history, Global) |
| `competitor-analysis.md` | Placeholder for verified SERP evidence |
| `monetization.md` | Affiliate terms, disclosure, stop condition |
| `technical-spec.md` | Astro, TypeScript strict, CF Pages, R2, Pagefind, JSON-LD |
| `acceptance-criteria.md` | 8 MVP acceptance checks |
| `site-architecture.md` | Home → Category → Review/Guide → Conversion |

#### 5. Pi task dispatch

```bash
./bin/sitefactory tasks --project 1 \
  --plan docs/showcase/everclaw-plan \
  --out docs/showcase/tasks
```

12 tasks created in `docs/showcase/tasks/1/` (one per plan artifact), each with:
- Agent: `pi`
- Skill: `sf-build`
- Acceptance: `go test ./...` + `npm run build`
- Status: `pending` → executed via Pi RPC

#### 6. Lifecycle & reviews

After a hypothetical launch (transition to `launched`), the scheduler automatically creates 4 review nodes:

| Node | Days | Recommendation logic |
|---|---:|---|
| `indexing_and_technical` | 30 | Hold if 0 indexed pages |
| `impressions_and_keywords` | 60 | Hold if impressions < 500 (configurable) |
| `traffic_and_conversion` | 90 | Hold if impressions > 0 but clicks = 0 |
| `scale_hold_kill` | 180 | Kill if visits < 50/mo; Scale if visits ≥ 50 + conversions/revenue > 0 |

Recommendations are **conservative**: missing data never triggers `kill`.

---

**Source data files** (committed for reproducibility):

- Evaluation JSON: [docs/showcase/everclaw-evaluation.json](docs/showcase/everclaw-evaluation.json)
- Plan result: [docs/showcase/everclaw-plan-result.json](docs/showcase/everclaw-plan-result.json)
- Plan meta: [docs/showcase/everclaw-plan/meta.json](docs/showcase/everclaw-plan/meta.json)
- Tasks: [docs/showcase/everclaw-tasks.json](docs/showcase/everclaw-tasks.json)

Run the full workflow yourself:

```bash
cp .env.example .env
make build
make run-api
# in another terminal:
cd web && npm ci && npm run dev
# then:
./bin/sitefactory eval --project 1 --product 1 --domain 1
./bin/sitefactory plan --project 1 --product 1 --domain 1 --out ./exports/project-1-plan
./bin/sitefactory tasks --project 1 --plan ./exports/project-1-plan --out ./tasks
```

#### Local development

```bash
cp .env.example .env
make test
make build
make run-api
```

The API listens on `http://localhost:8080`.

In another terminal, start the frontend:

```bash
cd web
npm ci
npm run dev
```

The Vite development server listens on `http://localhost:5173` and proxies `/api` requests to the local API.

`make run-api` creates the backend binaries when necessary and starts the API with repository local paths. The default `.env.example` keeps Pi disabled, so scoring, storage, and provider status remain available without Pi installed.

#### Docker Compose

```bash
docker compose up --build
```

Services:

- API: `http://localhost:8080`
- UI: `http://localhost:5173`

The Compose setup persists SQLite data, exports, and Pi workspaces through the local `data/`, `exports/`, and `workspaces/` directories. Pi is disabled in the container by default.

### CLI

Build the binaries first with `make build`, then run commands from the repository root:

```bash
# Deterministic Product score
./bin/sitefactory score product --json '{"search_volume":60000,"trend_direction":"rising","cpc":2.5,"affiliate_commission_pct":8,"product_price":350,"keyword_difficulty":20,"serp_big_brands":30,"supply_availability":9,"mvp_effort_days":5,"content_pages_estimate":150,"market_countries":4,"payback_months":5}'

# Hard gate decision
./bin/sitefactory gates --json '{"has_product":true,"business_model":"Affiliate","domain_ownership":"owned","domain_registered":true,"trademark_risk":false,"history_status":"clean","expected_market":"Global","project_market":"US","has_verified_kw":true}'

# Combined score: Product × 0.4 + Domain × 0.25 + Site × 0.35
./bin/sitefactory final 80 75 70

# Start the API
./bin/sitefactory serve

# Evaluate stored project, product, and domain records
./bin/sitefactory eval --project 1 --product 1 --domain 1

# Generate a website planning package (auto-selects Astro or TanStack Start)
./bin/sitefactory plan --project 1 --product 1 --domain 1 --out ./exports/project-1-plan

# Override the deterministic stack selection when required
./bin/sitefactory plan --project 1 --product 1 --domain 1 --out ./exports/project-1-plan --stack astro

# Generate dependency-aware Pi task files from a planning package
./bin/sitefactory tasks --project 1 --plan ./exports/project-1-plan --out ./tasks

# Alias that prepares the complete automated website build DAG
./bin/sitefactory build --project 1 --plan ./exports/project-1-plan --out ./tasks

# One-shot: generate the plan package and the Pi task DAG in a single command
# (auto-selects Astro or TanStack Start; --stack astro overrides explicitly)
./bin/sitefactory pipeline --project 1 --product 1 --domain 1 --out ./exports/project-1

# Import domains from a CSV file
./bin/sitefactory import-domains --file ./domains.csv

# Show provider availability without exposing credentials
./bin/sitefactory provider-status

# Back up SQLite
./bin/sitefactory-backup --db ./data/sitefactory.db --out ./backups/sitefactory.db

# Regenerate the OpenAPI document
./bin/sitefactory openapi > docs/openapi.yaml
```

The `score` and `gates` commands accept JSON through `--json`. Global flags include `--rules` for the rules directory and `--db` for the SQLite path.

### Configuration

Copy [.env.example](.env.example) to `.env` and adjust the values for your environment. Runtime settings use the `SITEFACTORY_*` prefix.

Important settings include:

| Variable | Purpose | Default |
| --- | --- | --- |
| `SITEFACTORY_HTTP_ADDR` | API listen address | `:8080` |
| `SITEFACTORY_DB_PATH` | SQLite database path | `./data/sitefactory.db` |
| `SITEFACTORY_RULES_DIR` | Versioned scoring rules | `./backend/rules` |
| `SITEFACTORY_WORK_DIR` | Pi task workspaces | `./workspaces` |
| `SITEFACTORY_EXPORT_DIR` | Generated exports | `./exports` |
| `SITEFACTORY_CORS_ORIGIN` | Allowed browser origin | `http://localhost:5173` |
| `SITEFACTORY_PI_ENABLED` | Enable Pi RPC execution | `false` in `.env.example`; `true` in code defaults |
| `SITEFACTORY_PI_BINARY` | Pi executable | `pi` |
| `SITEFACTORY_PI_ARGS` | Pi process arguments | `--mode rpc --no-session` |
| `SITEFACTORY_ALLOWED_COMMANDS` | Commands permitted for build tasks | `go,npm,npx,git,astro,wrangler,python3,make` |
| `SITEFACTORY_PROVIDER_TIMEOUT_SEC` | External provider timeout | `30` |

Provider switches and credentials are configured separately, for example:

```bash
SITEFACTORY_RDAP_ENABLED=true
SITEFACTORY_WAYBACK_ENABLED=true
SITEFACTORY_GSC_ENABLED=true
SITEFACTORY_GSC_TOKEN=your-token
SITEFACTORY_GSC_SITE_URL=https://example.com/
```

Provider credentials must stay in environment variables or an external secret store. A disabled or incomplete provider returns `not_configured`; SiteFactory does not replace missing external data with invented metrics.

### Pi integration

The project local Pi extension is [.pi/extensions/sitefactory.ts](.pi/extensions/sitefactory.ts). It exposes deterministic scoring, gate evaluation, final score, and provider status tools to Pi.

When enabled, the Go server starts Pi in RPC mode:

```text
pi --mode rpc --no-session
```

To use a custom binary or additional arguments:

```bash
export SITEFACTORY_PI_ENABLED=true
export SITEFACTORY_PI_BINARY=/path/to/pi
export SITEFACTORY_PI_ARGS='--mode rpc --no-session --extension .pi/extensions/sitefactory.ts'
```

The extension and build tasks run with the operating system permissions of the Pi process. Review the extension and configure the command allowlist before enabling Pi execution in a workspace with sensitive files.

### API

The full API description is available in [docs/openapi.yaml](docs/openapi.yaml). The main routes are:

- `GET /healthz`
- `GET /api/v1/provider-status`
- `GET|POST /api/v1/projects`
- `GET /api/v1/projects/{id}`
- `POST /api/v1/projects/{id}/transition`
- `GET /api/v1/projects/{id}/lifecycle`
- `POST /api/v1/projects/{id}/metrics`
- `POST /api/v1/projects/{id}/performance`
- `GET|POST /api/v1/products`
- `GET /api/v1/domains`
- `POST /api/v1/domains/import`
- `POST /api/v1/domains/{domain}/lookup`
- `GET /api/v1/evidence/{subjectType}/{subjectID}`
- `POST /api/v1/research/keywords`
- `GET /api/v1/tasks`
- `GET /api/v1/projects/{id}/tasks`
- `POST /api/v1/tasks/{id}/run`
- `POST /api/v1/score/{product|domain|site}`
- `POST /api/v1/gates`

Provider responses use `200` for successful calls, `424` for `not_configured`, and `502` for provider errors.

### Rules and scoring

Versioned rules live in [backend/rules](backend/rules):

- `product.yaml`
- `domain.yaml`
- `site.yaml`
- `hard-gates.yaml`
- `matching.yaml`
- `thresholds.yaml`

The scoring engine is deterministic and independent of Pi or external model output. Providers and Pi can supply evidence or explanations; the rules engine calculates the scores and gate decisions.

### Project layout

```text
backend/
  cmd/sitefactory/          CLI and API server
  cmd/sitefactory-backup/   SQLite backup utility
  internal/config/          environment configuration
  internal/providers/       provider interfaces and adapters
  internal/scoring/         deterministic scoring and gates
  internal/lifecycle/       state machine and review recommendations
  internal/piagent/         Pi RPC client and task executor
  internal/planner/         planning package and task generation
  internal/server/          REST API and OpenAPI output
  internal/store/           SQLite schema and repositories
  rules/                    versioned scoring policy
web/                        React and Vite UI
.pi/extensions/             project local Pi extension
.github/workflows/          CI workflows
scripts/                    portability checks
```

### Development commands

| Command | Description |
| --- | --- |
| `make test` | Run backend Go tests |
| `make build` | Build `sitefactory` and `sitefactory-backup` into `bin/` |
| `make build-web` | Install frontend dependencies with `npm ci` and build the UI |
| `make check` | Run backend tests, frontend build, and portability checks |
| `make run-api` | Build and start the API with local development paths |
| `make backup` | Build the backup utility and create a backup; override with `DB=` and `OUT=` |
| `make openapi` | Build the CLI and regenerate `docs/openapi.yaml` |
| `make clean` | Remove local binaries and the frontend build output |

### Contributing

1. Fork the repository and create a focused branch.
2. Run `make check` before opening a pull request.
3. Add focused tests when changing scoring, lifecycle transitions, provider parsing, or Pi task execution.
4. Do not commit credentials, databases, generated binaries, `node_modules`, or machine specific paths.
5. Do not describe external data as verified unless its provider response and collection metadata are stored.

See [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md), and [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

### License

MIT. See [LICENSE](LICENSE).

---

<a id="中文"></a>

## 中文

SiteFactory 是一个基于 Go、React、SQLite 和 Pi RPC 的本地优先网站机会与上线决策引擎。

它把创意和证据整理成一条可重复执行的决策流程：

```text
创意 → 证据 → 产品评分 → 域名匹配 → 网站评分 → 硬门槛 → 规划 → Pi 任务 → 生命周期复盘
```

项目面向自托管和开源使用。核心评分流程不依赖托管数据库，也不强制要求第三方 API 凭证。

### 功能

- 使用版本化 YAML 规则，对产品、域名和网站进行确定性评分。
- 支持硬门槛，即使数值分数较高，也可以阻止不适合的机会。
- 支持产品与域名的多对多匹配。
- 保存带有 `VERIFIED`、`ESTIMATED`、`AI_JUDGMENT`、`MISSING`、`STALE` 状态的证据记录。
- 使用 SQLite 存储，并在启动时执行迁移。
- 提供可选的数据提供商边界；提供商关闭或缺少凭证时明确返回 `not_configured`：
  - CSV 和手动导入域名。
  - RDAP 域名查询。
  - Internet Archive Wayback 历史查询。
  - Google Search Console 搜索表现查询。
  - Bing Webmaster 搜索表现查询。
  - Google Ads 和 Amazon 目前保留为凭证与具体 API 接入边界。
- 生命周期状态机：
  `Idea → Research → Approved → Building → Launched → Growth → Scale / Hold / Kill`。
- 支持 30、60、90、180 天复盘节点，并输出偏保守的建议。
- 支持 Pi RPC 任务执行，包括结构化结果提取、工作区文件安全应用、命令白名单、验收命令、重试和执行日志。
- 提供 REST API 和 OpenAPI 描述。
- 提供 React 界面，覆盖项目、产品、域名、匹配、评估、Pi 任务和设置。
- 提供 Docker、GitHub Actions、环境变量配置和 SQLite 备份能力。

### 环境要求

- Go 1.26 或更高版本。
- Node.js 20 或更高版本以及 npm。
- 需要执行 Pi 任务时，安装并确保 `pi` 在 PATH 中可用。
- Docker 和 Docker Compose 为可选项。

<a id="案例演示"></a>

### 案例演示：端到端工作流

以下用真实存入 SQLite 的数据演示从产品研究到 Pi 任务分派的完整流程。

**案例：** *Everclaw Pet Reviews* —— 面向美国市场的 **Automatic Cat Litter Box** 联盟内容站，配对域名 **everclaw.com**。

#### 1. 采集的证据（VERIFIED / ESTIMATED）

| 指标 | 数值 | 单位 | 来源 | 验证状态 |
|---|---:|---|---|---|
| `search_volume` | 60,000 | 月搜索量 | 关键词研究导出 | VERIFIED |
| `trend_direction` | rising | 方向 | 趋势快照 | ESTIMATED |
| `cpc` | 2.5 | USD | 关键词研究导出 | VERIFIED |
| `affiliate_commission_pct` | 8 | % | 联盟计划条款 | VERIFIED |
| `product_price` | 350 | USD | 市场采样中位数 | ESTIMATED |
| `keyword_difficulty` | 20 | 难度 (0–100，越低越好) | 关键词研究导出 | VERIFIED |
| `serp_big_brands` | 30 | % | SERP 复核 | ESTIMATED |
| `supply_availability` | 9 | 供给评分 (0–10) | 联盟供给复核 | VERIFIED |
| `mvp_effort_days` | 5 | 人天 | 实现估算 | ESTIMATED |
| `content_pages_estimate` | 150 | 页面 | 内容地图估算 | ESTIMATED |
| `market_countries` | 4 | 国家 | 市场拓展计划 | ESTIMATED |
| `payback_months` | 5 | 月 | 单体经济估算 | ESTIMATED |
| `validation_score` | 88 | 评分 | 手动 + 关键词研究导出 | VERIFIED |
| `keyword_coverage` | 120 | 关键词 | 关键词地图导出 | VERIFIED |
| `intent_clarity` | 90 | 评分 | SERP 意图复核 | ESTIMATED |
| `launch_page_count` | 24 | 页面 | 内容计划 | ESTIMATED |
| `monetization_score` | 86 | 评分 | 联盟条款复核 | VERIFIED |
| `differentiation_score` | 82 | 评分 | 竞品内容缺口分析 | ESTIMATED |
| `tech_score` | 92 | 评分 | Astro + CF Pages 估算 | VERIFIED |
| `operational_score` | 80 | 评分 | 内容运营计划 | ESTIMATED |

#### 2. 确定性评分（规则版本 `rules-v1-b8f0c3f5`）

| 维度 | 权重 | 得分 | 结论 |
|---|---:|---:|---|
| **Product Score** | 40% | **88.4** | 强烈推荐 |
| **Domain Score** | 25% | **88.0** | 非常匹配 |
| **Site Score** | 35% | **94.8** | 可上线 |
| **Final Score** (P×0.4 + D×0.25 + S×0.35) | 100% | **90.5** | **GO** |

三项评分均为 `COMPLETE`（无缺失指标）。

#### 3. 硬性门槛评估

全部 8 个门槛通过：

| 门槛 | 严重度 | 状态 | 详情 |
|---|---|---|---|
| 有明确产品/用户需求 | BLOCK | PASS | 项目已关联产品 |
| 有可行商业模式 | BLOCK | PASS | 商业模式: Affiliate |
| 域名已注册且自有可控 | BLOCK | PASS | 域名自有且已注册 |
| 无重大商标冲突 | BLOCK | PASS | 无商标风险标记 |
| 无历史垃圾站风险 | WARN | PASS | 历史状态: clean |
| 无严重拼写歧义 | WARN | PASS | 拼写可接受 |
| 域名与目标市场/语言匹配 | WARN | PASS | 市场匹配 |
| 关键词数据存在（不允许 AI 编造） | BLOCK | PASS | 存在已验证关键词数据 |

**决策：GO** —— 无 BLOCK 失败，零 WARN。

#### 4. 生成规划包

```bash
./bin/sitefactory plan --project 1 --product 1 --domain 1 \
  --out docs/showcase/everclaw-plan
```

输出：`docs/showcase/everclaw-plan/` 包含 12 个制品：

| 文件 | 说明 |
|---|---|
| `meta.json` | 项目、产品、域名、最终分 (90.5)、技术栈 (Astro, Cloudflare Pages, R2, Pagefind) |
| `route-plan.json` | 10 条路由：home, reviews, best-list, review-detail, compare, guides, deals, about |
| `keyword-map.csv` | 初始关键词、意图、来源、验证状态 |
| `content-plan.csv` | 3 个 MVP 页面：best-list, review-detail, how-to guide |
| `business-model.md` | Affiliate 模型 + 佣金验证 |
| `market-research.md` | 目标市场、用户、核心需求 |
| `domain-analysis.md` | everclaw.com (.com, 自有, clean 历史, Global) |
| `competitor-analysis.md` | 预留给已验证 SERP 证据 |
| `monetization.md` | 联盟条款、披露要求、停止条件 |
| `technical-spec.md` | Astro, TypeScript strict, CF Pages, R2, Pagefind, JSON-LD |
| `acceptance-criteria.md` | 8 项 MVP 验收检查 |
| `site-architecture.md` | Home → Category → Review/Guide → Conversion |

#### 5. Pi 任务分派

```bash
./bin/sitefactory tasks --project 1 \
  --plan docs/showcase/everclaw-plan \
  --out docs/showcase/tasks
```

在 `docs/showcase/tasks/1/` 生成 12 个任务（每个规划制品一个），每个任务包含：
- Agent: `pi`
- Skill: `sf-build`
- 验收：`go test ./...` + `npm run build`
- 状态：`pending` → 通过 Pi RPC 执行

#### 6. 生命周期与复盘

假设上线（转为 `launched`），调度器自动创建 4 个复盘节点：

| 节点 | 天数 | 推荐逻辑 |
|---|---:|---|
| `indexing_and_technical` | 30 | 若 0 已收录页面 → Hold |
| `impressions_and_keywords` | 60 | 若曝光 < 500 (可配置) → Hold |
| `traffic_and_conversion` | 90 | 若有曝光但点击 = 0 → Hold |
| `scale_hold_kill` | 180 | 若月访问 < 50 → Kill；若访问 ≥ 50 且有转化/收入 → Scale |

推荐偏**保守**：缺失数据绝不触发 `kill`。

---

**源数据文件**（已提交，可复现）：

- 评估 JSON：[docs/showcase/everclaw-evaluation.json](docs/showcase/everclaw-evaluation.json)
- 规划结果：[docs/showcase/everclaw-plan-result.json](docs/showcase/everclaw-plan-result.json)
- 规划元数据：[docs/showcase/everclaw-plan/meta.json](docs/showcase/everclaw-plan/meta.json)
- 任务列表：[docs/showcase/everclaw-tasks.json](docs/showcase/everclaw-tasks.json)

亲自跑一遍完整流程：

```bash
cp .env.example .env
make build
make run-api
# 另开终端：
cd web && npm ci && npm run dev
# 然后：
./bin/sitefactory eval --project 1 --product 1 --domain 1
./bin/sitefactory plan --project 1 --product 1 --domain 1 --out ./exports/project-1-plan
./bin/sitefactory tasks --project 1 --plan ./exports/project-1-plan --out ./tasks
```

#### 界面截图

| Dashboard | Products | Domains |
|---|---|---|
| ![Dashboard](docs/showcase/dashboard.png) | ![Products](docs/showcase/products.png) | ![Domains](docs/showcase/domains.png) |

| Matching | Evaluation | AI Workspace |
|---|---|---|
| ![Matching](docs/showcase/matching.png) | ![Evaluation](docs/showcase/evaluation.png) | ![AI Workspace](docs/showcase/ai-workspace.png) |

<a id="快速开始"></a>

### 快速开始

#### 本地开发

```bash
cp .env.example .env
make test
make build
make run-api
```

API 默认监听 `http://localhost:8080`。

在另一个终端启动前端：

```bash
cd web
npm ci
npm run dev
```

Vite 开发服务器默认监听 `http://localhost:5173`，并将 `/api` 请求代理到本地 API。

`make run-api` 会在需要时构建后端二进制，并使用仓库内的本地路径启动 API。默认 `.env.example` 会关闭 Pi，因此没有安装 Pi 时仍可使用评分、存储和提供商状态功能。

#### Docker Compose

```bash
docker compose up --build
```

服务地址：

- API：`http://localhost:8080`
- UI：`http://localhost:5173`

Compose 配置会通过本地 `data/`、`exports/` 和 `workspaces/` 目录持久化 SQLite 数据、导出文件和 Pi 工作区。容器默认关闭 Pi。

### CLI 命令

先执行 `make build` 构建二进制，再在仓库根目录执行命令：

```bash
# 确定性产品评分
./bin/sitefactory score product --json '{"search_volume":60000,"trend_direction":"rising","cpc":2.5,"affiliate_commission_pct":8,"product_price":350,"keyword_difficulty":20,"serp_big_brands":30,"supply_availability":9,"mvp_effort_days":5,"content_pages_estimate":150,"market_countries":4,"payback_months":5}'

# 硬门槛决策
./bin/sitefactory gates --json '{"has_product":true,"business_model":"Affiliate","domain_ownership":"owned","domain_registered":true,"trademark_risk":false,"history_status":"clean","expected_market":"Global","project_market":"US","has_verified_kw":true}'

# 综合评分：Product × 0.4 + Domain × 0.25 + Site × 0.35
./bin/sitefactory final 80 75 70

# 启动 API
./bin/sitefactory serve

# 评估已存储的项目、产品和域名记录
./bin/sitefactory eval --project 1 --product 1 --domain 1

# 生成网站规划包（自动选择 Astro 或 TanStack Start）
./bin/sitefactory plan --project 1 --product 1 --domain 1 --out ./exports/project-1-plan

# 必要时显式覆盖确定性技术栈选择
./bin/sitefactory plan --project 1 --product 1 --domain 1 --out ./exports/project-1-plan --stack astro

# 根据规划包生成带依赖关系的 Pi 任务文件
./bin/sitefactory tasks --project 1 --plan ./exports/project-1-plan --out ./tasks

# 准备完整自动建站任务 DAG 的别名
./bin/sitefactory build --project 1 --plan ./exports/project-1-plan --out ./tasks

# 一条命令生成规划包与 Pi 任务 DAG（自动选择 Astro 或 TanStack Start，可用 --stack 显式覆盖）
./bin/sitefactory pipeline --project 1 --product 1 --domain 1 --out ./exports/project-1

# 从 CSV 导入域名
./bin/sitefactory import-domains --file ./domains.csv

# 查看提供商状态，不暴露凭证
./bin/sitefactory provider-status

# 备份 SQLite
./bin/sitefactory-backup --db ./data/sitefactory.db --out ./backups/sitefactory.db

# 重新生成 OpenAPI 文档
./bin/sitefactory openapi > docs/openapi.yaml
```

`score` 和 `gates` 命令通过 `--json` 接收 JSON。全局参数包括：使用 `--rules` 指定规则目录，使用 `--db` 指定 SQLite 路径。

### 配置

将 [.env.example](.env.example) 复制为 `.env`，再根据运行环境调整。所有运行时配置使用 `SITEFACTORY_*` 前缀。

常用配置如下：

| 变量 | 作用 | 默认值 |
| --- | --- | --- |
| `SITEFACTORY_HTTP_ADDR` | API 监听地址 | `:8080` |
| `SITEFACTORY_DB_PATH` | SQLite 数据库路径 | `./data/sitefactory.db` |
| `SITEFACTORY_RULES_DIR` | 版本化评分规则目录 | `./backend/rules` |
| `SITEFACTORY_WORK_DIR` | Pi 任务工作区 | `./workspaces` |
| `SITEFACTORY_EXPORT_DIR` | 生成的导出文件目录 | `./exports` |
| `SITEFACTORY_CORS_ORIGIN` | 允许的浏览器来源 | `http://localhost:5173` |
| `SITEFACTORY_PI_ENABLED` | 是否启用 Pi RPC | `.env.example` 中为 `false`，代码默认值为 `true` |
| `SITEFACTORY_PI_BINARY` | Pi 可执行文件 | `pi` |
| `SITEFACTORY_PI_ARGS` | Pi 进程参数 | `--mode rpc --no-session` |
| `SITEFACTORY_ALLOWED_COMMANDS` | 构建任务允许执行的命令 | `go,npm,npx,git,astro,wrangler,python3,make` |
| `SITEFACTORY_PROVIDER_TIMEOUT_SEC` | 外部提供商超时时间 | `30` |

提供商开关和凭证单独配置，例如：

```bash
SITEFACTORY_RDAP_ENABLED=true
SITEFACTORY_WAYBACK_ENABLED=true
SITEFACTORY_GSC_ENABLED=true
SITEFACTORY_GSC_TOKEN=your-token
SITEFACTORY_GSC_SITE_URL=https://example.com/
```

提供商凭证应保存在环境变量或外部密钥存储中。提供商未启用或配置不完整时返回 `not_configured`；SiteFactory 不会用虚构指标填补缺失的外部数据。

### Pi 集成

项目内的 Pi 扩展是 [.pi/extensions/sitefactory.ts](.pi/extensions/sitefactory.ts)，向 Pi 暴露确定性评分、门槛评估、综合评分和提供商状态工具。

启用后，Go 服务会以 RPC 模式启动 Pi：

```text
pi --mode rpc --no-session
```

如需指定自定义二进制文件或额外参数：

```bash
export SITEFACTORY_PI_ENABLED=true
export SITEFACTORY_PI_BINARY=/path/to/pi
export SITEFACTORY_PI_ARGS='--mode rpc --no-session --extension .pi/extensions/sitefactory.ts'
```

扩展和构建任务继承 Pi 进程的操作系统权限。在包含敏感文件的工作区启用 Pi 前，请检查扩展内容并配置命令白名单。

### API

完整 API 说明见 [docs/openapi.yaml](docs/openapi.yaml)。主要路由包括：

- `GET /healthz`
- `GET /api/v1/provider-status`
- `GET|POST /api/v1/projects`
- `GET /api/v1/projects/{id}`
- `POST /api/v1/projects/{id}/transition`
- `GET /api/v1/projects/{id}/lifecycle`
- `POST /api/v1/projects/{id}/metrics`
- `POST /api/v1/projects/{id}/performance`
- `GET|POST /api/v1/products`
- `GET /api/v1/domains`
- `POST /api/v1/domains/import`
- `POST /api/v1/domains/{domain}/lookup`
- `GET /api/v1/evidence/{subjectType}/{subjectID}`
- `POST /api/v1/research/keywords`
- `GET /api/v1/tasks`
- `GET /api/v1/projects/{id}/tasks`
- `POST /api/v1/tasks/{id}/run`
- `POST /api/v1/score/{product|domain|site}`
- `POST /api/v1/gates`

提供商响应状态码为：成功调用返回 `200`，`not_configured` 返回 `424`，提供商调用错误返回 `502`。

### 规则与评分

版本化规则位于 [backend/rules](backend/rules)：

- `product.yaml`
- `domain.yaml`
- `site.yaml`
- `hard-gates.yaml`
- `matching.yaml`
- `thresholds.yaml`

评分引擎是确定性的，不依赖 Pi 或外部模型输出。提供商和 Pi 可以提供证据或解释，具体分数和门槛决策由规则引擎计算。

### 项目结构

```text
backend/
  cmd/sitefactory/          CLI 和 API 服务
  cmd/sitefactory-backup/   SQLite 备份工具
  internal/config/          环境配置
  internal/providers/       提供商接口和适配器
  internal/scoring/         确定性评分和门槛
  internal/lifecycle/       状态机和复盘建议
  internal/piagent/         Pi RPC 客户端和任务执行器
  internal/planner/         规划包和任务生成
  internal/server/          REST API 和 OpenAPI 输出
  internal/store/           SQLite 结构和仓储
  rules/                    版本化评分策略
web/                        React 和 Vite 界面
.pi/extensions/             项目内 Pi 扩展
.github/workflows/          CI 工作流
scripts/                    可移植性检查脚本
```

### 开发命令

| 命令 | 说明 |
| --- | --- |
| `make test` | 运行后端 Go 测试 |
| `make build` | 将 `sitefactory` 和 `sitefactory-backup` 构建到 `bin/` |
| `make build-web` | 使用 `npm ci` 安装前端依赖并构建 UI |
| `make check` | 运行后端测试、前端构建和可移植性检查 |
| `make run-api` | 构建并使用本地开发路径启动 API |
| `make backup` | 构建备份工具并创建备份，可通过 `DB=` 和 `OUT=` 覆盖路径 |
| `make openapi` | 构建 CLI 并重新生成 `docs/openapi.yaml` |
| `make clean` | 删除本地二进制文件和前端构建产物 |

### 贡献

1. Fork 仓库并创建专注的功能分支。
2. 创建 Pull Request 前运行 `make check`。
3. 修改评分、生命周期转换、提供商解析或 Pi 任务执行时，补充针对性测试。
4. 不要提交凭证、数据库、生成的二进制文件、`node_modules` 或机器相关的绝对路径。
5. 只有在保存提供商响应和采集元数据后，才能将外部数据描述为已验证。

详见 [CONTRIBUTING.md](CONTRIBUTING.md)、[SECURITY.md](SECURITY.md) 和 [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)。

### 许可证

MIT，详见 [LICENSE](LICENSE)。
