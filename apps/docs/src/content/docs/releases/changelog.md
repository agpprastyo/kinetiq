---
title: Riwayat Rilis & Perubahan (Changelog)
description: Catatan lengkap pembaruan fitur, perbaikan keamanan, dan evolusi arsitektur Kinetiq.
---

Dokumen ini mencatat seluruh perubahan rilis resmi proyek Kinetiq berdasarkan standar **[Semantic Versioning](https://semver.org/)**.

---

## [Unreleased]
### 🧰 Operasi Self-Hosted: OTel, Installer, Siklus Data, Setup Wizard & Doctor (Fase 24, 27, 30, #144 & #146)

#### Added
- **OpenTelemetry & Monitoring (Fase 24, Issue #93 / PR #141)**: Konfigurasi OTel opt-in, histogram latensi `http_request_duration_seconds` (p95/p99), proteksi `/metrics` via `METRICS_AUTH_TOKEN`, dan dashboard Grafana. Lihat [OpenTelemetry & Metrik](/getting-started/opentelemetry/).
- **Deployment & Operasi Self-Hosted (Fase 27, Issue #99 / PR #143)**: Installer `install.sh`, bundle air-gapped, profil TLS Caddy, healthcheck container, serta `kinetiq backup/restore`. Lihat [Installer 1-Klik & Air-Gapped](/getting-started/installer-and-airgap/).
- **Siklus Hidup Data (Fase 30, Issue #102 / PR #151)**: API & CLI retensi per proyek, penghapusan/pseudonimisasi GDPR, impor PostHog/Mixpanel, kompresi TimescaleDB. Lihat [Siklus Hidup Data](/getting-started/data-lifecycle/).
- **Setup Wizard Pertama (Issue #144 / PR #167)**: Wizard `/setup` untuk superadmin & workspace pertama. Lihat [Setup Wizard](/getting-started/setup-wizard/).
- **`kinetiq doctor` (Issue #146 / PR #163)**: Diagnostik preflight & kesehatan dengan `--json`. Lihat [kinetiq doctor](/getting-started/doctor/).

#### Security
- Endpoint retensi & GDPR kini memvalidasi kepemilikan proyek (owner/admin) (PR #165).

---

## [v0.6.0] — 2026-11-19
### 🏗️ Self-Hosted HA, Observability/DR & Safe Upgrade (Fase 28, 31 & #145)

#### Added
- **Skalabilitas & High Availability Self-Hosted (Fase 28, Issue #100 / PR #164)**: Klien Redis Sentinel opsional (`REDIS_SENTINEL_ADDRS`, `REDIS_SENTINEL_MASTER`), stack referensi `deploy/ha/docker-compose.ha.yml` (replika PostgreSQL, Redis + 3 Sentinel, 2x api/worker), dan Helm chart `deploy/helm/kinetiq` (HPA, PDB, anti-affinity). Lihat [High Availability](/getting-started/high-availability/).
- **Observability & Otomasi Backup (Fase 31, Issue #103 / PR #162)**: Stack Prometheus/Alertmanager/Grafana dengan aturan alert, backup terjadwal & skrip `backup-postgres.sh` / `restore-postgres.sh` (checksum SHA-256, S3/R2/GCS), serta runbook DR & insiden. Lihat [Monitoring, Backup & DR](/getting-started/observability-and-dr/).
- **Upgrade In-Place Aman (Issue #145 / PR #166)**: `kinetiq upgrade` dengan `--dry-run`, snapshot pra-migrasi (`pg_dump` + `.env`), verifikasi `/healthz` & `/readyz`, dan rollback otomatis. Lihat [Upgrade](/getting-started/upgrade/).

---

## [v0.5.0] — 2026-11-19
### 🔌 Extensibility Webhooks & Enterprise Auth (Fase 26 & 29)

#### Added
- **Plugin & Webhook Extensibility Framework (Fase 26, Issue #98 / PR #142)**: Menambahkan mesin pengiriman webhook keluar (`apps/api/internal/webhook`) dengan retry exponential backoff, atomic `CircuitBreaker`, tanda tangan HMAC SHA-256 (`X-Kinetiq-Signature` & `X-Kinetiq-Timestamp`), proteksi SSRF ketat (`IsSafeTargetURL`), serta tabel migrasi `project_webhooks` dan `webhook_deliveries`.
- **Enterprise Auth SSO SAML/OIDC, LDAP & SCIM 2.0 (Fase 29, Issue #101 / PR #149)**: Menambahkan fondasi konfigurasi SSO enterprise (`SSO_ENABLED`, `SSO_PROVIDER`, `SSO_ONLY`) di `apps/auth/src/sso-plugins.ts` serta endpoint provisioning SCIM 2.0 (`GET/POST /Users`, `PATCH /Users/:id`, `GET /Groups`) di `apps/auth/src/scim.ts`.

---

## [v0.4.0] — 2026-10-25
### ⚡ Scale, Reliability & SDK Offline Resilience (Fase 19 - 20)

#### Added
- **Database Read Replica Routing & Pool Split (Fase 19, Issue #72 / PR #121)**: Memisahkan pool koneksi `Writer()` dan `Reader()` melalui `database.Router` dengan dukungan `DATABASE_READ_REPLICA_URL`, failover otomatis ke Primary saat replika tidak terjangkau, konfigurasi ukuran pool (`DB_MAX_OPEN_CONNS`, `DB_MAX_IDLE_CONNS`), serta logging slow query (`DB_SLOW_QUERY_THRESHOLD_MS`).
- **SDK Telemetry Resilience & Offline Persistence (Fase 20, Issue #74 / PR #128)**: Menambahkan adapter penyimpanan persisten (`IndexedDBStorage`, `LocalStorageAdapter`, `MemoryStorage`) pada `@kinetiq/sdk`, batas ring-buffer `maxQueueSize`, sinkronisasi otomatis saat kembali online (`autoSyncOnOnline`), keepalive flush pada `visibilitychange` / `pagehide` (`flushOnPageHide`), dan exponential backoff + jitter.

---

## [v0.3.0] — 2026-10-24
### 🏢 Enterprise Analytics, Data Portability & Compliance (Fase 14 - 18)

#### Added
- **Transactional Mailer Engine & Outbox Dispatcher (Fase 14, Issue #56 / PR #75)**: Worker pengirim email berbasis Transactional Outbox (`auth_email_outbox`) dengan retry exponential backoff, outbox retention cleaner, abstraksi `EmailSender` (`ConsoleSender`, `MockSender`), dan endpoint metrik Ops `GET /api/v1/ops/mailer/metrics`.
- **User Directory Explorer & Activity Timeline (Fase 15, Issue #58 / PR #79)**: Halaman direktori pengguna (`/app/projects/[projectId]/users`), indeks database `distinct_id`, serta endpoint `GET /api/v1/projects/:projectID/analytics/users` dan `/users/:distinctId/timeline`.
- **Client Fingerprinting & Geo-IP / Device Breakdown (Fase 16, Issue #60 / PR #85)**: Enricher ingestion tanpa penyimpanan IP mentah (`device_type`, `os`, `browser`, `country`, deteksi bot), widget `DeviceAndGeoBreakdown`, serta endpoint `/analytics/breakdown/devices` dan `/analytics/breakdown/geo`.
- **Automated Cloud Storage Sync S3/R2/GCS (Fase 17, Issue #62 / PR #89)**: Ekspor terjadwal terkompresi Gzip ke bucket S3/R2/GCS/MinIO, masking secret (`********`), uji koneksi `HeadBucket`, serta endpoint `GET/PUT /storage-sync` dan `POST /storage-sync/test`.
- **Workspace Audit Trail & Compliance Logs (Fase 18, Issue #65 / PR #104)**: Tabel append-only `workspace_audit_logs`, endpoint `GET /api/v1/workspace/audit-logs` dengan penegakan RBAC ketat (`owner`/`admin`/`superadmin`), dan tampilan `WorkspaceAuditSection` di `/app/settings`.

---

## [v0.2.0] — 2026-10-23
### 🛡️ Security Hardening & Client Resilience (Fase 11)

#### Fixed & Security (OWASP A01:2021)
- **Broken Access Control & Cross-Tenant Data Leakage**: Menghapus endpoint berbahaya `GET /api/workspace/admin/users` dan `PATCH /api/workspace/admin/users/:targetUserId` dari antarmuka client workspace (`/app/settings`). Menutup celah eksfiltrasi data user lintas-tenant (Issue #45).
- **Outbox Email Leakage Remediation**: Menutup kebocoran dev outbox global di dashboard tenant. Endpoint outbox kini terisolasi penuh khusus untuk platform staff di portal internal `/ops`.
- **Client Resilience**: Menambahkan graceful fallback handling pada Web Dashboard ketika servis autentikasi mengalami downtime / unreachable (Issue #43).
- **Isolated Ops Portal**: Seluruh fungsionalitas Dead-Letter Queue (DLQ Replay / Purge) dan User Directory platform kini 100% dialihkan ke `/ops` yang dilindungi privilege platform admin.

---

## [v0.1.1] — 2026-10-21
### 🤖 Automated Intelligence & Anomaly Sweeper (Fase 10)

#### Added
- **Traffic Anomaly Detector**: Background sweeper otomatis mendeteksi penurunan drastis volume event (*drop > 50%*) dan memicu peringatan kritis.
- **Weekly Intelligence Digest**: Generator ringkasan metrik mingguan otomatis via cron worker untuk pemangku kepentingan proyek.

---

## [v0.1.0] — 2026-10-15
### 🚀 Inisialisasi MVP Engine (Fase 0 - 9)

#### Added
- **High-Throughput Ingestion Engine**: Buffer in-memory Redis Streams (`events:stream`) dan batch persistence Go Worker ke PostgreSQL 16.
- **Analytics Suite**: Trend Volume timeline, Sequential Conversion Funnels, Cohort Retention Heatmap, dan Top Event breakdown.
- **Custom Widget Builder**: Fitur penyimpanan query analitik kustom ke dalam dashboard bento interaktif.
- **Better-Auth Multi-Tenant**: Sistem autentikasi modern dengan RBAC tingkat workspace (Owner, Admin, Member, Viewer).
- **Real-Time Live Tail**: Penyiaran stream event seketika via Server-Sent Events (SSE).
- **Client SDK (@kinetiq/sdk)**: Pustaka klien TypeScript dengan in-memory batching dan offline retry queue.
