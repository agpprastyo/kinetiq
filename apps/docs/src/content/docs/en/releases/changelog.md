---
title: Release Notes & Changelog
description: Official version history, security fixes, and architectural evolution of Tilik.
---

This document tracks all versioned releases of Tilik adhering to **[Semantic Versioning](https://semver.org/)**.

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
- **Client SDK (@tilik/sdk)**: Resilient TypeScript client library with automatic batching and retry logic.
