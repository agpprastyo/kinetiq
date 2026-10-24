## 📋 Fase 22: Codebase Splitting & Self-Hosted Engine Sanitization *(Public Release Prep)*



Menyiapkan distribusi open-source self-hosted yang aman dan bersih dari kode/rahasia monetisasi cloud:

- [ ] **1. Automated Sanitization Script (`scripts/export-self-hosted.sh`)**:
  - Script otomatis untuk mengekstrak core ingestion, worker, timescaleDB storage, analytics dashboard, dan SDK ke direktori distribusi mandiri.
  - Pengecualian mutlak (*exclusion rules*): Hapus kode billing (`apps/api/internal/billing`, Midtrans/Stripe), modul superadmin backoffice (`apps/api/internal/superadmin`, portal `/ops`), dan audit internal platform.
- [ ] **2. Self-Hosted Packaging & Standalone Verification**:
  - Verifikasi file `docker-compose.yml` 1-click self-hosted (TimescaleDB, Redis, Kinetiq API, Kinetiq Web) dapat berjalan sukses dari nol tanpa dependensi cloud.
  - Health check & automated regression test pada distribusi self-hosted hasil sanitasi.

---

