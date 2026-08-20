# Blueprint: Activate SOON Features (Monitors, Activity, Settings)

**Objective:** Mengaktifkan tiga sidebar menu yang diblock ("soon") menjadi fitur operasional penuh.
1. **Monitors (`/monitors`):** Halaman manajemen monitor terpusat dengan filter, toggle `is_active` instan, dan bulk actions.
2. **Activity (`/activity`):** Timeline audit runs global lintas URL dengan filter status dan tipe strategi.
3. **Settings (`/settings`):** Panel konfigurasi dinamis yang menyimpan PageSpeed API Key, Default Check Interval, dan Retention Days ke database (menimpa default .env).

---

## Step 1 — Database Migrations (Settings & Audit Runs Extension)

### Tasks
- [ ] Buat file migrasi SQL baru `backend/internal/database/migrations/0004_create_settings.up.sql`:
  ```sql
  CREATE TABLE IF NOT EXISTS settings (
      key VARCHAR(100) PRIMARY KEY,
      value TEXT NOT NULL,
      updated_at TIMESTAMPTZ NOT NULL
  );
  ```
- [ ] Buat file migrasi SQL `backend/internal/database/migrations/0004_create_settings.down.sql`:
  ```sql
  DROP TABLE IF EXISTS settings;
  ```
- [ ] GORM auto-migration atau database migrate runner akan otomatis menjalankan migrasi ini saat backend startup.

---

## Step 2 — Backend Models, Repository, & Service Updates

### Tasks
- [ ] Buat `backend/internal/models/setting.go`:
  ```go
  package models
  import "time"
  type Setting struct {
      Key       string    `gorm:"primaryKey;size:100" json:"key"`
      Value     string    `gorm:"not null" json:"value"`
      UpdatedAt time.Time `json:"updated_at"`
  }
  ```
- [ ] Buat `backend/internal/repository/setting_repository.go` dengan fungsi CRUD (`Get`, `Set`, `GetAll`).
- [ ] Modifikasi `backend/internal/services/psi_service.go` dan `backend/internal/scheduler/scheduler.go` agar membaca konfigurasi dinamis dari `SettingRepository` sebelum fallback ke environment variables (`Config`).

---

## Step 3 — Backend API Routes & Handlers

### Tasks
- [ ] Buat `backend/internal/handlers/settings_handler.go`:
  - `GET /api/v1/settings` -> return current settings (PSI API Key, Default Check Interval, Retention Days). Sensor API key di response (`AI_KEY_***`) demi keamanan.
  - `PUT /api/v1/settings` -> update settings values.
- [ ] Buat `backend/internal/handlers/activity_handler.go` (atau tambahkan di `audit_handler.go`):
  - `GET /api/v1/audits` (global list) -> return paginated list of audit runs across all URLs (JOIN urls table for labels) sorted by `triggered_at DESC`.
- [ ] Daftarkan endpoint di `backend/cmd/server/main.go`:
  - `GET /api/v1/settings`
  - `PUT /api/v1/settings`
  - `GET /api/v1/audits`

---

## Step 4 — Frontend Client & Stores Updates

### Tasks
- [ ] Update `frontend/src/types/index.ts` untuk menyertakan `Setting` interface dan audit run dengan URL relation.
- [ ] Update `frontend/src/api/audits.ts` untuk request `getGlobalAudits(limit, offset, status)`.
- [ ] Buat `frontend/src/api/settings.ts` untuk CRUD settings.
- [ ] Buat Pinia store `frontend/src/stores/settingsStore.ts` untuk me-manage state settings.

---

## Step 5 — Frontend Views: Monitors Page (`/monitors`)

### Tasks
- [ ] Daftarkan route `/monitors` di `frontend/src/router/index.ts`.
- [ ] Buat `frontend/src/pages/MonitorsPage.vue`:
  - Search bar & filter status (Active, Inactive).
  - Tabel monitor dengan checkbox selection.
  - Kolom list: URL, Interval, Status (toggle switch instan untuk memanggil API PUT `/urls/:id`), Last Score.
  - Bulk actions: "Check Selected Now", "Delete Selected".

---

## Step 6 — Frontend Views: Activity Page (`/activity`)

### Tasks
- [ ] Daftarkan route `/activity` di `frontend/src/router/index.ts`.
- [ ] Buat `frontend/src/pages/ActivityPage.vue`:
  - Timeline log audit run global.
  - Menampilkan status badge (GOOD, WATCH, POOR, RUNNING, PENDING, FAILED).
  - Tampilkan URL asal audit run tersebut.
  - Filter berdasarkan status audit run dan tipe strategi (mobile/desktop).
  - Link langsung ke detail audit `/audits/:id`.

---

## Step 7 — Frontend Views: Settings Page (`/settings`)

### Tasks
- [ ] Daftarkan route `/settings` di `frontend/src/router/index.ts`.
- [ ] Buat `frontend/src/pages/SettingsPage.vue`:
  - Form input untuk: PageSpeed API Key (dengan toggle show/hide), Default Check Interval (dropdown: 1 hour, 1 day, 1 week), dan Database Retention (days).
  - Tombol Save Settings.
  - Indikator status koneksi API (Check API Key status).

---

## Step 8 — Sidebar Activation & Verification

### Tasks
- [ ] Update `frontend/src/components/layout/AppSidebar.vue`:
  - Ganti path `#` menjadi `/monitors`, `/activity`, dan `/settings`.
  - Hilangkan label "SOON".
  - Aktifkan status active indicator untuk semua route.
- [ ] Jalankan linting dan unit testing di backend & frontend.
- [ ] Build seluruh stack dan verifikasi akhir.
