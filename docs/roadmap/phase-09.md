## ✅ Fase 9: Custom Dashboard Insights & Saved Charts (Widget Builder) *(100% SELESAI)*



Memberikan fleksibilitas bagi pengguna untuk menyusun metrik dashboard sesuai kebutuhan bisnis spesifik:

- [x] **1. Schema & Backend Custom Widgets**:
  - Tabel `project_insights` / `custom_widgets` (nama widget, tipe visualisasi: bar/line/metric, aggregation: count/unique/sum, target event, dan filter properti).
  - CRUD REST API: `GET/POST/PUT/DELETE /api/v1/projects/:projectId/insights`.
- [x] **2. Interactive Widget Builder UI**:
  - Modal "Add Custom Insight / Widget" dengan live preview chart.
  - Custom insight widget grid di Bento dashboard proyek (`/app/projects/[projectId]`) dengan auto-computed real-time values.

---

