# Baseline — Website Speed & SEO Checker

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go)](https://go.dev/)
[![Vue 3](https://img.shields.io/badge/Vue-3-4FC08D?logo=vue.js)](https://vuejs.org/)
[![TypeScript](https://img.shields.io/badge/TypeScript-5-3178C6?logo=typescript)](https://www.typescriptlang.org/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15-4169E1?logo=postgresql)](https://www.postgresql.org/)
[![Tailwind CSS](https://img.shields.io/badge/Tailwind-v4-06B6D4?logo=tailwindcss)](https://tailwindcss.com/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

A production-ready full-stack application that wraps **Google PageSpeed Insights (Lighthouse)** to audit websites, store historical results per URL, and visualize performance trends over time. Built as a single-user SaaS MVP with clean architecture.

---

## ✨ Features

- **Automated Audits** — Schedule recurring Lighthouse runs (mobile & desktop) via in-process cron scheduler
- **Historical Tracking** — Store every audit run with full Lighthouse scores + Core Web Vitals (LCP, CLS, INP, TBT, TTFB, FCP)
- **Trend Visualization** — Dashboard with score trajectories, category breakdowns, and CWV sparklines
- **Multi-Strategy** — Run audits for both mobile and desktop strategies simultaneously
- **Smart Deduplication** — Prevents duplicate in-flight audits via database-level constraints
- **Data Retention** — Automatic pruning of raw JSON payloads (scores preserved) after configurable retention period
- **Stale Run Recovery** — Recovers pending/running audits left by crashed/restarted processes
- **Rate Limiting** — Per-IP protection on expensive audit endpoints
- **Secure by Default** — Bearer token auth (production), optional Basic Auth (nginx), deny-by-default CORS
- **Health Checks** — Database + PSI API connectivity verification endpoint

---

## 🏗 Architecture

```
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│   Frontend      │────▶│   Backend API   │────▶│  PostgreSQL     │
│   (Vue 3 + TS)  │     │   (Gin + GORM)  │     │  (Migrations)   │
└─────────────────┘     └────────┬────────┘     └─────────────────┘
                                 │
                    ┌────────────┼────────────┐
                    ▼            ▼            ▼
             ┌──────────┐  ┌───────────┐  ┌──────────┐
             │ Scheduler│  │  Pipeline │  │  PSI     │
             │ (1-min   │  │  (Worker  │  │  Service │
             │  tick)   │  │  Pool)    │  │  (HTTP)  │
             └──────────┘  └───────────┘  └──────────┘
```

**Backend Layer Structure:**

```
cmd/server/main.go           # App wiring: DI, migrations, scheduler, router
internal/
  config/                    # Env parsing & validation
  database/                  # Connection pool, migrations, prune, stale recovery
  models/                    # GORM entities (URL, AuditRun, Setting)
  repository/                # Data access interfaces + implementations
  services/                  # PSI API client, business logic
  scheduler/                 # Cron tick → due URL detection → pipeline submit
  auditpipeline/             # Job queue, worker pool, retries, persistence
  handlers/                  # HTTP handlers (URL, Audit, Settings, middleware)
```

**Frontend Layer Structure:**

```
src/
  api/           # Axios clients (urls, audits, settings)
  components/    # UI primitives + feature components (charts, score, audit, layout)
  pages/         # Route-level views (Dashboard, UrlDetail, AddUrl, History, AuditDetail)
  stores/        # Pinia stores (urlStore, auditStore) with polling logic
  types/         # Shared TypeScript interfaces
  utils/         # Formatters, date ranges, chart data transforms
```

---

## 🚀 Quick Start

### Prerequisites

- **Docker** + Docker Compose (recommended)
- Or: **Go ≥ 1.22**, **Node ≥ 22**, **PostgreSQL 15+**

### 1. Clone & Configure

```bash
git clone https://github.com/RaffaelAldrichS/baseline-seo-checker.git
cd baseline-seo-checker
cp .env.example .env
# Edit .env → add your PSI_API_KEY (see below)
```

### 2. Get a PageSpeed Insights API Key

1. Open [Google Cloud Console](https://console.cloud.google.com/)
2. Create/select a project → Enable **PageSpeed Insights API**
3. Credentials → Create **API Key** → Copy to `.env` as `PSI_API_KEY`
4. Free quota: **25,000 requests/day** — ample for <50 URLs checked daily

### 3. Run with Docker (Full Stack)

```bash
docker compose up -d --build
# Frontend: http://localhost
# API:      http://localhost/api/v1
# Health:   curl http://localhost/health
```

### 4. Run Locally (Hot Reload)

```bash
# Terminal 1: Database
make db-up

# Terminal 2: Backend (port 8080)
make dev-backend

# Terminal 3: Frontend (port 5173, proxied to :8080)
make dev-frontend
```

---

## ⚙️ Configuration

| Variable                                  | Required | Default       | Description                                                                      |
| ----------------------------------------- | -------- | ------------- | -------------------------------------------------------------------------------- |
| `DATABASE_URL`                            | ✅       | —             | PostgreSQL DSN (Docker: auto-set to `postgres` container)                        |
| `PSI_API_KEY`                             | ✅\*     | —             | Google PSI API key (\*required for successful audits)                            |
| `API_TOKEN`                               | ⚠️ prod  | —             | Bearer token for `/api/v1`. **Required when `APP_ENV=production` (fail-fast)**   |
| `BASIC_AUTH_USER` / `BASIC_AUTH_PASSWORD` | —        | —             | Basic auth at nginx entry (recommended for public deploy)                        |
| `APP_ENV`                                 | —        | `development` | `production` enforces `API_TOKEN`                                                |
| `APP_PORT`                                | —        | `8080`        | Backend HTTP port (internal)                                                     |
| `WORKER_CONCURRENCY`                      | —        | `4`           | Worker goroutines for audit queue                                                |
| `RETENTION_DAYS`                          | —        | `30`          | Max age of raw JSON before pruning (scores/CWV kept)                             |
| `ALLOWED_ORIGINS`                         | —        | _(none)_      | Comma-separated CORS origins. Empty = deny-all. `*` = allow all (no credentials) |
| `GIN_MODE`                                | —        | `debug`       | `debug` \| `release` \| `test`                                                   |
| `POSTGRES_PORT`                           | —        | `5432`        | Published Postgres port for host access                                          |

> **Production Minimum:**
>
> 1. Set `BASIC_AUTH_USER` + `BASIC_AUTH_PASSWORD`
> 2. Set `APP_ENV=production` **and** `API_TOKEN`
> 3. Run behind TLS (Caddy / nginx HTTPS) — Basic Auth without TLS leaks credentials

---

## 📁 Project Layout

```
.
├── backend/                      # Go monorepo
│   ├── cmd/server/main.go        # App entry: DI, migrations, scheduler, router
│   ├── internal/
│   │   ├── config/               # Env config with validation
│   │   ├── database/             # Pool, migrations, prune, stale recovery
│   │   ├── models/               # GORM entities
│   │   ├── repository/           # Data access layer
│   │   ├── services/             # PSI client, business logic
│   │   ├── scheduler/            # Cron tick → due URLs → pipeline
│   │   ├── auditpipeline/        # Job queue, workers, retries
│   │   └── handlers/             # HTTP handlers + middleware
│   ├── Dockerfile
│   └── go.mod / go.sum
├── frontend/                     # Vue 3 + TS + Pinia + Tailwind v4
│   ├── src/
│   │   ├── api/                  # Axios clients
│   │   ├── components/           # UI primitives + feature components
│   │   ├── pages/                # Route views
│   │   ├── stores/               # Pinia stores (polling logic)
│   │   ├── types/                # Shared interfaces
│   │   └── utils/                # Formatters, transforms
│   ├── Dockerfile
│   ├── nginx.conf.template       # Reverse proxy + auth injection
│   └── package.json
├── docker-compose.yml            # postgres + backend + frontend (nginx)
├── scripts/smoke-test.sh         # E2E smoke test
├── Makefile                      # Dev commands
└── .env.example                  # Template env file
```

---

## 🧪 Testing

```bash
# Frontend (Vitest)
cd frontend && npm test

# Backend (requires TEST_DATABASE_URL for integration tests)
cd backend && go test ./...

# Smoke test (requires running stack + PSI_API_KEY)
bash scripts/smoke-test.sh
```

---

## 📦 API Endpoints

| Method   | Path                      | Description                                    |
| -------- | ------------------------- | ---------------------------------------------- |
| `GET`    | `/health`                 | Health check (DB + PSI connectivity)           |
| `POST`   | `/api/v1/urls`            | Create monitored URL                           |
| `GET`    | `/api/v1/urls`            | List all monitored URLs                        |
| `GET`    | `/api/v1/urls/:id`        | Get URL with latest audit                      |
| `PUT`    | `/api/v1/urls/:id`        | Update URL (label, interval, active)           |
| `DELETE` | `/api/v1/urls/:id`        | Delete URL + audit history                     |
| `POST`   | `/api/v1/urls/:id/audits` | Trigger manual audit (mobile + desktop)        |
| `GET`    | `/api/v1/urls/:id/audits` | Paginated audit history for URL                |
| `GET`    | `/api/v1/audits/:id`      | Audit detail (supports `?light=1` for polling) |
| `GET`    | `/api/v1/settings`        | Get dynamic settings (masked API key)          |
| `PUT`    | `/api/v1/settings`        | Update settings (PSI key, interval, retention) |

All `/api/v1/*` require `Authorization: Bearer <API_TOKEN>` when `APP_ENV=production`.

---

## 🛠 Development Commands

```bash
make dev-backend      # Backend with hot reload (air)
make dev-frontend     # Vite dev server (proxy /api → :8080)
make db-up            # Start Postgres container
make db-down          # Stop Postgres container
make test-backend     # Run Go tests (needs TEST_DATABASE_URL)
make smoke            # Run smoke-test.sh
```

---

## 📄 License

**MIT License** — see [LICENSE](LICENSE) for details.

---

## 🙋‍♂️ Author

Built as a portfolio project demonstrating:

- Clean architecture in Go (Gin, GORM, migrations, scheduler, pipeline)
- Modern Vue 3 + TypeScript + Pinia + Tailwind v4
- Real-world integrations (Google PSI API, PostgreSQL, Docker)
- Production concerns: auth, rate limiting, health checks, retries, data retention
