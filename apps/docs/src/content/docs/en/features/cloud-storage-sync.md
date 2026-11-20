---
title: Automated Cloud Storage Sync (S3 / R2 / GCS)
description: Scheduled gzip-compressed event exports to S3-compatible object storage for enterprise Data Lake portability.
---

**Automated Cloud Storage Sync** (Phase 17) enables scheduled exports of project event data directly to your own S3-compatible object storage (**AWS S3**, **Cloudflare R2**, **Google Cloud Storage**, or **MinIO**) for seamless Data Lake and Data Warehouse ingestion.

---

## Supported Providers

`S3StorageDriver` (`apps/api/internal/export/storage_driver.go`) uses AWS SDK v2 with custom endpoint support:

| Provider | `provider` value | Configuration Notes |
| :--- | :--- | :--- |
| **Amazon S3** | `s3` | Configure `region` (default `us-east-1`), `bucket_name`, and IAM credentials |
| **Cloudflare R2** | `r2` | Provide your R2 `endpoint_url` (`https://<account-id>.r2.cloudflarestorage.com`) |
| **Google Cloud Storage** | `gcs` | Use the GCS S3-compatible interoperability endpoint and HMAC keys |
| **MinIO / Local S3** | `minio` | Automatically enables `UsePathStyle = true` for MinIO and localhost endpoints |

---

## Export Format & Credential Security

- **Gzip Compression**: The sync worker (`apps/api/internal/export/sync_worker.go`) uploads compressed archives (`Content-Type: application/gzip`, `Content-Encoding: gzip`) under `prefix_path` (defaults to `kinetiq-events`).
- **Sync Scheduling & Status**: Supports `hourly` and `daily` schedules and tracks `last_sync_at`, `last_sync_status`, and `last_error_message` in `project_storage_sync`.
- **Secret Masking**: `secret_access_key` is never returned in plaintext; `GET` responses always mask it as `********`. Sending an empty string or `********` on `PUT` preserves the existing secret.

---

## Dashboard & REST API

Manage storage sync settings from **Project Settings**:

```text
/app/projects/[projectId]/settings
```

### 1. Get Storage Sync Configuration

```http
GET /api/v1/projects/:projectID/storage-sync
```

### 2. Create or Update Configuration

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

### 3. Test Bucket Connection

```http
POST /api/v1/projects/:projectID/storage-sync/test
```

Executes an S3 `HeadBucket` check to validate bucket reachability and credentials before enabling automated syncs.
