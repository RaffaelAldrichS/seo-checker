# Release, Rollback & Incident Runbook

> Alur rilis dan recovery untuk seo-checker. Stack: `docker compose`,
> Postgres 16 + backend Go + frontend nginx. Migrasi pakai golang-migrate
> (embedded), dihandle fungsi `database.Migrate` saat startup.

## Kata kunci rilis (vs migrasi data)

Ada 2 jenis perubahan yang perlu dipisahkan saat rilis:

1. **Perubahan kode saja** — backend/frontend tanpa perubahan schema DB.
   Hub-backward-compatible: image baru di-deploy, startup tidak mengubah schema.
2. **Perubahan schema DB** — ada file `.sql` baru di
   `backend/internal/database/migrations/`. Startup menjalankan `m.Up()` idempotent.

## Release (normal, non-breaking)

```bash
# 1. Di repo (sudah commit & push tag/release branch selesai)
TAG=v1.2.0
git tag $TAG && git push origin $TAG

# 2. Docker build dari checkout bersih (hindari dist/ node_modules lokal)
git checkout $TAG
docker compose up -d --build

# 3. Verifikasi
curl -fsS http://localhost/health                 # 200 {"status":"ok"} → DB OK

# 4. Smoke (butuh PSI key; kalau rate-limited = bukan bug aplikasi)
bash scripts/smoke-test.sh

# 5. (Schema-change case) verifikasi migrasi aplikasi berlalu lancar
docker compose logs backend | grep -i "migrations applied"
```

Pre-deploy checklist (dari audit):
- [ ] `API_TOKEN` & `VITE_API_TOKEN` set & sama (kalau deploy publik)
- [ ] `ALLOWED_ORIGINS` eksplisit (default deny — kosong menutup cross-origin)
- [ ] `APP_ENV=production`, `GIN_MODE=release`
- [ ] Backup terbaru ada (lihat `docs/ops/backup-restore.md`)
- [ ] CI hijau di tag: backend test (dengan Postgres service) + frontend type/build/test

## Rollback kode (tanpa schema change)

Untuk rilis yang hanya ubah kode, rollback = deploy image versi sebelumnya:

```bash
# Image sebelumnya masih ada di host Docker (tag `latest` lama / hash image).
# Bikin image lama: checkout commit/tag lama, build, naikkan.
git checkout $PREVIOUS_TAG
docker compose up -d --build
curl -fsS http://localhost/health
```

Karena migrasi idempotent dan backward-compatible, image baru yang sudah jalan
dengan schema baru tetap bisa jalan di bawah schema lama hanya bila kode versi
lama tidak akses kolom baru (aturan: kode lama selalu toleran — tetap hati-hati
untuk kolom non-nullable baru). Kalau ragu, pakai prosedur data rollback di bawah.

## Rollback data / migrasi (schema change)

Migrasi ini jalan otomatis saat startup, dua arah:

- **Forward:** `database.Migrate(db)` → `m.Up()` di startup.
- **Down / rollback manual:** gunakan CLI golang-migrate terhadap DB yang sama:

```bash
# Contoh: mundur 1 step (drop index/kolom terbaru)
docker compose exec -T postgres pg_dump -U postgres -d seo_checker --format=custom -f /tmp/pre.db  # backup dulu!

go run github.com/golang-migrate/migrate/v4/cmd/migrate@latest \
  -source file://backend/internal/database/migrations \
  -database "postgres://postgres:postgres@localhost:5432/seo_checker?sslmode=disable" \
  down 1

# Atau langsung dari Go test harness (pastikan test meng-clear data dulu):
#   go test ./internal/database -run TestMigrateDown
```

> **Urutan benar saat data rollback perlu:**
> 1. Backup data dulu (`pg_dump`) — jangan pernah rollback tanpa backup.
> 2. `migrate down 1` terhadap DB.
> 3. Deploy kode versi yang sesuai dengan schema itu.
> 4. Smoke.

Anti-pattern: rollback data tapi kode baru tetap terpasang (kode baru akan gagal
di kolom yang sudah tidak ada). Rollback schema **selalu** dibarengi rollback
kode.

## Incident playbook

### Backend sehat tapi API 500 berantai
- Cek `docker compose logs backend` — `DB_ERROR ...` → kemungkinan schema drift
  (kode lebih baru dari DB). Jalankan migrasi / rollback sesuai bagian atas.
- Cek `/health` — kalau `503`, DB unreachable: `docker compose ps postgres`.

### Audit selalu failed / rate-limited
- `error_message = "rate limited by Google PSI API"` = kuota/key PSI eksternal,
  bukan bug aplikasi. Validasi `PSI_API_KEY`, cek quota Google Cloud console.

### Scheduler berhenti mengaudit URL tertentu
- Kemungkinan ada run stale `pending/running` yang macet (mis. crash worker).
  Aplikasi punya startup recovery (`RecoverStaleRuns`, 30 menit). Untuk recovery
  manual cepat:

```sql
UPDATE audit_runs SET status='failed', error_message='manual recovery: stale run'
WHERE status IN ('pending','running') AND triggered_at < now() - interval '30 minutes';
```

- Kemudian restart backend agar scheduler but re-evaluate.

### Data hilang/tidak sinkron
- Restore dari backup terakhir (lihat backup-restore.md). Upgrade severity ke
  incident; hentikan `docker compose down -v` sembarang.

## Owner

- Deploy & migrasi: maintainer tunggal (single-user SaaS MVP). Hanya 1 orang
  deploy — koordinasi dengan siapa pun yang menyentuh `main.go`/`database.go`
  agar tidak dobel kerja (lihat analisis overlap commit).

## Audit trail

- Tiap rilis: tag git + command yang dipakai dicatat di changelog/PR.
- Backup: file `.dump` ber-timestamp; simpan >30 hari.

## Simpulan

Rilis normal aman; yang perlu diriset sebelum deploy publik: Login auth (API
token), HTTPS/TLS reverse proxy, backup harian terjadwal. Ini sudah minimal
gate untuk ship internal.