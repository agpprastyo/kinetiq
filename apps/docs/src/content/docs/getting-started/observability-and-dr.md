---
title: Monitoring, Backup & Disaster Recovery
description: Stack monitoring Prometheus/Alertmanager/Grafana, backup & restore PostgreSQL otomatis, serta runbook DR dan respons insiden untuk Kinetiq self-hosted.
---

**Fase 31** menambahkan observability dan otomasi backup untuk deployment self-hosted. Runbook lengkap: `docs/runbooks/SELF_HOSTED_DR_AND_INCIDENT_RUNBOOK.md`.

---

## Stack Monitoring (`deploy/monitoring/docker-compose.monitoring.yml`)

```bash
export GF_SECURITY_ADMIN_PASSWORD="<password-grafana-kuat>"
export POSTGRES_EXPORTER_DSN="postgresql://<user>:<pass>@kinetiq-db:5432/kinetiq?sslmode=disable"
docker compose -f deploy/monitoring/docker-compose.monitoring.yml up -d
```

| Layanan | Port default (env override) | Keterangan |
| :--- | :--- | :--- |
| Prometheus | `9090` (`PROMETHEUS_PORT`) | Retensi `PROMETHEUS_RETENTION` (default `15d`), rule di `prometheus/alerts.yml` |
| Alertmanager | `9093` (`ALERTMANAGER_PORT`) | Routing Slack / email / PagerDuty di `alertmanager/alertmanager.yml` |
| Grafana | `3002` (`GRAFANA_PORT`) | Dashboard auto-provisioned **Kinetiq Self-Hosted Overview**, sign-up dinonaktifkan |
| node-exporter | `9100` | Metrik host (disk, CPU) |
| postgres-exporter | `9187` | Membaca `POSTGRES_EXPORTER_DSN` |
| redis-exporter | `9121` | Membaca `REDIS_EXPORTER_ADDR` (default `redis://kinetiq-redis:6379`) |

Prometheus men-scrape `kinetiq-api:8080/metrics` memakai bearer token dari `/etc/prometheus/metrics_token`; samakan nilainya dengan `METRICS_AUTH_TOKEN` di API.

### Aturan Alert

| Alert | Kondisi | Severity |
| :--- | :--- | :--- |
| `KinetiqWorkerHighLag` / `KinetiqWorkerCriticalLag` | `worker_queue_lag` > 10.000 / > 50.000 selama 5m | warning / critical |
| `KinetiqDLQGrowth` | `increase(worker_dead_letter_total[15m]) > 10` | warning |
| `KinetiqHostDiskUsageHigh` / `Critical` | Disk > 85% / > 92% | warning / critical |
| `KinetiqDBConnectionExhaustion` | Koneksi PostgreSQL atau pool > 85% | critical |
| `KinetiqDatabaseDown` | `pg_up == 0` | critical |
| `KinetiqRedisDown` | `redis_up == 0` | critical |
| `KinetiqHighIngestLatencyP99` | p99 `/api/v1/ingest` > 500ms | warning |
| `KinetiqDegradedModeActive` | `kinetiq_degraded_mode > 0` | warning |

Alertmanager meneruskan semua alert ke Slack, `critical` ke PagerDuty, `warning` ke email; alert `critical` menekan `warning` pada `component` yang sama. Secret Slack/PagerDuty dibaca dari file di `/etc/alertmanager/secrets/`.

---

## Backup & Restore PostgreSQL

### Backup terjadwal (`deploy/backup/docker-compose.backup.yml`)

Container cron menjalankan `scripts/backup-postgres.sh` sesuai `BACKUP_CRON` (default `0 2 * * *`).

| Variabel | Default | Keterangan |
| :--- | :--- | :--- |
| `DATABASE_URL` | — | Database sumber |
| `BACKUP_DIR` | `/var/backups/kinetiq` | Direktori lokal |
| `BACKUP_RETENTION_DAYS` | `14` | Hapus backup lebih tua dari N hari |
| `BACKUP_S3_BUCKET` / `BACKUP_S3_PREFIX` | — / `kinetiq-backups` | Upload ke S3/R2/GCS (opsional) |
| `BACKUP_S3_ENDPOINT` | — | Endpoint S3-compatible (R2/MinIO/GCS) |
| `AWS_ACCESS_KEY_ID` / `AWS_SECRET_ACCESS_KEY` / `AWS_DEFAULT_REGION` | — / — / `auto` | Kredensial bucket |

```bash
docker compose -f deploy/backup/docker-compose.backup.yml up -d
```

### Backup manual

```bash
./scripts/backup-postgres.sh --database-url "$DATABASE_URL" \
  --s3-bucket "$BACKUP_S3_BUCKET" --s3-endpoint "$BACKUP_S3_ENDPOINT" --retention-days 14
```

Menghasilkan `kinetiq-<TIMESTAMP>.dump` (`pg_dump` format custom) plus checksum `.sha256`. Gunakan `--dry-run` untuk simulasi tanpa DB/S3.

### Restore

```bash
./scripts/restore-postgres.sh \
  --s3-uri "s3://${BACKUP_S3_BUCKET}/kinetiq-backups/kinetiq-YYYYMMDDTHHMMSSZ.dump" \
  --s3-endpoint "$BACKUP_S3_ENDPOINT" \
  --target-db "postgres://kinetiq:<pass>@localhost:5439/kinetiq_drill?sslmode=disable"
```

Opsi: `--file <path>` (dump lokal), `--skip-checksum`, `--dry-run`. Checksum SHA-256 diverifikasi secara default.

> [!CAUTION]
> Restore menimpa data pada `--target-db`. Lakukan drill pada database sekali pakai, bukan produksi.

---

## Target Pemulihan (RPO/RTO)

| Skenario | Target RPO | Target RTO |
| :--- | :--- | :--- |
| PostgreSQL down singkat (< 30 menit) | 0 event (buffer Redis Streams) | < 5 menit |
| Korupsi / drop PostgreSQL | <= 24 jam (<= 1 jam dengan cron per jam) | <= 30 menit |
| Disk host penuh | 0 event (jika tertangkap di 85%) | <= 15 menit |
| Redis down | <= 1 detik (AOF `everysec`) | <= 5 menit |

Runbook juga memuat playbook triase untuk worker lag tinggi, PostgreSQL down/exhausted, Redis down, disk penuh, serta mode degradasi `ingest_buffering` dan `read_only_dashboard` (gauge `kinetiq_degraded_mode{mode="..."}`). Lakukan **restore drill per kuartal**.
