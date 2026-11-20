---
title: Automated Cloud Storage Sync (S3 / R2 / GCS)
description: Ekspor dan sinkronisasi data event terjadwal dalam format Gzip ke object storage kompatibel S3 untuk kebutuhan Data Lake enterprise.
---

**Automated Cloud Storage Sync** (Fase 17) memungkinkan pemilik proyek mengekspor data event secara terjadwal ke bucket object storage milik sendiri (**AWS S3**, **Cloudflare R2**, **Google Cloud Storage**, atau **MinIO**) agar mudah diintegrasikan dengan Data Warehouse maupun Data Lake internal.

---

## Provider yang Didukung

Driver `S3StorageDriver` (`apps/api/internal/export/storage_driver.go`) menggunakan AWS SDK v2 dengan dukungan custom endpoint:

| Provider | Nilai `provider` | Catatan Konfigurasi |
| :--- | :--- | :--- |
| **Amazon S3** | `s3` | Tentukan `region` (default `us-east-1`), `bucket_name`, dan kredensial IAM |
| **Cloudflare R2** | `r2` | Isi `endpoint_url` R2 (`https://<account-id>.r2.cloudflarestorage.com`) |
| **Google Cloud Storage** | `gcs` | Gunakan S3 interoperability endpoint & HMAC key |
| **MinIO / Local S3** | `minio` | Otomatis mengaktifkan `UsePathStyle = true` untuk endpoint MinIO/localhost |

---

## Format Ekspor & Keamanan Kredensial

- **Kompresi Gzip**: Worker sinkronisasi (`apps/api/internal/export/sync_worker.go`) mengompresi batch event dengan `Content-Type: application/gzip` dan `Content-Encoding: gzip` di bawah direktori `prefix_path` (default `kinetiq-events`).
- **Jadwal Sinkronisasi**: Mendukung frekuensi `hourly` maupun `daily`, dengan pelacakan status (`last_sync_at`, `last_sync_status`, `last_error_message`) pada tabel `project_storage_sync`.
- **Masking Secret**: Nilai `secret_access_key` tidak pernah dikembalikan secara terbuka oleh API; endpoint `GET` selalu menyamarkannya sebagai `********`. Saat memperbarui konfigurasi tanpa mengganti secret, kirim nilai kosong atau `********` untuk mempertahankan secret tersimpan.

---

## Konfigurasi via Dashboard & REST API

Pengaturan Cloud Storage Sync tersedia pada halaman **Project Settings**:

```text
/app/projects/[projectId]/settings
```

### 1. Ambil Konfigurasi Sync

```http
GET /api/v1/projects/:projectID/storage-sync
```

### 2. Simpan / Perbarui Konfigurasi Sync

```http
PUT /api/v1/projects/:projectID/storage-sync
Content-Type: application/json

{
  "provider": "r2",
  "bucket_name": "analytics-datalake",
  "endpoint_url": "https://<account-id>.r2.cloudflarestorage.com",
  "region": "auto",
  "access_key_id": "AKIA...",
  "secret_access_key": "SECRET...",
  "prefix_path": "kinetiq-events",
  "frequency": "daily",
  "is_enabled": true
}
```

### 3. Uji Koneksi Bucket

```http
POST /api/v1/projects/:projectID/storage-sync/test
```

Memverifikasi akses bucket menggunakan operasi `HeadBucket` sebelum mengaktifkan jadwal sinkronisasi.
