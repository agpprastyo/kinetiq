# Backup & Restore Guide (PostgreSQL)

Kinetiq stores all telemetry events, projects, users, and analytics aggregates in PostgreSQL (TimescaleDB). This guide covers automated backups and restores using the built-in scripts in `scripts/`.

---

## 1. Automated Backup (`scripts/backup-postgres.sh`)

The `scripts/backup-postgres.sh` script creates compressed `pg_dump` archives with SHA-256 checksums, enforces local retention, and optionally uploads to any S3-compatible bucket (AWS S3, Cloudflare R2, MinIO, GCS).

### Local Backup

```bash
export DATABASE_URL="postgres://kinetiq:kinetiq_secure_password@localhost:5432/kinetiq?sslmode=disable"

./scripts/backup-postgres.sh \
  --local-dir /var/backups/kinetiq \
  --retention-days 14
```

### S3 / Cloudflare R2 / MinIO Backup

```bash
./scripts/backup-postgres.sh \
  --local-dir /var/backups/kinetiq \
  --s3-bucket my-kinetiq-backups \
  --s3-prefix prod \
  --s3-endpoint https://<account-id>.r2.cloudflarestorage.com
```

### Dry Run

Verify options and retention logic without touching the database or S3:

```bash
./scripts/backup-postgres.sh --dry-run
```

---

## 2. Restore from Backup (`scripts/restore-postgres.sh`)

The `scripts/restore-postgres.sh` script verifies the `.sha256` checksum (unless `--skip-checksum` is passed) and restores the `.dump` archive into your target PostgreSQL instance.

### Restore from Local File

```bash
export DATABASE_URL="postgres://kinetiq:kinetiq_secure_password@localhost:5432/kinetiq?sslmode=disable"

./scripts/restore-postgres.sh --file /var/backups/kinetiq/kinetiq_20261127_020000.dump
```

### Restore from S3 / R2

```bash
./scripts/restore-postgres.sh \
  --s3-uri s3://my-kinetiq-backups/prod/kinetiq_20261127_020000.dump \
  --s3-endpoint https://<account-id>.r2.cloudflarestorage.com
```

---

## 3. Manual Docker Compose Backup & Restore

If you prefer running `pg_dump` directly against the `kinetiq-postgres` container:

```bash
# Backup
docker compose exec -T kinetiq-db pg_dump -U kinetiq -Fc kinetiq > kinetiq_backup.dump

# Restore
cat kinetiq_backup.dump | docker compose exec -T kinetiq-db pg_restore -U kinetiq -d kinetiq --clean --if-exists
```

---

## 4. `kinetiq backup` CLI & Automated Retention UI/API

Kinetiq also includes built-in CLI subcommands and an admin API/UI for scheduled `.sql.gz` backups and retention management.

### Configuration

Set `KINETIQ_BACKUP_DIR` (defaults to `./backups`) to control where timestamped `.sql.gz` archives, `backup-policy.json`, and `storage-config.json` are stored.

### Automatic Workspace Object Storage Upload

When workspace object storage is configured in **Settings** (`/app/settings`), Postgres `.sql.gz` backups created by `kinetiq backup run`, `POST /api/v1/admin/backup/run`, or the automated scheduler are automatically uploaded to your shared S3-compatible bucket (`s3`, `r2`, `gcs`, or `minio`):

- **Remote key format**: `<prefix>/backups/postgres/<filename>` (where `<prefix>` defaults to `kinetiq` if `prefix_path` is empty).
- **Response field**: `POST /api/v1/admin/backup/run` returns `remoteKey` with the resolved object key when uploaded.
- **Resilience**: If the remote upload fails, the backup run is recorded as `failed` while the local `.sql.gz` archive remains preserved on disk.

### CLI Usage

```bash
# Run a manual backup (creates kinetiq-pg-YYYYMMDD-HHMMSS.sql.gz + SHA-256, and uploads to workspace storage if configured)
kinetiq backup run --dir /var/backups/kinetiq --keep-days 14 --keep-count 10

# Prune old backups according to retention policy
kinetiq backup prune --dir /var/backups/kinetiq --keep-days 14 --keep-count 10

# List existing backups
kinetiq backup list --dir /var/backups/kinetiq
```

### Restore a `.sql.gz` Archive

```bash
gunzip -c /var/backups/kinetiq/kinetiq-pg-20261129-020000.sql.gz | psql "$DATABASE_URL"
```

### Admin API & UI

- **UI**: Configure schedule (`daily`, `weekly`, or 5-field cron), `retentionDays`, `retentionCount`, shared workspace **Object Storage (S3 / R2 / GCS / MinIO)** credentials, trigger **Backup Now**, or prune/delete backups from **Settings** (`/app/settings`).
- **API Endpoints** (admin-protected):
  - `GET /api/v1/admin/backup/policy` — read current backup & retention policy
  - `PUT /api/v1/admin/backup/policy` — update schedule and retention settings
  - `GET /api/v1/admin/backup/files` — list `.sql.gz` backups with size, timestamp, and SHA-256
  - `POST /api/v1/admin/backup/run` — trigger an immediate backup (returns `remoteKey` when uploaded to workspace object storage)
  - `POST /api/v1/admin/backup/prune` — apply retention policy immediately
  - `DELETE /api/v1/admin/backup/files/:filename` — delete a specific backup archive
  - `GET /api/v1/admin/storage` — read workspace object storage configuration (`secret_access_key` masked as `********`)
  - `PUT /api/v1/admin/storage` — save workspace object storage configuration shared by Postgres backups and project event exports
  - `POST /api/v1/admin/storage/test` — verify connectivity to the workspace object storage bucket
