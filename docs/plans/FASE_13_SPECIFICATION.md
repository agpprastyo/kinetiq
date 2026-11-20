# Technical Specification: Fase 13 — Developer Experience & Alerting Resilience

## 1. Executive Summary & Objective

Fase 13 berfokus pada dua peningkatan signifikan untuk kenyamanan developer (DX) dan keandalan sistem peringatan (*alerting resilience*):
1. **Live Stream Inspector & Developer Tooling (`/app/projects/[projectId]/live`)**:
   - Mempermudah developer saat melakukan integrasi dan debugging data real-time dari SDK Kinetiq.
   - Menyediakan fitur instan: **"Copy as cURL"**, **"Copy Raw JSON"**, dan filter properti di feed SSE tanpa harus membuka terminal atau logs database.
2. **Alerting Resilience, Smart Snooze, & Auto-Recovery**:
   - Mencegah fenomena *alert fatigue* (kelelahan akibat spam alert berulang ke Slack/Discord/Telegram).
   - Memberikan mekanisme penundaan notifikasi sementara (**Snooze Alert** selama 1 jam, 6 jam, atau 24 jam).
   - Mengirimkan event **"Recovered / Resolved"** secara otomatis ketika volume atau status alert telah kembali ke batas normal di bawah threshold.

---

## 2. Analisis Arsitektur & Perubahan Teknis (To-Be Architecture)

### Komponen 1: Live Stream Inspector & Developer Tooling (`apps/web`)
- **Lokasi Utama**: [`apps/web/src/routes/app/projects/[projectId]/live/+page.svelte`](file:///home/agprastyo/orca/workspaces/streampulse-mvp/project-manager/apps/web/src/routes/app/projects/[projectId]/live/+page.svelte)
- **Kebutuhan Teknis**:
  1. **Quick Action Copy**:
     - Tombol **"Copy as cURL"** pada setiap baris event atau dalam expanded details:
       ```bash
       curl -X POST http://localhost:8080/api/v1/projects/<project_id>/events \
         -H "Content-Type: application/json" \
         -H "Authorization: Bearer <API_KEY>" \
         -d '{"event_name": "...", "distinct_id": "...", "properties": {...}}'
       ```
     - Tombol **"Copy Raw JSON"** dengan visual feedback (clipboard toast / icon checkmark sementara).
  2. **Enhanced Live Filtering**:
     - Filter pencarian saat ini mencocokkan `name` dan `distinct_id`. Perlu diperluas untuk mencocokkan string di dalam `properties` (misal mencari `amount`, `plan: pro`, dll).
  3. **Event Stream Counter & Rate Gauge**:
     - Tampilkan metrik laju event (*events per second / minute*) yang tiba di tab live stream agar developer dapat melihat throughput secara visual.

---

### Komponen 2: Alerting Resilience, Smart Snooze, & Auto-Recovery (`apps/api` & `apps/web`)

#### A. Database Migration & Schema
- Tambahkan kolom baru pada tabel `alert_rules`:
  ```sql
  ALTER TABLE alert_rules
  ADD COLUMN IF NOT EXISTS snoozed_until TIMESTAMPTZ DEFAULT NULL,
  ADD COLUMN IF NOT EXISTS status VARCHAR(32) NOT NULL DEFAULT 'healthy'; -- 'healthy', 'firing', 'snoozed'
  ```

#### B. Backend Alerting Engine (`apps/api/internal/alerting`)
- **Files**:
  - `apps/api/internal/alerting/repository.go`
  - `apps/api/internal/alerting/service.go`
  - `apps/api/internal/alerting/handler.go`
  - `apps/api/internal/alerting/evaluator.go`
  - `apps/api/internal/alerting/dispatcher.go`
- **Logic Smart Snooze**:
  - Endpoint baru: `POST /api/v1/projects/:projectId/alerts/rules/:ruleId/snooze`
    - Body payload: `{ "duration_hours": 1 }` (opsi: 1, 6, 24).
    - Memperbarui `snoozed_until = NOW() + INTERVAL '<N> hours'`.
  - Pada `EvaluateAndTrigger`:
    - Jika `rule.SnoozedUntil != nil && now.Before(*rule.SnoozedUntil)`, abaikan evaluasi (jangan kirim notifikasi).
- **Logic Auto-Recovery Notification**:
  - Ketika sebuah rule sebelumnya berstatus `firing`, dan evaluasi window saat ini menghasilkan count di bawah threshold:
    - Kirim notifikasi **"🟢 Alert Recovered: <Rule Name>"** ke channel aktif (Slack / Discord / Telegram / Webhook).
    - Update status rule kembali menjadi `healthy`.

#### C. Frontend Alerting Management (`apps/web`)
- **Lokasi**: [`apps/web/src/routes/app/projects/[projectId]/settings/+page.svelte`](file:///home/agprastyo/orca/workspaces/streampulse-mvp/project-manager/apps/web/src/routes/app/projects/[projectId]/settings/+page.svelte) (Tab Alerts)
- **Tampilan UI**:
  - Badge status per-rule: `Healthy` (hijau), `Firing` (merah), `Snoozed` (kuning).
  - Aksi dropdown / menu: *"Snooze for 1 hour"*, *"Snooze for 6 hours"*, *"Snooze for 24 hours"*, *"Cancel Snooze"*.
  - Indikator waktu sisa snooze jika sedang aktif.

---

## 3. Acceptance Criteria & Quality Gates

### Backend (`apps/api`):
- [ ] Migrasi database `000016_add_alert_rule_snooze_and_recovery.up.sql` dan `.down.sql` dibuat dengan benar.
- [ ] Unit test `TestAlertService_Snooze` memverifikasi bahwa alert disupresi saat `snoozed_until` masih aktif di masa depan.
- [ ] Unit test `TestAlertService_Recovery` memverifikasi pengiriman notifikasi recovery saat kondisi alert kembali normal dari status `firing`.
- [ ] Endpoint `POST /api/v1/projects/:projectId/alerts/rules/:ruleId/snooze` mengembalikan response `200 OK` dan status valid.
- [ ] Seluruh unit test Golang lulus: `go test ./internal/alerting/...`.

### Frontend (`apps/web`):
- [ ] Tombol *"Copy as cURL"* dan *"Copy JSON"* berfungsi dengan lancar di feed `/app/projects/[projectId]/live`.
- [ ] Filter teks pada live feed berhasil mencari key dan value pada `properties`.
- [ ] Komponen tombol snooze tersedia pada daftar alert rules di settings.
- [ ] Type check dan validasi build lulus: `bun run check && bun run build`.
