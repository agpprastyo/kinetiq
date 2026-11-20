## ✅ Fase 6: Kinetiq Mission Control & Dedicated Platform Ops (`/ops`) *(100% SELESAI)*



Pusat kendali operasional platform yang diisolasi secara ketat di portal `/ops` dengan dukungan multi-staff roles dan granular CRUD permissions:

- [x] **1. Real-Time Platform Vitals & Ingestion Telemetry**:
  - Live Ingestion Velocity (Throughput EPS - Events Per Second) di seluruh platform.
  - Redis Stream saturation & worker consumer group lag status (`events:stream`).
  - PostgreSQL pool health (Acquired, Idle, Max Connections) dan estimasi ukuran database global (`GET /api/v1/admin/overview`).
- [x] **2. Tenant & Multi-Organization Governance**:
  - Global tenant browser (seluruh workspace, owners, dan proyek).
  - Force-Pause / Resume proyek bermasalah langsung oleh platform staff (`POST /api/v1/admin/projects/:id/force-pause`).
- [x] **3. Quota Overrides & Abuse Shield**:
  - Manual monthly quota override per workspace untuk pelanggan enterprise / pilot trial (`PATCH /api/v1/admin/tenants/:orgId/quota`).
- [x] **4. Global Financial Ledger & Revenue Reconciliation**:
  - Total omzet bulanan (IDR Midtrans & USD Stripe).
  - Monitoring transaksi pending, settled, expired, atau failed beserta manual payment reconciler (`POST /api/v1/admin/financials/reconcile/:id`).
- [x] **5. Dedicated Security Architecture & Staff Portal (`/ops`)**:
  - Portal terisolasi `/ops` dengan login terpisah (`/ops/login`).
  - Multi-staff roles (`superadmin`, `support`, `billing`, `analyst`).
  - Granular CRUD Custom Roles & Permissions builder untuk platform ops dan workspace teams.
  - Platform Audit Trail: mencatat riwayat tindakan administratif internal (`platform_audit_logs`).

---

