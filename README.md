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
| `API_TOKEN` | — | kosong | Jika diisi, seluruh `/api/v1` butuh header `Authorization: Bearer <API_TOKEN>`. **Wajib saat deploy publik.** |
| `VITE_API_TOKEN` | — | — | Build-time token frontend (nilai sama dengan `API_TOKEN`), dikirim sebagai Bearer ke backend. |
| `APP_PORT` | — | `8080` | Port HTTP backend. |
| `APP_ENV` | — | `development` | `production` menonaktifkan AutoMigrate. |
| `WORKER_CONCURRENCY` | — | `4` | Jumlah worker goroutine untuk antrian audit. |
| `ALLOWED_ORIGINS` | — | `http://localhost` | Origin CORS diizinkan (pisahkan dengan koma). `*` membuka CORS tanpa credentials. |
| `GIN_MODE` | — | `debug` | Gin mode: `debug` / `release` / `test`. |

> **Deploy publik:** set `API_TOKEN` (backend) dan `VITE_API_TOKEN` (frontend) dulu.
> Build frontend **setelah** `API_TOKEN` ditentukan, karena token frontend di-compile saat build.
> Layering tambahan: jalankan di belakang reverse proxy dengan basic-auth dan TLS.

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

## Screenshots

> Tambahkan screenshot: Dashboard, Audit History (chart), Audit Detail.
> *(placeholder)*

![Dashboard](docs/screenshots/dashboard.png "Dashboard")
![History](docs/screenshots/history.png "Audit History")

## License

Proprietary — internal project.