# Baseline — Website Speed & SEO Checker

A web tool that wraps Google PageSpeed Insights (Lighthouse) to audit your
websites, store historical results per URL, and visualize score trends over
time. Single-user SaaS (MVP).

**Stack:** Go (Gin + GORM) · PostgreSQL · Vue 3 + TypeScript + Pinia + Tailwind v4 · PSI API · in-process cron scheduler.

## Quick Start (Docker — seluruh stack)

1. Copot `docker compose` CLI / Docker Desktop tersedia.
2. Copy `.env.example` ke `.env` dan isi `PSI_API_KEY`.
   ```
   cp .env.example .env
   ```
3. Build & jalankan seluruh stack:
   ```
   docker compose up -d --build
   ```
4. Buka aplikasi: **http://localhost** (frontend) · API: **http://localhost/api/v1**
5. Verifikasi:
   ```
   curl http://localhost/health
   bash scripts/smoke-test.sh
   ```

## Quick Start (Development — hot reload)

1. Install **Go ≥ 1.22**, **Node ≥ 22**.
2. Copy `.env.example` ke `.env`, isi `PSI_API_KEY`.
3. Jalankan database (opsional, atau pakai Postgres lokal):
   ```
   make db-up
   ```
4. Dua terminal:
   ```
   make dev-backend    # terminal 1 → http://localhost:8080
   make dev-frontend   # terminal 2 → http://localhost:5173
   ```

## Cara Mendapatkan PSI API Key

1. Buka [Google Cloud Console](https://console.cloud.google.com/) → buat/buka project.
2. Aktifkan API **PageSpeed Insights API**.
3. Buat credentials → **API key** → copy ke `PSI_API_KEY` di `.env`.
4. Restart backend agar key terbaca.

> Kuota gratis: 25.000 request/hari — lebih dari cukup untuk skala MVP (<50 URL, cek harian).

## Variabel Environment

| Variabel | Wajib | Default | Keterangan |
|---|---|---|---|
| `DATABASE_URL` | ✅ | — | PostgreSQL DSN. Saat Docker, di-override ke container `postgres`. |
| `PSI_API_KEY` | ✅* | — | Google PSI API key. (*Wajib agar audit sukses; tanpa key audit gagal.) |
| `API_TOKEN` | ⚠️ prod | — | Bearer untuk seluruh `/api/v1`. **Fail-fast: backend menolak start bila `APP_ENV=production` tanpa token.** |
| `BASIC_AUTH_USER` / `BASIC_AUTH_PASSWORD` | — | — | Basic-auth di pintu masuk nginx (opsional, direkomendasikan utk deploy publik). |
| `APP_ENV` | — | `development` | `production` mewajibkan `API_TOKEN`. |
| `APP_PORT` | — | `8080` | Port HTTP backend (internal). |
| `WORKER_CONCURRENCY` | — | `4` | Jumlah worker goroutine untuk antrian audit. |
| `RETENTION_DAYS` | — | `30` | Umur maksimum raw JSON audit sebelum dibersihkan scheduler (score/CWV tetap). |
| `ALLOWED_ORIGINS` | — | *(tak ada origin)* | Daftar origin CORS diizinkan (pisahkan koma), mis. `http://localhost:5173`. Kosong = **deny-by-default**: tak ada origin cross-origin yang diizinkan (same-origin via reverse-proxy nginx tak terpengaruh). `*` membuka CORS ke origin mana pun (tanpa credentials). |
| `GIN_MODE` | — | `debug` | Gin mode: `debug` / `release` / `test`. |
| `POSTGRES_PORT` | — | `5432` | Port yang dipublikasikan ke host utk container postgres. |

> **Deploy publik (minimum):**
> 1. Set `BASIC_AUTH_USER` + `BASIC_AUTH_PASSWORD` (prompt login browser di nginx).
> 2. Set `APP_ENV=production` **dan** `API_TOKEN` (backend fail-fast mewajibkannya).
> 3. Jalankan di belakang TLS (rekomendasi: Caddy / reverse proxy HTTPS), karena basic-auth tanpa TLS akan bocor.
>
> Schema database di-migrasi otomatis saat backend start menggunakan SQL
> versioned (`backend/internal/database/migrations/`, via golang-migrate).
> Punya rollback: setiap migrasi punya file `.down.sql`.

## Scripts

| Perintah | Fungsi |
|---|---|
| `make dev-backend` | Jalankan backend (Go) dengan hot-compile via `go run`. |
| `make dev-frontend` | Jalankan frontend (Vite dev server, proxy `/api` → `:8080`). |
| `make db-up` | Jalankan container Postgres. |
| `make db-down` | Hentikan container. |
| `make test-backend` | Jalankan seluruh test backend. Butuh `TEST_DATABASE_URL` (Postgres) agar test integrasi ikut jalan. |
| `make smoke` | Jalankan `scripts/smoke-test.sh` (butuh stack hidup + PSI key; set `API_TOKEN` bila backend dilindungi token). |

> **Backend toolchain:** dev lokal boleh `go 1.25.1`, tapi untuk produksi gunakan patch terbaru
> (`golang:1.25-alpine` di Dockerfile otomatis). Stdlib `< 1.25.13` punya vuln yang dipanggil
> kode ini (govulncheck). CI memakai `1.25.13`.

## Layout

```
backend/                     Go monorepo
  cmd/server/main.go         Wiring: DB, PSI service, scheduler, router
  internal/{config,database,models,handlers,services,scheduler}
frontend/                    Vue 3 + TS + Pinia + Tailwind
  src/{api,components,pages,stores,types,utils,router}
docker-compose.yml           postgres + backend + frontend (nginx)
scripts/smoke-test.sh        End-to-end smoke test
```

## License

Proprietary — internal project.