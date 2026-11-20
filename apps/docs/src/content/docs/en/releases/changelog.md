---
title: Release Notes & Changelog
description: Official version history, security fixes, and architectural evolution of Kinetiq.
---

This document tracks all versioned releases of Kinetiq adhering to **[Semantic Versioning](https://semver.org/)**.

---

## [Unreleased]
### 🧰 Self-Hosted Ops: OTel, Installer, Data Lifecycle, Setup Wizard & Doctor (Phases 24, 27, 30, #144 & #146)

#### Added
- **OpenTelemetry & Monitoring (Phase 24, Issue #93 / PR #141)**: Opt-in OTel configuration, `http_request_duration_seconds` latency histogram (p95/p99), `/metrics` protection via `METRICS_AUTH_TOKEN`, and a Grafana dashboard. See [OpenTelemetry & Metrics](/en/getting-started/opentelemetry/).
- **Self-Hosted Deployment & Operations (Phase 27, Issue #99 / PR #143)**: `install.sh` installer, air-gapped bundle, Caddy TLS profile, container healthchecks, and `kinetiq backup/restore`. See [1-Click Installer & Air-Gapped](/en/getting-started/installer-and-airgap/).
- **Data Lifecycle (Phase 30, Issue #102 / PR #151)**: Per-project retention API & CLI, GDPR delete/pseudonymize, PostHog/Mixpanel import, TimescaleDB compression. See [Data Lifecycle](/en/getting-started/data-lifecycle/).
- **First-Run Setup Wizard (Issue #144 / PR #167)**: `/setup` wizard for the first superadmin & workspace. See [Setup Wizard](/en/getting-started/setup-wizard/).
- **`kinetiq doctor` (Issue #146 / PR #163)**: Preflight & health diagnostics with `--json`. See [kinetiq doctor](/en/getting-started/doctor/).

#### Security
- Retention & GDPR endpoints now enforce project ownership (owner/admin) (PR #165).

---

## [v0.6.0] — 2026-11-19
### 🏗️ Self-Hosted HA, Observability/DR & Safe Upgrade (Phases 28, 31 & #145)

#### Added
- **Self-Hosted Scalability & High Availability (Phase 28, Issue #100 / PR #164)**: Optional Redis Sentinel client (`REDIS_SENTINEL_ADDRS`, `REDIS_SENTINEL_MASTER`), reference stack `deploy/ha/docker-compose.ha.yml` (PostgreSQL replica, Redis + 3 Sentinels, 2x api/worker), and Helm chart `deploy/helm/kinetiq` (HPA, PDB, anti-affinity). See [High Availability](/en/getting-started/high-availability/).
- **Observability & Backup Automation (Phase 31, Issue #103 / PR #162)**: Prometheus/Alertmanager/Grafana stack with alert rules, scheduled backups and `backup-postgres.sh` / `restore-postgres.sh` scripts (SHA-256 checksums, S3/R2/GCS), plus the DR & incident runbook. See [Monitoring, Backup & DR](/en/getting-started/observability-and-dr/).
- **Safe In-Place Upgrade (Issue #145 / PR #166)**: `kinetiq upgrade` with `--dry-run`, pre-migration snapshot (`pg_dump` + `.env`), `/healthz` & `/readyz` verification, and automatic rollback. See [Upgrade](/en/getting-started/upgrade/).

---

## [v0.5.0] — 2026-11-19
### 🔌 Extensibility Webhooks & Enterprise Auth (Phases 26 & 29)

#### Added
- **Plugin & Webhook Extensibility Framework (Phase 26, Issue #98 / PR #142)**: Added outbound webhook dispatcher (`apps/api/internal/webhook`) with exponential backoff retries, atomic `CircuitBreaker`, HMAC SHA-256 signing/verification (`X-Kinetiq-Signature` & `X-Kinetiq-Timestamp`), strict DNS-validated SSRF guard (`IsSafeTargetURL`), and `project_webhooks` / `webhook_deliveries` migrations.
- **Enterprise Auth SSO SAML/OIDC, LDAP & SCIM 2.0 (Phase 29, Issue #101 / PR #149)**: Added enterprise SSO configuration & enforcement hooks (`SSO_ENABLED`, `SSO_PROVIDER`, `SSO_ONLY`) in `apps/auth/src/sso-plugins.ts` and SCIM 2.0 provisioning endpoints (`GET/POST /Users`, `PATCH /Users/:id`, `GET /Groups`) in `apps/auth/src/scim.ts`.

---

## [v0.4.0] — 2026-10-25
### ⚡ Scale, Reliability & SDK Offline Resilience (Phases 19 - 20)

#### Added
- **Database Read Replica Routing & Pool Split (Phase 19, Issue #72 / PR #121)**: Split `Writer()` and `Reader()` connection pools via `database.Router` with `DATABASE_READ_REPLICA_URL`, automatic failover to Primary when the replica is unreachable, pool sizing knobs (`DB_MAX_OPEN_CONNS`, `DB_MAX_IDLE_CONNS`), and structured slow-query logging (`DB_SLOW_QUERY_THRESHOLD_MS`).
- **SDK Telemetry Resilience & Offline Persistence (Phase 20, Issue #74 / PR #128)**: Added persistent `StorageEngine` adapters (`IndexedDBStorage`, `LocalStorageAdapter`, `MemoryStorage`) to `@kinetiq/sdk`, bounded queue capping (`maxQueueSize`), automatic online recovery (`autoSyncOnOnline`), keepalive flushes on `visibilitychange` / `pagehide` (`flushOnPageHide`), and exponential backoff with jitter.

---

## [v0.3.0] — 2026-10-24
### 🏢 Enterprise Analytics, Data Portability & Compliance (Phases 14 - 18)

#### Added
- **Transactional Mailer Engine & Outbox Dispatcher (Phase 14, Issue #56 / PR #75)**: Outbox-backed mailer dispatcher (`auth_email_outbox`) with exponential backoff retries, retention cleaner, `EmailSender` abstraction (`ConsoleSender`, `MockSender`), and Ops metrics endpoint `GET /api/v1/ops/mailer/metrics`.
- **User Directory Explorer & Activity Timeline (Phase 15, Issue #58 / PR #79)**: Project User Directory UI (`/app/projects/[projectId]/users`), `distinct_id` database indexing, and REST endpoints `GET /api/v1/projects/:projectID/analytics/users` and `/users/:distinctId/timeline`.
- **Client Fingerprinting & Geo-IP / Device Breakdown (Phase 16, Issue #60 / PR #85)**: Privacy-first ingestion enricher (`device_type`, `os`, `browser`, `country`, bot classification without storing raw IPs), `DeviceAndGeoBreakdown` widget, and `/analytics/breakdown/devices` & `/analytics/breakdown/geo` endpoints.
- **Automated Cloud Storage Sync S3/R2/GCS (Phase 17, Issue #62 / PR #89)**: Scheduled gzip-compressed exports to S3/R2/GCS/MinIO buckets, credential secret masking (`********`), `HeadBucket` connection testing, and `GET/PUT /storage-sync` & `POST /storage-sync/test` endpoints.
- **Workspace Audit Trail & Compliance Logs (Phase 18, Issue #65 / PR #104)**: Append-only `workspace_audit_logs` table, RBAC-enforced `GET /api/v1/workspace/audit-logs` (`owner`/`admin`/`superadmin`), and `WorkspaceAuditSection` UI in `/app/settings`.

---

## [v0.2.0] — 2026-10-23
### 🛡️ Security Hardening & Client Resilience (Phase 11)

#### Fixed & Security (OWASP A01:2021)
- **Broken Access Control & Cross-Tenant Data Leakage**: Purged insecure administrative endpoints (`GET /api/workspace/admin/users`, `PATCH /api/workspace/admin/users/:targetUserId`) from the tenant workspace settings view. Completely remediated multi-tenant data exposure (Issue #45).
- **Outbox Email Leakage Remediation**: Resolved global dev outbox leaks from client view. Password reset tokens and invite links are now strictly guarded inside `/ops`.
- **Client Resilience & Failover**: Added error boundaries and graceful offline retry banners when auth services become unreachable (Issue #43).
- **Hardened Ops Portal**: DLQ manual triggers and platform user rosters are now 100% guarded inside `/ops`.

---

## [v0.1.1] — 2026-10-21
### 🤖 Automated Intelligence & Anomaly Sweeper (Phase 10)

#### Added
- **Traffic Anomaly Detector**: Automated background daemon evaluating hour-over-hour traffic drops exceeding 50%.
- **Weekly Intelligence Digest**: Automated executive email summaries compiled by scheduled workers.

---

## [v0.1.0] — 2026-10-15
### 🚀 Initial Production Engine (Phases 0 - 9)

#### Added
- **Sub-Millisecond Ingestion Pipeline**: Redis Streams (`events:stream`) coupled with idempotent batch Postgres persistence.
- **Full Analytical Suite**: Sequential Conversion Funnels, Cohort Retention Heatmap, and Top Events breakdown.
- **Custom Widget Builder**: Persist custom analytical filters as interactive dashboard bento widgets.
- **Better-Auth Multi-Tenancy**: Enterprise RBAC (Owner, Admin, Member, Viewer).
- **Live Stream Tail**: Real-time event broadcasting over Server-Sent Events (SSE).
- **Client SDK (@kinetiq/sdk)**: Resilient TypeScript client library with automatic batching and retry logic.
