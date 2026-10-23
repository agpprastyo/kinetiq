# Technical Specification & PRD: Fase 30 — Self-Hosted Data Lifecycle, Retention & Migration Tooling

**Status**: DRAFT / APPROVED FOR ROADMAP
**Author**: Project Manager Agent
**Target Delivery**: Kinetiq Self-Hosted v1.4.0
**Related Epics**: Fase 17 (Cloud Storage Sync), Fase 27 (Deployment)

---

## 1. Executive Summary & Objective

Mengelola siklus hidup data di self-hosted: retention policy per proyek, GDPR deletion, dan tooling migrasi dari PostHog/Mixpanel untuk memudahkan adopsi.

## 2. Core Pillars

### 2.1 Retention Policy Engine
- Konfigurasi retention per project (default 90 hari / unlimited).
- Background job partition drop / delete by occurred_at.
- Preview affected row count sebelum eksekusi.

### 2.2 GDPR / Privacy Deletion
- Delete by distinct_id (user) dengan audit log.
- Right-to-be-forgotten API endpoint.
- Pseudonymization option untuk analytics agregat.

### 2.3 Migration Tooling
- CLI `kinetiq import posthog` / `kinetiq import mixpanel` (JSONL/CSV).
- Mapping field standar + dry-run + progress bar.
- Idempotent import (dedup by event id).

### 2.4 Storage Optimization
- TimescaleDB compression policy otomatis untuk chunk lama.
- Vacuum/analyze scheduling.

## 3. Acceptance Criteria
- [ ] Retention job menghapus data sesuai policy.
- [ ] GDPR delete menghapus seluruh event user terkait.
- [ ] Import PostHog sample dataset sukses & verifikasi counts.
- [ ] Compression policy aktif & storage berkurang.
- [ ] Zero regression.