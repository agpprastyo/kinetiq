## 📋 Fase 17: Enterprise Data Portability — Automated Cloud Storage Sync (S3/R2/GCS) *(Fitur Baru)*



Mencegah *vendor lock-in* dan memberikan kebebasan akses data bagi tim data warehouse / BI:

- [ ] **1. Scheduled Data Batch Exporter**:
  - Background export job harian/mingguan yang mengekspor seluruh raw event ke format terkompresi `JSONL.gz` atau `Apache Parquet`.
  - Integrasi multi-cloud storage: AWS S3, Cloudflare R2, dan Google Cloud Storage via S3-compatible API.
- [ ] **2. Storage Integration Settings UI**:
  - Menu konfigurasi bucket storage di `/app/projects/[projectId]/settings` dengan validasi kredensial dan tes koneksi langsung.

---

