## ✅ Fase 8: Advanced Product Analytics — User Retention Heatmap & Cohort Matrix *(100% SELESAI)*



Meningkatkan kedalaman analisis produk ke level enterprise (setara Mixpanel/PostHog):

- [x] **1. Backend Cohort Retention Engine (`apps/api/internal/analytics`)**:
  - SQL kueri efisien untuk menghitung N-Day (Day 0, 1, 7, 14, 30) dan N-Week retention rate berdasarkan `distinct_id` / `user_id`.
  - Definisi initial event (misal: `signup` atau `app_opened`) vs return event (misal: `feature_used` atau `purchase`).
  - Endpoint REST API: `GET /api/v1/projects/:projectId/analytics/retention`.
- [x] **2. Retention Heatmap Grid UI**:
  - Tabel matriks kohort interaktif di halaman proyek dashboard (`/app/projects/[projectId]`) dengan degradasi warna emerald (gradien intensitas persentase retensi).
  - Filter rentang tanggal dan segmentasi kohort (Harian / Mingguan).

---

