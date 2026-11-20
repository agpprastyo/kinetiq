---
title: Monitoring, Backup & Disaster Recovery
description: Prometheus/Alertmanager/Grafana monitoring stack, automated PostgreSQL backup & restore, and the DR and incident runbook for self-hosted Kinetiq.
---

**Phase 31** adds observability and backup automation for self-hosted deployments. Full runbook: `docs/runbooks/SELF_HOSTED_DR_AND_INCIDENT_RUNBOOK.md`.

---

## Monitoring Stack (`deploy/monitoring/docker-compose.monitoring.yml`)

```bash
export GF_SECURITY_ADMIN_PASSWORD="<strong-grafana-password>"
export POSTGRES_EXPORTER_DSN="postgresql://<user>:<pass>@kinetiq-db:5432/kinetiq?sslmode=disable"
docker compose -f deploy/monitoring/docker-compose.monitoring.yml up -d
```

| Service | Default port (env override) | Notes |
| :--- | :--- | :--- |
| Prometheus | `9090` (`PROMETHEUS_PORT`) | Retention `PROMETHEUS_RETENTION` (default `15d`), rules in `prometheus/alerts.yml` |
| Alertmanager | `9093` (`ALERTMANAGER_PORT`) | Slack / email / PagerDuty routing in `alertmanager/alertmanager.yml` |
| Grafana | `3002` (`GRAFANA_PORT`) | Auto-provisioned **Kinetiq Self-Hosted Overview** dashboard, sign-up disabled |
| node-exporter | `9100` | Host metrics (disk, CPU) |
| postgres-exporter | `9187` | Reads `POSTGRES_EXPORTER_DSN` |
| redis-exporter | `9121` | Reads `REDIS_EXPORTER_ADDR` (default `redis://kinetiq-redis:6379`) |

Prometheus scrapes `kinetiq-api:8080/metrics` with a bearer token from `/etc/prometheus/metrics_token`; keep it equal to the API's `METRICS_AUTH_TOKEN`.

### Alert Rules

| Alert | Condition | Severity |
| :--- | :--- | :--- |
| `KinetiqWorkerHighLag` / `KinetiqWorkerCriticalLag` | `worker_queue_lag` > 10,000 / > 50,000 for 5m | warning / critical |
| `KinetiqDLQGrowth` | `increase(worker_dead_letter_total[15m]) > 10` | warning |
| `KinetiqHostDiskUsageHigh` / `Critical` | Disk > 85% / > 92% | warning / critical |
| `KinetiqDBConnectionExhaustion` | PostgreSQL backends or pool > 85% | critical |
| `KinetiqDatabaseDown` | `pg_up == 0` | critical |
| `KinetiqRedisDown` | `redis_up == 0` | critical |
| `KinetiqHighIngestLatencyP99` | `/api/v1/ingest` p99 > 500ms | warning |
| `KinetiqDegradedModeActive` | `kinetiq_degraded_mode > 0` | warning |

Alertmanager sends every alert to Slack, `critical` to PagerDuty, and `warning` to email; `critical` inhibits `warning` for the same `component`. Slack/PagerDuty secrets are read from files in `/etc/alertmanager/secrets/`.

---

## PostgreSQL Backup & Restore

### Scheduled backups (`deploy/backup/docker-compose.backup.yml`)

A cron container runs `scripts/backup-postgres.sh` on `BACKUP_CRON` (default `0 2 * * *`).

| Variable | Default | Description |
| :--- | :--- | :--- |
| `DATABASE_URL` | — | Source database |
| `BACKUP_DIR` | `/var/backups/kinetiq` | Local directory |
| `BACKUP_RETENTION_DAYS` | `14` | Delete backups older than N days |
| `BACKUP_S3_BUCKET` / `BACKUP_S3_PREFIX` | — / `kinetiq-backups` | Upload to S3/R2/GCS (optional) |
| `BACKUP_S3_ENDPOINT` | — | S3-compatible endpoint (R2/MinIO/GCS) |
| `AWS_ACCESS_KEY_ID` / `AWS_SECRET_ACCESS_KEY` / `AWS_DEFAULT_REGION` | — / — / `auto` | Bucket credentials |

```bash
docker compose -f deploy/backup/docker-compose.backup.yml up -d
```

### Manual backup

```bash
./scripts/backup-postgres.sh --database-url "$DATABASE_URL" \
  --s3-bucket "$BACKUP_S3_BUCKET" --s3-endpoint "$BACKUP_S3_ENDPOINT" --retention-days 14
```

Produces `kinetiq-<TIMESTAMP>.dump` (`pg_dump` custom format) plus a `.sha256` checksum. Use `--dry-run` to simulate without a live DB/S3.

### Restore

```bash
./scripts/restore-postgres.sh \
  --s3-uri "s3://${BACKUP_S3_BUCKET}/kinetiq-backups/kinetiq-YYYYMMDDTHHMMSSZ.dump" \
  --s3-endpoint "$BACKUP_S3_ENDPOINT" \
  --target-db "postgres://kinetiq:<pass>@localhost:5439/kinetiq_drill?sslmode=disable"
```

Options: `--file <path>` (local dump), `--skip-checksum`, `--dry-run`. SHA-256 checksums are verified by default.

> [!CAUTION]
> Restore overwrites data in `--target-db`. Run drills against a disposable database, never production.

---

## Recovery Objectives (RPO/RTO)

| Scenario | Target RPO | Target RTO |
| :--- | :--- | :--- |
| Short PostgreSQL outage (< 30 min) | 0 events (buffered in Redis Streams) | < 5 min |
| PostgreSQL corruption / accidental drop | <= 24 h (<= 1 h with hourly cron) | <= 30 min |
| Host disk exhaustion | 0 events (if caught at 85%) | <= 15 min |
| Redis outage | <= 1 s (AOF `everysec`) | <= 5 min |

The runbook also contains triage playbooks for high worker lag, PostgreSQL down/exhausted, Redis down, and disk full, plus the `ingest_buffering` and `read_only_dashboard` degradation modes (gauge `kinetiq_degraded_mode{mode="..."}`). Run a **quarterly restore drill**.
