## 📋 Fase 21: Kinetiq Rebranding & Documentation Decoupling *(Public Release Prep)*



Rebranding menyeluruh ke nama **Kinetiq** dan restrukturisasi dokumentasi (`apps/docs`) agar memisahkan secara ketat panduan **Self-Hosted Community Edition** dengan kapabilitas **Managed Cloud Platform**:

- [ ] **1. Project Rebranding to Kinetiq**:
  - Rebranding identitas nama aplikasi dari `streampulse` / `tilik` menjadi **`Kinetiq`** (Open-Source Real-Time Event Telemetry & Product Analytics Engine).
  - Clean rebrand SDK murni menjadi `@kinetiq/sdk` (clean cutover, tanpa backward compatibility alias).
- [ ] **2. Documentation Taxonomy Decoupling (`apps/docs`)**:
  - Pemisahan navigasi Astro Starlight:
    - **Kinetiq Self-Hosted (Community Edition)**: 1-Click Docker Quickstart, Environment Variables, Reverse Proxy (Nginx/Caddy), Backup/Restore TimescaleDB, Hardware Sizing, REST API reference.
    - **Kinetiq Cloud (Enterprise / SaaS)**: Quotas & Pricing, Midtrans/Stripe Billing, Platform Superadmin Ops (`/ops`), Multi-Tenant RBAC Invites, Emergency 2FA & Impersonation.
  - Sembunyikan endpoint internal superadmin (`/api/v1/ops/*`) dari dokumentasi publik self-hosted.

---

