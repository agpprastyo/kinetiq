# Technical Specification: Fase 21 — Kinetiq Rebranding & Documentation Decoupling

> **Template Reference**: Standard Feature & Platform PRD (`docs/templates/PRD_FEATURE_TEMPLATE.md`)
> **Target Worktree**: `docs` / `Core Dev`
> **Owner (PM)**: `project-manager`
> **Status**: `Backlog / Specs` -> `Todo`
> **Priority**: `P1-High`

---

## 1. Overview & Context

- **Initiative Name**: Kinetiq Rebranding & Documentation Decoupling
- **Target Release / Fase**: Fase 21
- **Owner**: `project-manager`
- **Target Worktree**: `docs` & `Core Dev`
- **Priority**: `P1-High`

### Summary & Background
Untuk mempersiapkan rilis publik open-source perdana (Community Edition), kita menetapkan nama resmi produk sebagai **`Kinetiq`** (Open-Source Real-Time Event Telemetry & Product Analytics Engine).

Saat ini, dokumentasi di `apps/docs` (Astro Starlight) mencampuradukkan fitur **Self-Hosted Community Edition** dengan fitur **Managed Cloud Platform** (seperti portal platform ops superadmin `/ops`, Midtrans/Stripe billing, quota limits, dan tenant impersonation).
Kondisi ini membingungkan calon pengguna open-source yang ingin men-deploy Kinetiq secara mandiri di server lokal/VPS mereka, dan berisiko membocorkan arsitektur internal platform cloud kita.

### Goals
1. **Rebranding Identitas**:
   - Memperbarui title, meta description, logo branding, dan README dari nama lama (`StreamPulse` / `Tilik`) menjadi **`Kinetiq`**.
   - Clean rebrand SDK murni menjadi `@kinetiq/sdk` (clean cutover langsung ke `@kinetiq/sdk` tanpa backward compatibility alias karena belum ada pengguna publik aktif).
2. **Pemisahan Navigasi & Taksonomi Dokumentasi (`apps/docs/astro.config.mjs`)**:
   - **Kinetiq Community Edition (Self-Hosted)**:
     - 🚀 Panduan 1-Click Docker Compose
     - ⚙️ Konfigurasi Environment & Database Tuning (TimescaleDB / PostgreSQL)
     - 🌐 Reverse Proxy (Nginx, Caddy, Cloudflare Tunnel, SSL)
     - 📦 Client SDKs (`@kinetiq/sdk` Browser & Node.js)
     - 📡 Public REST API Reference (Ingestion & Analytics Queries)
     - 💾 Backup, Restore, dan Maintenance
   - **Kinetiq Cloud (Enterprise / SaaS)**:
     - Dikelompokkan dalam kategori terpisah (*"Cloud & Enterprise"*).
     - Menjelaskan Organization Workspaces, Quotas, Billing, Team Roles, dan Dedicated Support.
3. **Penyembunyian Endpoint Sensitif Cloud**:
   - Menghapus atau menyembunyikan endpoint internal superadmin (`/api/v1/ops/*`), Better-Auth internal session introspect secret, dan payment webhook internals dari dokumentasi publik self-hosted.

### Non-Goals (Out of Scope)
- Memindahkan hosting docs ke domain publik terpisah pada fase ini (cukup arsitektur konten Astro Starlight yang terpisah bersih).
- Menghapus fitur cloud dari codebase master (pemisahan fisik repo dilakukan di Fase 22 & 23).

---

## 2. Struktur Baru Taksonomi Navigasi (`apps/docs`)

```text
├── 🚀 KINETIQ SELF-HOSTED (COMMUNITY)
│   ├── Quickstart (1-Click Docker)
│   ├── Arsitektur Sistem & Komponen
│   ├── Panduan Instalasi (Docker, Compose, Standalone)
│   ├── Konfigurasi Environment & Variabel
│   ├── Reverse Proxy & Domain SSL (Nginx / Caddy)
│   ├── Backup & Disaster Recovery
│   └── Sizing Hardware & Rekomendasi VPS
├── 📦 SDKs & CLIENT LIBRARIES
│   ├── JavaScript / Browser SDK (@kinetiq/sdk)
│   ├── Node.js / Server SDK
│   └── Event Ingestion Specifications
├── 📊 FITUR ANALITIK CORE (SELF-HOSTED)
│   ├── Live Stream Tail & Inspector
│   ├── Tren & Volume Event
│   ├── Conversion Funnels
│   ├── Cohort Retention Heatmap
│   ├── Custom Saved Widgets
│   └── Alerting Webhook Engine
├── 📡 REST API REFERENCE
│   ├── Ingestion API (POST /api/v1/events)
│   └── Analytics Query API
├── ☁️ KINETIQ CLOUD & ENTERPRISE (MANAGED)
│   ├── Perbandingan: Community vs Cloud
│   ├── Multi-Tenant Organizations & RBAC
│   ├── Kuota, Paket & Billing Overages
│   ├── Enterprise Audit Trail
│   └── Automated Cloud Storage Sync (S3/R2/GCS)
└── 📜 RELEASE NOTES
    └── Changelog & SemVer History
```

---

## 3. Detail Perubahan File

### A. Astro Starlight Configuration (`apps/docs/astro.config.mjs`)
- `title`: `'Kinetiq Documentation'`
- `description`: `'Open-Source Real-Time Event Telemetry & Product Analytics Engine'`
- `sidebar`: Restrukturisasi mengikuti pembagian 2 pilar utama di atas.

### B. Logo & Assets (`apps/docs/src/assets/`)
- Ganti asset logo SVG menjadi `kinetiq-logo.svg`.

### C. Bilingual i18n Markdown Files (`apps/docs/src/content/docs/`)
- Update artikel Bahasa Indonesia (`id`) dan English (`en`) untuk merefleksikan nama **Kinetiq**.
- Tambahkan file baru:
  - `self-hosting/docker-compose.md` & `en/self-hosting/docker-compose.md`
  - `self-hosting/reverse-proxy.md` & `en/self-hosting/reverse-proxy.md`
  - `self-hosting/backup-restore.md` & `en/self-hosting/backup-restore.md`
- Pindahkan artikel billing & platform ops ke folder:
  - `cloud/billing-and-quotas.md` & `en/cloud/billing-and-quotas.md`
  - `cloud/platform-ops.md` & `en/cloud/platform-ops.md`

---

## 4. Acceptance Criteria (Checklist)

- [ ] Seluruh judul, metadata, dan sidebar di `apps/docs` menggunakan nama **Kinetiq**.
- [ ] Navigasi sidebar terpisah dengan jelas antara **Kinetiq Self-Hosted (Community Edition)** dan **Kinetiq Cloud (Enterprise)**.
- [ ] Panduan deployment mandiri (1-Click Docker Compose) lengkap dan dapat dieksekusi tanpa memerlukan konfigurasi cloud provider (Midtrans/Stripe/Ops).
- [ ] Endpoint internal superadmin (`/api/v1/ops/*`) tidak diekspos di referensi API self-hosted.
- [ ] Build static documentation lulus tanpa broken links atau syntax error:
  ```bash
  cd apps/docs && bun run build
  ```
- [ ] Seluruh unit test dan linting workspace tetap 100% hijau:
  ```bash
  make lint && make test-unit
  ```
