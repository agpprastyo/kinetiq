## ✅ Fase 5: Superadmin Backoffice, DLQ Management & Skala Produksi *(100% SELESAI)*



- [x] **1. User Admin Directory & Email Outbox Inspector** di `/app/settings`.
- [x] **2. Dead-Letter Queue (DLQ) Inspector & 1-Click Replay Engine (`event_dead_letters`)**:
  - REST API: `GET /api/v1/admin/dlq`, `POST /api/v1/admin/dlq/replay/:id`, `POST /api/v1/admin/dlq/replay-all`, `DELETE /api/v1/admin/dlq/:id`, `DELETE /api/v1/admin/dlq`.
  - UI Backoffice: Tab **Resilience & DLQ** di `/app/settings` dengan live badge status, metric cards (Pending, Replayed, Total), detail modal inspeksi payload JSON, 1-click Replay to stream, Replay All, dan Purge.
- [x] **3. Production Database Hardening & Storage Optimization**:
  - PostgreSQL BRIN (Block Range Index) time-series index `idx_events_occurred_at_brin` untuk efisiensi kueri miliaran baris `events`.
  - Indeks komposit `idx_dead_letters_project_failed` dan status kolom `replayed_at` di `event_dead_letters`.
  - Rolling Redis stream trimming (`XTrimMaxLenApprox`) di worker ingestion consumer untuk membatasi konsumsi memori tak terbatas.

---

