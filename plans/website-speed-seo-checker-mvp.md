# Blueprint: Website Speed & SEO Checker — MVP

**Objective:** Aplikasi web SaaS (single-user) yang wrap PageSpeed Insights API untuk audit Lighthouse,
menyimpan hasil historis per URL, dan menampilkan tren skor dari waktu ke waktu.

**Stack:** Go (Gin + GORM) · Vue 3 + TypeScript + Pinia + Tailwind · PostgreSQL · PSI API · Goroutine cron

**Mode:** Direct (no git/GitHub CLI detected) — edit-in-place per step.

---

## Decision Log

| Keputusan         | Pilihan                       | Alasan                                                 |
| ----------------- | ----------------------------- | ------------------------------------------------------ |
| Target user       | Freelancer/Agency (SaaS-lite) | Paling painfull tracking skor klien                    |
| Auth              | Single-user, no multi-tenant  | Simplifikasi MVP; portofolio + personal use            |
| Lighthouse source | PageSpeed Insights API        | No-setup, hosted, kuota gratis cukup untuk skala kecil |
| Job runner        | Goroutine in-process cron     | Sederhana, cukup untuk < 50 URL                        |
| Skala MVP         | < 50 URL, cek harian          | Kuota PSI API: 25K req/hari — lebih dari cukup         |

---

## Step Dependency Graph

```
Step 1 (Scaffold)
    └── Step 2 (DB + Models)
            ├── Step 3 (PSI Service)
            │       └── Step 5 (Cron Job Runner)
            └── Step 4 (REST API Endpoints)
                    └── Step 6 (Vue Frontend — Base)
                                └── Step 7 (Vue Frontend — Charts & History)
                                            └── Step 8 (Docker + Integration Test)
```

Steps 3 & 4 dapat dikerjakan paralel setelah Step 2 selesai.

---

## Step 1 — Project Scaffold & Directory Structure

**Context brief:** Mulai dari direktori kosong `D:\Project\seo-checker`. Buat monorepo dengan dua sub-project: `backend/` (Go) dan `frontend/` (Vue 3 + TS). Siapkan tooling dasar: `go.mod`, `package.json`, `.env.example`, `docker-compose.yml` (Postgres + app), dan `Makefile` untuk common commands.

### Tasks

- [x] Inisiasi `backend/` dengan `go mod init github.com/yourhandle/seo-checker`
- [x] Tambah dependensi Go awal: `gin`, `gorm`, `gorm/driver/postgres`, `godotenv`, `robfig/cron` (untuk goroutine cron), `google/uuid`
- [x] Inisiasi `frontend/` dengan `npm create vue@latest` (Vue 3 + TS + Pinia + Vue Router + Tailwind)
- [x] Buat `docker-compose.yml` dengan service `postgres` (image: postgres:16-alpine, port 5432, healthcheck)
- [x] Buat `.env.example` dengan variabel: `DATABASE_URL`, `PSI_API_KEY`, `APP_PORT`, `ALLOWED_ORIGINS`
- [x] Buat `Makefile` dengan target: `dev-backend`, `dev-frontend`, `db-up`, `db-down`, `test-backend`
- [x] Buat `README.md` singkat dengan instruksi setup

### Directory Layout Target

```
seo-checker/
├── backend/
│   ├── cmd/server/main.go
│   ├── internal/
│   │   ├── config/
│   │   ├── database/
│   │   ├── models/
│   │   ├── handlers/
│   │   ├── services/
│   │   └── scheduler/
│   ├── go.mod
│   └── go.sum
├── frontend/
│   ├── src/
│   │   ├── components/
│   │   ├── pages/
│   │   ├── stores/
│   │   ├── api/
│   │   └── types/
│   └── package.json
├── docker-compose.yml
├── .env.example
├── Makefile
└── plans/
```

### Verification

```bash
cd backend && go build ./...     # must pass
cd frontend && npm install       # must pass
docker compose up -d postgres    # postgres container healthy
```

### Exit Criteria

- `go build` passes dengan zero errors
- `npm install` passes
- Postgres container bisa di-connect via `DATABASE_URL` dari `.env`

---

## Step 2 — Database Models & Migrations

**Context brief:** Step ini membangun schema database. Dua tabel utama: `urls` dan `audit_runs`. Gunakan GORM AutoMigrate untuk MVP (cukup untuk skala kecil). Tambahkan indeks komposit `(url_id, triggered_at)` pada `audit_runs` untuk query historis yang efisien.

### Tasks

- [x] Buat `internal/models/url.go` — struct `URL` dengan field: `ID` (uuid), `Label`, `URL`, `CheckIntervalMinutes`, `IsActive`, `CreatedAt`, `UpdatedAt`
- [x] Buat `internal/models/audit_run.go` — struct `AuditRun` dengan field:
  - `ID` (uuid)
  - `URLID` (uuid, FK → urls.id)
  - `TriggeredAt` (timestamptz)
  - `PerformanceScore` (float64, nullable)
  - `AccessibilityScore` (float64, nullable)
  - `BestPracticesScore` (float64, nullable)
  - `SEOScore` (float64, nullable)
  - `LCP` (float64, ms)
  - `CLS` (float64)
  - `TBT` (float64, ms)
  - `INP` (float64, ms)
  - `TTFB` (float64, ms)
  - `FCP` (float64, ms)
  - `RawJSON` (jsonb — full PSI response)
  - `Source` (string: "api" | "manual")
  - `Status` (string: "pending" | "running" | "done" | "failed")
  - `ErrorMessage` (string, nullable)
  - `CreatedAt`
- [x] Buat `internal/database/database.go` — fungsi `Connect(dsn string) (*gorm.DB, error)` dan `AutoMigrate(db)`
- [x] Tambah GORM index tag `index:idx_audit_runs_url_triggered,composite:url_id,triggered_at` pada `AuditRun`
- [x] Seed function untuk development: 1 sample URL + 10 sample AuditRuns

### Verification

```bash
cd backend && go vet ./...
go test ./internal/database/... -v    # test connect + migrate
```

### Exit Criteria

- AutoMigrate berjalan tanpa error
- Indeks komposit terbuat di Postgres (`\d audit_runs` menampilkan index)
- Struct di-compile tanpa error

---

## Step 3 — PageSpeed Insights Service

**Context brief:** Buat service layer yang memanggil Google PageSpeed Insights API v5 dan memetakan response ke struct `AuditRun`. Tangani rate limiting dan timeout dengan baik. PSI API endpoint: `https://www.googleapis.com/pagespeedonline/v5/runPagespeed`.

**Dependency:** Step 2 selesai (models tersedia).

### PSI API Parameters

- `url` — target URL
- `strategy` — `mobile` atau `desktop` (default: `mobile`)
- `category` — `performance,accessibility,best-practices,seo`
- `key` — API key

### Tasks

- [x] Buat `internal/services/psi_service.go` dengan interface:
  ```go
  type PSIService interface {
      RunAudit(ctx context.Context, targetURL string, strategy string) (*models.AuditRun, error)
  }
  ```
- [x] Implementasi `psiServiceImpl.RunAudit`:
  - Build request URL dengan query params
  - Set timeout 60 detik (PSI bisa lambat)
  - Parse response: ekstrak `categories.performance.score`, `accessibility`, `bestPractices`, `seo`
  - Ekstrak `audits`: `largest-contentful-paint`, `cumulative-layout-shift`, `total-blocking-time`, `interactive`, `server-response-time`, `first-contentful-paint`
  - Map ke `AuditRun` struct, set `RawJSON` ke full response bytes
  - Handle HTTP 429 (rate limit) → return typed error `ErrRateLimited`
- [x] Buat `internal/services/psi_types.go` dengan struct response PSI (json unmarshal target)
- [x] Unit test dengan mock HTTP server (httptest.NewServer) untuk:
  - Successful audit response
  - HTTP 429 rate limit
  - Network timeout
  - Malformed JSON response

### PSI Response Key Paths (untuk mapping)

```
lighthouseResult.categories.performance.score          → PerformanceScore (×100)
lighthouseResult.categories.accessibility.score        → AccessibilityScore (×100)
lighthouseResult.categories.best-practices.score       → BestPracticesScore (×100)
lighthouseResult.categories.seo.score                  → SEOScore (×100)
lighthouseResult.audits.largest-contentful-paint.numericValue → LCP (ms)
lighthouseResult.audits.cumulative-layout-shift.numericValue  → CLS
lighthouseResult.audits.total-blocking-time.numericValue      → TBT (ms)
lighthouseResult.audits.interactive.numericValue              → INP (ms proxy untuk MVP)
lighthouseResult.audits.server-response-time.numericValue     → TTFB (ms)
lighthouseResult.audits.first-contentful-paint.numericValue   → FCP (ms)
```

### Verification

```bash
cd backend && go test ./internal/services/... -v -run TestPSI
```

### Exit Criteria

- Unit tests pass (mock + real-shape response)
- `ErrRateLimited` ter-return dengan benar pada HTTP 429
- Semua score field ter-populate dari response PSI

---

## Step 4 — REST API Endpoints (Gin Handlers)

**Context brief:** Buat semua HTTP endpoint yang dibutuhkan frontend. Gunakan async pattern: POST /audits tidak menunggu hasil PSI, tapi langsung return `audit_run` dengan `status: "pending"` dan job dikirim ke goroutine. Frontend poll GET /audits/:id untuk cek status.

**Dependency:** Step 2 selesai. Dapat dikerjakan paralel dengan Step 3.

### API Endpoints

```
URLs Resource:
  POST   /api/v1/urls              — tambah URL baru untuk dimonitor
  GET    /api/v1/urls              — list semua URL + last audit score
  GET    /api/v1/urls/:id          — detail URL
  PUT    /api/v1/urls/:id          — update label/interval
  DELETE /api/v1/urls/:id          — hapus URL + semua audit_runs-nya

Audit Resource:
  POST   /api/v1/urls/:url_id/audits   — trigger audit baru (async)
  GET    /api/v1/urls/:url_id/audits   — list riwayat audit (dengan pagination)
  GET    /api/v1/audits/:id            — detail 1 audit run (termasuk raw_json)

Health:
  GET    /health                   — liveness check
```

### Tasks

- [x] Buat `internal/handlers/url_handler.go` — CRUD handlers untuk URLs
- [x] Buat `internal/handlers/audit_handler.go` — handlers untuk audit:
  - `TriggerAudit`: insert AuditRun dengan status "pending", kirim ke job channel, return 202
  - `GetAuditHistory`: query `audit_runs` ORDER BY `triggered_at DESC`, support `?limit=50&offset=0`
  - `GetAuditDetail`: return single AuditRun termasuk `raw_json`
- [x] Buat `internal/handlers/middleware.go` — CORS middleware (allow `ALLOWED_ORIGINS`)
- [x] Buat `cmd/server/main.go` — wire semua: DB, PSI service, scheduler, router
- [x] Validation: URL harus valid HTTP/HTTPS, label max 100 char
- [x] Error responses dalam format JSON: `{"error": "message", "code": "ERROR_CODE"}`

### Async Audit Pattern

```
POST /api/v1/urls/:url_id/audits
  → Insert AuditRun {status: "pending"}
  → Send audit job to buffered channel (cap: 50)
  → Return 202 {id: "uuid", status: "pending"}

Worker goroutine:
  → Receive job
  → Update status = "running"
  → Call PSIService.RunAudit()
  → Update AuditRun dengan hasil + status = "done"
  → On error: status = "failed", error_message = err.Error()

GET /api/v1/audits/:id
  → Return current status (pending/running/done/failed)
  → Frontend polls setiap 3 detik hingga done/failed
```

### Verification

```bash
cd backend && go test ./internal/handlers/... -v
curl -X POST http://localhost:8080/api/v1/urls \
  -H "Content-Type: application/json" \
  -d '{"label":"Test","url":"https://example.com"}'
```

### Exit Criteria

- Semua endpoint return status code yang benar
- POST /audits return 202 + AuditRun dengan status "pending"
- Handler tests pass

---

## Step 5 — Goroutine Cron Scheduler

**Context brief:** Implementasi in-process cron scheduler yang periodik re-check URL aktif. Setiap URL punya `check_interval_minutes`. Scheduler scan DB setiap menit, cari URL yang `last_checked_at + interval <= now()`, dan trigger audit. Handle graceful shutdown.

**Dependency:** Step 3 (PSI service) + Step 2 (models).

### Tasks

- [x] Buat `internal/scheduler/scheduler.go` dengan struct `Scheduler`:
  ```go
  type Scheduler struct {
      db         *gorm.DB
      psiService services.PSIService
      jobChan    chan<- AuditJob
      ticker     *time.Ticker
      done       chan struct{}
  }
  ```
- [x] Method `Start()` — jalankan goroutine, ticker setiap 1 menit
- [x] Method `Stop()` — close done channel, tunggu goroutine selesai
- [x] Method `tick()` — query URLs aktif yang perlu re-check:
  ```sql
  SELECT * FROM urls
  WHERE is_active = true
  AND check_interval_minutes > 0
  AND (
    last_audit_at IS NULL
    OR last_audit_at + (check_interval_minutes * INTERVAL '1 minute') <= NOW()
  )
  ```
- [x] Tambah field `LastAuditAt` (nullable timestamptz) ke model `URL`
- [x] Update `last_audit_at` setelah audit selesai
- [x] Prevent double-schedule: skip URL yang sudah ada `audit_run` dengan status "pending" atau "running"
- [x] Test: scheduler dengan mock ticker dan mock PSI service

### Verification

```bash
cd backend && go test ./internal/scheduler/... -v
```

### Exit Criteria

- Scheduler start/stop tanpa goroutine leak (verify dengan `goleak`)
- URL yang sudah di-queue tidak di-queue ulang
- `last_audit_at` ter-update setelah audit done

---

## Step 6 — Vue Frontend — Base Layout & URL Management

**Context brief:** Buat shell aplikasi Vue 3 + Pinia + Tailwind. Halaman: Dashboard (list URL + last score), Add URL form, URL Detail (trigger manual audit). Fokus pada fungsionalitas dahulu, polish visual nanti.

**Dependency:** Step 4 selesai (API endpoints tersedia).

### Tasks

- [x] Setup Tailwind CSS + `@tailwindcss/forms` plugin
- [x] Buat `src/api/client.ts` — axios instance dengan base URL dari env, interceptor untuk error handling
- [x] Buat `src/api/urls.ts` — fungsi API: `getUrls()`, `createUrl()`, `updateUrl()`, `deleteUrl()`
- [x] Buat `src/api/audits.ts` — fungsi API: `triggerAudit()`, `getAuditHistory()`, `getAuditDetail()`, `pollAuditStatus()`
- [x] Buat `src/types/index.ts` — TypeScript interfaces untuk `URL`, `AuditRun`, `ApiResponse`
- [x] Buat Pinia store `src/stores/urlStore.ts` — state + actions untuk URL CRUD
- [x] Buat Pinia store `src/stores/auditStore.ts` — state + actions untuk audit, termasuk polling logic
- [x] Buat pages:
  - [x] `src/pages/DashboardPage.vue` — grid card URL dengan skor terakhir (4 kategori), tombol "Check Now"
  - [x] `src/pages/AddUrlPage.vue` — form tambah URL (label, URL, interval)
  - [x] `src/pages/UrlDetailPage.vue` — tombol trigger audit + status indicator saat audit running
- [x] Buat `src/components/ScoreBadge.vue` — badge warna (merah <50, oranye 50-89, hijau 90+) untuk tiap score
- [x] Buat `src/components/AuditStatusIndicator.vue` — spinner saat pending/running, checkmark saat done
- [x] Setup Vue Router: `/`, `/urls/new`, `/urls/:id`

### Polling Pattern (di auditStore)

```typescript
async function triggerAndPoll(urlId: string): Promise<AuditRun> {
  const run = await auditsApi.trigger(urlId);
  return new Promise((resolve, reject) => {
    const interval = setInterval(async () => {
      const updated = await auditsApi.getDetail(run.id);
      if (updated.status === "done") {
        clearInterval(interval);
        resolve(updated);
      }
      if (updated.status === "failed") {
        clearInterval(interval);
        reject(updated);
      }
    }, 3000); // poll setiap 3 detik
  });
}
```

### Verification

```bash
cd frontend && npm run type-check
npm run build   # must produce dist/ tanpa error
```

### Exit Criteria

- `npm run type-check` zero errors
- Dashboard menampilkan list URL dari API
- Trigger audit → spinner muncul → score update setelah done
- Add URL form validasi URL format

---

## Step 7 — Vue Frontend — Historical Charts & Audit Detail

**Context brief:** Tambah visualisasi tren skor historis per URL menggunakan Chart.js (atau vue-chartjs). Halaman riwayat audit dengan line chart per kategori, tabel audit runs, dan halaman detail 1 audit run.

**Dependency:** Step 6 selesai.

### Tasks

- [x] Install `chart.js` + `vue-chartjs` (atau `lightweight` alternative: `recharts`-style dengan SVG manual)
- [x] Buat `src/components/ScoreHistoryChart.vue` — line chart dengan 4 series (Performance, Accessibility, Best Practices, SEO), X-axis waktu, Y-axis 0-100
- [x] Buat `src/components/CoreWebVitalsChart.vue` — bar chart untuk LCP, CLS, TBT, INP, FCP, TTFB (nilai aktual, bukan score 0-100)
- [x] Buat `src/pages/AuditHistoryPage.vue`:
  - Line chart tren skor (filter: 7 hari / 30 hari / all)
  - Tabel riwayat: kolom tanggal, P, A, BP, SEO, status — klik baris → detail
- [x] Buat `src/pages/AuditDetailPage.vue`:
  - 4 score card besar (dengan warna)
  - Core Web Vitals metrics
  - (Opsional) Toggle untuk lihat raw JSON Lighthouse recommendations
- [x] Update router: tambah `/urls/:urlId/history` dan `/audits/:auditId`
- [x] Update DashboardPage: link "View History" per URL card

### Chart Color Scheme

- Performance: `#4f46e5` (indigo)
- Accessibility: `#0891b2` (cyan)
- Best Practices: `#7c3aed` (violet)
- SEO: `#059669` (emerald)
- Threshold lines: merah putus-putus di 50, oranye di 90

### Verification

```bash
cd frontend && npm run type-check
npm run build
# Manual: buka chart di browser, pastikan data render benar
```

### Exit Criteria

- Line chart render dengan data historis nyata dari API
- Tabel audit history sortable by date
- Halaman detail menampilkan semua metrik CWV
- `npm run build` tanpa error/warning TypeScript

---

## Step 8 — Docker Compose Integration, ENV Config & Final Polish

**Context brief:** Pastikan seluruh stack berjalan via single `docker compose up`. Backend image berbasis `golang:1.22-alpine`. Frontend di-serve via Nginx. Tambahkan variabel environment yang benar, health checks, dan basic smoke test.

**Dependency:** Steps 1-7 selesai.

### Tasks

- [x] Buat `backend/Dockerfile` — multi-stage build (builder: `golang:1.25-alpine` — plan tulis 1.22 tapi `go.mod` require ≥1.25.1, runner: `alpine:3.19` + `tzdata` untuk `TimeZone=Asia/Jakarta`)
- [x] Buat `frontend/Dockerfile` — stage 1: `node:20-alpine` build, stage 2: `nginx:alpine` serve `/dist`
- [x] Buat `frontend/nginx.conf` — SPA config (try_files $uri /index.html), proxy `/api` ke backend (pakai `resolver` + variable upstream agar tak crash saat backend down)
- [x] Update `docker-compose.yml` dengan service:
  - `postgres` (existing) — named volume `pgdata` + `${POSTGRES_PORT:-5432}` agar tak tabrak Postgres lokal
  - `backend` — depends_on postgres (healthy), env vars, healthcheck, non-root user
  - `frontend` — depends_on backend (healthy), expose port 80
- [x] Buat `backend/cmd/server/main.go` — graceful shutdown (SIGTERM → Stop scheduler → Close DB)
- [x] Buat `.env.example` lengkap dengan dokumentasi tiap variabel
- [x] Smoke test script `scripts/smoke-test.sh`:
  ```bash
  # POST URL, trigger audit (dengan PSI_API_KEY valid), poll hingga done, assert status=done
  ```
- [x] Update README.md dengan:
  - Quick start (5 langkah)
  - Cara dapat PSI API key
  - Penjelasan variabel environment
  - Screenshot (placeholder)

### Verification

```bash
docker compose build
docker compose up -d
sleep 5
curl http://localhost/health          # 200 OK
curl http://localhost/api/v1/urls     # [] atau list URL
bash scripts/smoke-test.sh            # pass
docker compose down
```

### Exit Criteria

- `docker compose up` menjalankan seluruh stack tanpa error
- Frontend accessible di `http://localhost`
- API accessible di `http://localhost/api/v1`
- Smoke test pass end-to-end
- Graceful shutdown tanpa error saat `SIGTERM`

---

## Anti-Pattern Checklist (per Step)

Setiap step WAJIB menghindari:

- [x] **Blocking HTTP di handler** — PSI call harus via job channel, bukan inline di handler
- [x] **PSI API key di-hardcode** — harus dari environment variable
- [x] **No timeout pada HTTP client** — PSI call harus ada context timeout (60s)
- [x] **N+1 query** — list URL + last audit harus pakai single JOIN query, bukan loop
- [x] **AutoMigrate di production** — oke untuk MVP, tapi flag dengan `APP_ENV=development` guard
- [x] **Missing CORS** — frontend dan backend beda port, wajib CORS middleware
- [x] **Goroutine leak** — scheduler goroutine harus bisa di-stop via channel
- [x] **No error handling on PSI 429** — harus return `ErrRateLimited` dan log, bukan panic

---

## Parallel Execution Map

```
Session 1: Steps 1 → 2 (sequential, foundation)
Session 2: Steps 3 + 4 (parallel setelah Step 2)
Session 3: Step 5 (setelah Step 3)
Session 4: Step 6 (setelah Step 4)
Session 5: Step 7 (setelah Step 6)
Session 6: Step 8 (setelah semua selesai)
```

Estimasi: 6 sesi coding, masing-masing 1-3 jam tergantung scope.

---

## Plan Mutation Protocol

Jika ada perubahan requirement selama development:

1. Catat perubahan di bagian **Change Log** di bawah
2. Identifikasi steps yang terdampak
3. Update exit criteria dan task list step tersebut
4. Jangan jalankan step downstream sebelum step yang di-mutasi selesai divalidasi

### Change Log

- **Audit Step 1&2:** Added `LastAuditAt` to `models.URL`. Fixed PSI mapping (TTI -> INP). Added TODOs: CORS middleware, graceful shutdown logic, rate limiter, env validation. (2026-08-18)
- **Step 3 (PageSpeed Insights Service) Implementation:** Completed all tasks for PSI service including DTO mapping, error mapping, connection pooling, and tests. (2026-08-18)
- **Fixes:** Hardcoded DB credentials removed, PSI API injection patched, Tailwind v4 migration, fixed ESM/require issues, improved backend error handling & connection pooling. (2026-08-18)
- **Step 5 (Cron Scheduler) Implementation:** Implemented in-process scheduler using `robfig/cron/v3` logic with `time.Ticker`, query-based due-check, and async job enqueuing. Added `scheduler_test.go` with lifecycle and integration tests (Postgres-dependent). Wired to `main.go` with graceful shutdown. (2026-08-18)
- **Step 7 (Charts & History) Implementation:** Custom SVG charts (no chart.js — DESIGN.md line-style category treatment). Added `src/utils/{dateRange,chartData,format}.ts` + vitest (23 tests, TDD red-green). `ScoreHistoryChart.vue` (4 series: solid/dashed/dotted/thin, thresholds 50/90, tooltip, reduced-motion). `CoreWebVitalsChart.vue` (real units, per-metric target bars). `AuditHistoryPage.vue` + `AuditDetailPage.vue`, real router routes (was stubs). Fixed `api/audits.ts` response-shape mismatch with backend contract (backend returns plain array/object). Dashboard row → View History. (2026-08-18)
- **Step 8 (Docker + Polish) Implementation:** `backend/Dockerfile` (multi-stage golang:1.25-alpine→alpine:3.19, non-root, `tzdata`; builder 1.25 karena go.mod butuh ≥1.25.1 bukan 1.22 di plan). `frontend/Dockerfile` (node:20-alpine build → nginx:alpine). `frontend/nginx.conf` SPA + proxy `/api` via `resolver`+variable upstream (fix nginx `[emerg] host not found in upstream`). `docker-compose.yml`: +backend (healthcheck `wget /health`) +frontend, postgres named volume + `${POSTGRES_PORT:-5432}`, `version:` obsolete dihapus. `scripts/smoke-test.sh`, `.env.example` didokumentasikan, README lengkap, `.dockerignore` kedua sisi, Makefile +`smoke`. Verified: images build, stack up (postgres→5433), `/health` + `/api/v1` via nginx, SPA deep-link 200, smoke flow ke audit (fail wajar tanpa PSI key), graceful shutdown SIGTERM bersih, browser QA produksi 13/13 real checks. (2026-08-18)

---

_Blueprint generated: 2026-08-18 | Project: seo-checker | Mode: direct (no git)_
