# Backup & Restore Runbook

> Target: self-hosted singgle-node deploy via `docker compose` (Postgres 16 di
> container `seo_checker_postgres`, volume `seo-checker_pgdata`).

## What data exists

| Data | Lokasi | Pentingnya |
|---|---|---|
| URLs + AuditRuns + RawJSON | Postgres `seo_checker` (volume Docker `pgdata`) | Satu-satunya state penting |
| `.env` (PSI_API_KEY, API_TOKEN, dll) | `./.env` di host | Sekret — ikut di-backup, jangan di-commit |
| Docker images | build local | Deterministik, bisa rebuild |
| Frontend dist | build-time | Deterministik, bisa rebuild |

Hanya Postgres + `.env` yang bukan "build-time" — itu yang di-backup.

## Backup (manual, harian)

```bash
# 1. Dump logical (compressible, friendly untuk restore lintas versi PG)
docker compose exec postgres pg_dump \
  -U postgres -d seo_checker \
  --format=custom \
  -f /tmp/seo_checker_$(date +%F).dump

# 2. Tarik keluar dari container ke host
docker cp seo_checker_postgres:/tmp/seo_checker_$(date +%F).dump \
  ./backups/seo_checker_$(date +%F).dump

# 3. Ikutkan .env (sekret) — simpan terpisah, akses terbatas
cp .env ./backups/.env.$(date +%F)

# 4. (Opsional) bootstrap index loop: rotasi — buang backup >30 hari
find ./backups -name 'seo_checker_*.dump' -mtime +30 -delete
```

Syarat: `backups/` harus di gitignore (`git check-ignore backups/` — tambahkan jika
belum). Jangan pernah commit `.dump`.

## Restore (target kosong atau rollback data)

```bash
# CATATAN: restore menimpa data. Hanya di environment yang disepakati mati.
docker compose exec -T postgres \
  pg_restore -U postgres -d seo_checker --clean --if-exists \
  < ./backups/seo_checker_2026-08-19.dump
```

Setelah restore, aplikasi akan jalan normal; schema dump custom termasuk
`schema_migrations`, jadi migrasi tidak double-apply di startup berikutnya
(`Migrate` no-op karena versi sudah cocok).

## Scheduling

Opsional tapi disarankan untuk publish: cron di host setiap 02:00:

```bash
0 2 * * * cd /path/to/seo-checker && docker compose exec -T postgres pg_dump -U postgres -d seo_checker --format=custom -f /tmp/db.dump && docker cp seo_checker_postgres:/tmp/db.dump ./backups/seo_checker_$(date +\%F).dump && docker compose exec -T postgres rm -f /tmp/db.dump
```

Verifikasi restore secara berkala (bulanan): restore ke `seo_checker_test`,
jalankan `go test ./...` dengan `TEST_DATABASE_URL` menunjuk ke situ.

## Pitfall

- `docker compose down -v` **menghapus volume** (`pgdata`) — jangan dieksekusi
  sebelum backup kecuali data sengaja dihancurkan.
- Jangan backup `raw_json` yang membengkak tanpa peduli retention: aplikasi sudah
  pruning otomatis via `RETENTION_DAYS` (default 30).