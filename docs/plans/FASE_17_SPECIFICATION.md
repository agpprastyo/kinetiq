# Technical Specification: Fase 17 — Enterprise Data Portability: Automated Cloud Storage Sync (S3/R2/GCS)

## 1. Executive Summary & Objective

Saat ini, Kinetiq hanya menyediakan ekspor event manual berbasis stream HTTP (`GET /api/v1/projects/:projectId/export?format=csv|json`). Pendekatan manual ini tidak memadai untuk kebutuhan Enterprise Data Warehouse (Snowflake, BigQuery, Databricks, ClickHouse) yang memerlukan sinkronisasi data raw secara otomatis, terkompresi, dan terjadwal ke cloud storage milik mereka sendiri tanpa batasan timeout HTTP browser.

**Tujuan Fase 17**:
1. **Scheduled Automated Batch Exporter**:
   - Background worker berkala (setiap jam atau setiap hari pada pukul 00:00 UTC) yang mengekspor seluruh raw event baru ke format terkompresi `JSONL.gz` (`application/gzip`).
   - Partisi direktori berbasis tanggal standar Data Lake: `s3://bucket-name/kinetiq/project_id=.../year=YYYY/month=MM/day=DD/events-HH00.jsonl.gz`.
2. **Multi-Cloud S3-Compatible Storage Driver (`apps/api/internal/export`)**:
   - Mendukung AWS S3, Cloudflare R2, Google Cloud Storage (GCS via S3 interoperability), dan MinIO lokal.
   - Endpoint uji koneksi kredensial (*Test Bucket Connection*) sebelum konfigurasi disimpan.
3. **Data Export & Cloud Sync Settings UI (`apps/web`)**:
   - Menu manajemen integrasi cloud storage di rute `/app/projects/[projectId]/settings` (Tab Storage Sync).

---

## 2. Analisis Arsitektur & Perubahan Teknis (To-Be Architecture)

### Komponen 1: Database Schema & Storage Configuration (`migrations/app/`)
- Tambahkan tabel baru untuk menyimpan konfigurasi bucket per-proyek:
  ```sql
  -- Migration: 000019_create_project_storage_sync.up.sql
  CREATE TABLE IF NOT EXISTS project_storage_sync (
      id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
      project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
      provider VARCHAR(32) NOT NULL DEFAULT 's3', -- 's3', 'r2', 'gcs', 'minio'
      bucket_name TEXT NOT NULL,
      endpoint_url TEXT NOT NULL DEFAULT '', -- custom endpoint for R2 / MinIO
      region VARCHAR(64) NOT NULL DEFAULT 'us-east-1',
      access_key_id TEXT NOT NULL,
      secret_access_key TEXT NOT NULL,
      prefix_path TEXT NOT NULL DEFAULT 'kinetiq-events',
      frequency VARCHAR(32) NOT NULL DEFAULT 'daily', -- 'hourly', 'daily'
      is_enabled BOOLEAN NOT NULL DEFAULT TRUE,
      last_sync_at TIMESTAMPTZ DEFAULT NULL,
      last_sync_status VARCHAR(32) NOT NULL DEFAULT 'idle', -- 'idle', 'syncing', 'success', 'failed'
      last_error_message TEXT DEFAULT NULL,
      created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
      updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
      CONSTRAINT uq_project_storage UNIQUE (project_id)
  );

  CREATE INDEX IF NOT EXISTS idx_project_storage_sync_active
  ON project_storage_sync (is_enabled, frequency, last_sync_at);
  ```

---

### Komponen 2: Cloud Storage Client & Sync Worker (`apps/api/internal/export`)
- **Package**: `apps/api/internal/export/`
- **File Baru**:
  1. `storage_driver.go`:
     - Menggunakan AWS SDK for Go v2 (`github.com/aws/aws-sdk-go-v2/service/s3`).
     - Menyediakan method `TestConnection(ctx context.Context, cfg StorageConfig) error`.
     - Menyediakan method `UploadGzip(ctx context.Context, cfg StorageConfig, key string, data io.Reader) error`.
  2. `sync_worker.go`:
     - Scheduler loop yang memeriksa proyek aktif yang jatuh tempo sync.
     - Melakukan streaming kueri event pada rentang waktu sync (`occurred_at >= last_sync_at AND occurred_at < current_sync_time`).
     - Melakukan kompresi on-the-fly via `gzip.Writer` ke format `jsonl.gz`.
     - Mengunggah file ke bucket tujuan dengan retry and idempotency.
     - Memperbarui `last_sync_at = current_sync_time` dan `last_sync_status = 'success'`.
  3. `handler.go`:
     - `GET /api/v1/projects/:projectId/storage-sync` (ambil konfigurasi saat ini tanpa membocorkan `secret_access_key`).
     - `PUT /api/v1/projects/:projectId/storage-sync` (simpan/update kredensial bucket).
     - `POST /api/v1/projects/:projectId/storage-sync/test` (uji koneksi bucket instan).
     - `POST /api/v1/projects/:projectId/storage-sync/trigger` (manual sync trigger untuk on-demand export).

---

### Komponen 3: Frontend Storage Sync Settings UI (`apps/web`)
- **Lokasi**: [`apps/web/src/routes/app/projects/[projectId]/settings/+page.svelte`](file:///home/agprastyo/orca/workspaces/streampulse-mvp/project-manager/apps/web/src/routes/app/projects/[projectId]/settings/+page.svelte) (Tab "Cloud Storage Sync")
- **Fitur UI**:
  - Pilihan provider: AWS S3, Cloudflare R2, MinIO, Google Cloud Storage.
  - Input form: Bucket Name, Region, Endpoint URL (untuk R2/MinIO), Access Key ID, Secret Access Key, Sync Frequency (Hourly / Daily).
  - Tombol **"Test Connection"** dengan status pill interaktif (*"Connection verified successfully"*).
  - Indikator status sync terakhir: Timestamp rilis sync terakhir, volume event tersinkron, dan pesan error jika gagal.

---

## 3. Acceptance Criteria & Quality Gates

### Backend (`apps/api`):
- [ ] File migrasi database `000019_create_project_storage_sync.up.sql` dan `.down.sql` dibuat dengan benar.
- [ ] Unit & Seam test `TestStorageDriver_TestConnection`:
  - Mengembalikan validasi sukses saat bucket valid dan error saat kredensial/bucket salah.
- [ ] Unit test `TestSyncWorker_UploadGzip`:
  - Memverifikasi raw event di-stream, di-compress menjadi `gzip`, dan di-upload dengan path partisi waktu yang tepat.
- [ ] Masking rahasia: Endpoint `GET /storage-sync` tidak pernah mengembalikan plain `secret_access_key` (hanya `********`).
- [ ] Seluruh unit test Golang lulus: `go test ./internal/export/...`.

### Frontend (`apps/web`):
- [ ] Form konfigurasi Cloud Storage Sync muncul pada Settings proyek.
- [ ] Aksi "Test Connection" memberikan feedback alert/toast yang ramah.
- [ ] Validasi build dan type check lulus: `bun run check && bun run build`.
