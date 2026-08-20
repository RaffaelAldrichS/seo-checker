# Blueprint: Opportunity Explorer & Dual-Strategy Tracking

**Objective:** Meningkatkan value produk "Baseline" dengan dua fitur utama:
1. **Opportunity Explorer:** Menampilkan detail rekomendasi perbaikan (Lighthouse audits recommendations) dari payload raw JSON ke UI, sehingga pengguna tahu cara memperbaiki skor (tidak sekadar melihat skor jelek).
2. **Dual-Strategy Tracking (Desktop & Mobile):** Menambahkan kapabilitas untuk mengukur performa website pada simulasi device Desktop secara berdampingan dengan Mobile (yang saat ini merupakan hardcoded default).

**Mode:** Direct (edit-in-place per step).

---

## Decision Log

| Keputusan | Pilihan | Alasan |
| --- | --- | --- |
| **Strategy Field** | Tambah kolom `strategy` di `AuditRun` | Membedakan hasil audit desktop vs mobile secara eksplisit. Default ke "mobile" untuk data lama. |
| **Pemicu Dual-Audit** | Saat "Check Now" ditekan, trigger 2 job (Mobile & Desktop) | Menghasilkan observabilitas lengkap. Tampilan utama memisahkan grafik atau memberi toggle "Mobile / Desktop". |
| **Parsing JSON** | Parse dari `RawJSON` di frontend | JSON sudah tersimpan di DB. Mengurai di frontend lebih murah, tidak membebani backend, dan UI bisa sangat dinamis (progressive disclosure). |

---

## Step Dependency Graph

```text
Step 1 (DB Schema & Model Update)
    └── Step 2 (Backend Service & Handler Update)
            └── Step 3 (Frontend API & Store Update)
                    ├── Step 4 (UI: Dual-Strategy Toggle & Charts)
                    └── Step 5 (UI: Opportunity Explorer / Recommendations)
```

Steps 4 & 5 dapat dikerjakan secara paralel setelah Step 3 selesai.

---

## Step 1 — Database Schema & Model Update

**Context brief:** Modifikasi tabel `audit_runs` untuk menyimpan strategi ("mobile" atau "desktop"). Pada desain saat ini, PSI API default ke mobile.
### Tasks

- [x] Ubah `internal/models/audit_run.go` — Tambahkan field `Strategy string `json:"strategy" gorm:"size:20;not null;default:'mobile'"` pada struct `AuditRun`.
- [x] Buat file migrasi SQL baru di `backend/internal/database/migrations/`:
  - `0003_add_strategy_to_audit_runs.up.sql`: `ALTER TABLE audit_runs ADD COLUMN strategy VARCHAR(20) NOT NULL DEFAULT 'mobile';`
  - `0003_add_strategy_to_audit_runs.down.sql`: `ALTER TABLE audit_runs DROP COLUMN strategy;`
- [x] Update seed data (`internal/database/seed.go`) jika perlu.

### Exit Criteria
- `go run cmd/server/main.go` berjalan lancar.
- Database ter-update: kolom `strategy` ada di tabel `audit_runs`.

---

## Step 2 — Backend Service & Handler Update

**Context brief:** Modifikasi service PSI dan Handler agar mendukung dua strategi. Pada cron scheduler atau manual trigger, panggil dua kali (sekali untuk mobile, sekali untuk desktop). 

### Tasks
- [x] Buka `internal/handlers/audit_handler.go`. Di `TriggerAudit`, loop `[]string{"mobile", "desktop"}`. Insert dua record `AuditRun` berstatus "pending" (satu mobile, satu desktop), dan push dua job ke antrian. Return array/object berisi daftar `AuditRun` yang baru di-*trigger* (atau pastikan respon mendukung multiple IDs).
- [x] Update `internal/scheduler/scheduler.go`. Pada saat trigger cron, loop strategi ("mobile", "desktop") dan masukkan dua job ke `jobChan`.
- [x] Karena perubahan payload `POST /api/v1/urls/:url_id/audits` (mengembalikan 2 ID atau array list job), sesuaikan format HTTP Response jika diperlukan, jangan merusak backward compatibility sembarangan.

### Exit Criteria
- Unit tests di handler & scheduler diperbarui dan pass.
- Endpoint POST trigger audit mereturn data (atau list) yang menyertakan informasi strategy "mobile" dan "desktop".

---

## Step 3 — Frontend API & Store Update

**Context brief:** Sinkronkan Typescript types di Vue agar mengenali field `strategy`. Sesuaikan Store untuk menangani respon multiple audit runs jika pengguna menekan "Check Now".

### Tasks
- [x] Edit `frontend/src/types/index.ts`: Tambahkan `strategy: 'mobile' | 'desktop'` pada interface `AuditRun`.
- [x] Edit `frontend/src/stores/auditStore.ts`:
  - Ubah fungsi `triggerAudit` untuk bisa menerima list `AuditRun` jika backend mereturn array.
  - Modifikasi polling logic: poll *semua* ID yang dikembalikan (mobile & desktop) sampai keduanya `done` / `failed`.
- [x] Sesuaikan Store agar bisa mem-filter chart/tabel berdasarkan `strategy`.

### Exit Criteria
- `npm run type-check` pass.
- Tidak ada error type saat "Check Now" ditekan.

---

## Step 4 — UI: Dual-Strategy Toggle & Charts

**Context brief:** UI (Dashboard & AuditHistory) saat ini menggabungkan semua data. Dengan ada "desktop" & "mobile", chart akan kacau jika ditarik semua. Buat toggle/tab untuk memisahkan pandangan data (Mobile vs Desktop).

### Tasks
- [x] Di `frontend/src/pages/UrlDetailPage.vue` & `frontend/src/pages/AuditHistoryPage.vue`:
  - Tambahkan Toggle/Tab Button (BaseButton group): "📱 Mobile" vs "💻 Desktop".
  - Gunakan `computed` property untuk memfilter `auditStore.audits` berdasarkan strategy yang dipilih.
  - Lempar data *filtered* ke komponen `ScoreHistoryChart` dan `CoreWebVitalsChart`.
- [x] Di `frontend/src/pages/DashboardPage.vue`:
  - Di tabel `Monitored Sites`, tampilkan skor dari strategy "mobile" (sebagai standar default) atau tambahkan indikator skor M vs D.

### Exit Criteria
- Chart historis tidak zigzag (karena data mobile & desktop bercampur).
- Toggle berfungsi mengubah data chart dengan mulus (animasi/transition Vue berjalan baik).

---

## Step 5 — UI: Opportunity Explorer (Recommendations)

**Context brief:** Payload `RawJSON` dari PageSpeed menyimpan data peluang perbaikan di `lighthouseResult.audits` (semua item yang berawalan tertentu, memiliki `details.type = 'opportunity'`, dsb). Munculkan ini di halaman Detail Audit.

### Tasks
- [x] Edit `frontend/src/pages/AuditDetailPage.vue`.
- [x] Tambahkan bagian baru (seksi) di bawah skor CWV: **"Opportunities & Diagnostics"**.
- [x] Buat utilitas TS: Parse `raw_json.lighthouseResult.audits`.
  - Filter item yang nilai `score` < 1 (atau memiliki `details.type === 'opportunity'`).
  - Sortir berdasarkan `details.overallSavingsMs` (waktu simpan tertinggi = paling berdampak).
- [x] Buat UI list/card sederhana:
  - Tampilkan `title` (misal: "Reduce unused CSS").
  - Tampilkan `displayValue` (misal: "Potential savings of 320 ms").
  - Tampilkan deskripsi pendek (dari `description` bawaan Lighthouse).
  - Tampilan harus *quietly precise*, konsisten dengan aturan `DESIGN.md` (Gunakan font Geist Sans, batasi warna pada status saja).

### Exit Criteria
- Halaman Audit Detail menampilkan minimal 3-5 peluang perbaikan terbesar dari `RawJSON`.
- Jika data `RawJSON` kosong, bagian ini disembunyikan.
- UI tidak terlihat *cluttered* (sesuai *Anti-Slop* guidelines di `DESIGN.md`).

---

_Blueprint generated for baseline MVP expansion._