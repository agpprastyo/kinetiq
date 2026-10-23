---
title: Riwayat Rilis & Perubahan (Changelog)
description: Catatan lengkap pembaruan fitur, perbaikan keamanan, dan evolusi arsitektur Tilik.
---

Dokumen ini mencatat seluruh perubahan rilis resmi proyek Tilik berdasarkan standar **[Semantic Versioning](https://semver.org/)**.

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
- **Client SDK (@tilik/sdk)**: Pustaka klien TypeScript dengan in-memory batching dan offline retry queue.
