# Technical Specification & PRD: Fase 28 — Self-Hosted Scalability & High Availability

**Status**: DRAFT / APPROVED FOR ROADMAP
**Author**: Project Manager Agent
**Target Delivery**: Kinetiq Self-Hosted v1.2.0 (Community/Enterprise)
**Related Epics**: Fase 27 (Deployment), Fase 19 (DB Perf)

---

## 1. Executive Summary & Objective

Menyediakan pola deployment high-availability untuk self-hosted skala menengah-besar: Postgres read-replica routing, Redis Sentinel/Cluster, horizontal worker scaling, dan Kubernetes Helm chart.

## 2. Core Pillars

### 2.1 PostgreSQL HA & Read-Replica Routing
- Dukungan `DATABASE_READ_URL` terpisah; router read-only query (analytics/dashboard) ke replica, write (ingestion/mutasi) ke primary.
- Health check replica lag; fallback ke primary jika replica lag > threshold.

### 2.2 Redis HA (Sentinel / Cluster)
- Dukungan `REDIS_SENTINEL_ADDRS` + master name; auto-failover.
- Cluster mode untuk sharding bila diperlukan.

### 2.3 Horizontal Worker Scaling
- Worker ingestion & webhook dispatcher stateless; leader election via Redis untuk cron/scheduled jobs.
- Graceful shutdown & drain in-flight jobs.

### 2.4 Kubernetes / Helm Chart
- Chart `kinetiq` (api, web, worker, postgres, redis) dengan values override.
- HPA untuk api/worker berdasarkan CPU/custom metric (ingestion EPS).
- PodDisruptionBudget & anti-affinity.

### 2.5 Capacity Planning Docs
- Sizing guide: event volume vs CPU/RAM/storage IOPS.

## 3. Acceptance Criteria
- [ ] Read-replica routing terverifikasi (analytics query ke replica).
- [ ] Redis Sentinel failover drill lulus.
- [ ] Helm install dari nol lulus smoke test.
- [ ] Horizontal scaling worker tanpa duplikasi scheduled job.
- [ ] Zero regression.