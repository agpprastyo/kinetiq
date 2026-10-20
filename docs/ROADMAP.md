# Tilik (ex-StreamPulse): Product Audit & E2E SaaS Master Roadmap
**Role:** Principal Product Manager (B2B DevTools & Open-Core SaaS)  
**Brand Identity:** **Tilik** *(Jawa/Indonesia: Mengamati dengan teliti, menengok, menginspeksi)*  
**SDK & Key Identity:** `@tilik/sdk` | `tilik.track()` | API Key Prefix: `tlk_live_<prefix>_<secret>`  
**Target Business Model:** Dual-Distribution (**100% Feature-Complete Open-Source Self-Hosted** + **Managed Cloud SaaS**)  
**Last Updated:** 2026-10-18

---

## 📊 Ringkasan Status Eksekusi Saat Ini

| Fase | Fokus Utama | Status | Progress |
| :--- | :--- | :---: | :---: |
| **Fase 0** | Core UX Remediation, Soft-Emerald Bento Redesign, 3-Tier Navigation, Profile & Project Settings Overhaul | ✅ **SELESAI** | **100%** |
| **Fase 1** | Full SDK Rebrand (`@tilik/sdk`), Bilingual Commercial Landing Page (ID/EN) & 1-Click Self-Hosted Docker | ✅ **SELESAI** | **100%** |
| **Fase 2** | Better-Auth 5 Plugins, Multi-Tenant Workspace/Project RBAC Invites & Transactional Mailer | ✅ **SELESAI** | **100%** |
| **Fase 3** | End-to-End Alerting Engine (Slack/Discord/Telegram/Webhook) & Real-Time Onboarding Detector | ✅ **SELESAI** | **100%** |
| **Fase 4** | Cloud Monetization — Polymorphic Payment Gateway (Midtrans/Xendit + Stripe) & Redis Quota Enforcement | ✅ **SELESAI** | **100%** |
| **Fase 5** | Resilience Backoffice, DLQ Inspector & 1-Click Replay Engine, PostgreSQL BRIN & Redis Stream Trimming | ✅ **SELESAI** | **100%** |
| **Fase 6** | Tilik Mission Control — Platform Owner Control Plane (Live Ingestion EPS, Tenant Directory, Quota Overrides, Impersonation & Financials) | 🚀 **IN PROGRESS** | **0%** |

---

## ✅ Fase 0: Core UX Remediation, Bento Dashboard Redesign & Project Settings Overhaul *(100% SELESAI)*

- [x] **1. Redesign Dashboard Bergaya "Quixotic" Soft-Emerald Bento UI** (`apps/web/src/routes/app/+layout.svelte`, `apps/web/src/routes/app/projects/[projectId]/+page.svelte`) + Glassmorphism Topbar saat di-scroll + Bahasa UI ramah pengguna umum.
- [x] **2. Reformasi Shadow & Keseimbangan Layout 12-Kolom (Anti-Bolong di Kanan)** (`apps/web/src/app.css`)
- [x] **3. Arsitektur Navigasi & Settings 3-Tier (Workspace vs Project vs Personal Account)**
- [x] **4. Reactive Profile Store, Default Profile Picture & Interactive Pre-Upload Image Cropper** (`apps/web/src/lib/user.svelte.ts`, `apps/web/src/routes/app/profile/+page.svelte`)
- [x] **5. Validasi Nama Project Unik & Perbaikan `/app/projects/new`** (`migrations/app/000006_phase0_project_settings_and_multi_keys.up.sql`)
- [x] **6. Overhaul Project Settings (`/app/projects/[projectId]/settings`) & Sanitasi Error Server** (`apps/web/src/lib/api.ts`, `apps/api/internal/project/handler.go`)
- [x] **7. Redesign Halaman Autentikasi Anti-AI-Slop** (`apps/web/src/lib/components/ui/AuthShell.svelte`, `/login`, `/signup`, `/forgot-password`) dengan SVG resmi Google/GitHub dan *syntax highlighting* ala Carbon.sh yang mengikuti tema Terang & Gelap.

---

## ✅ Fase 1: Full SDK Rebrand, Bilingual Commercial Landing Page (ID/EN) & 1-Click Self-Hosted Docker *(100% SELESAI)*

- [x] **API Key Generator `tlk_live_` & Web UI Rebrand ke Tilik**
- [x] **1. Rebrand Package SDK (`packages/sdk`) menjadi `@tilik/sdk`** (`Tilik` / `TilikClient` dengan metode `track()`, `identify()`, `flush()`, serta backward-compatibility alias `StreamPulseClient`)
- [x] **2. High-Converting Bilingual Landing Page (`apps/web/src/routes/+page.svelte`)** (Bahasa Indonesia & English + Simulasi Live Event Interaktif + Toggle Harga IDR/USD)
- [x] **3. 1-Click Self-Hosted Docker Compose (`docker-compose.selfhost.yml` + `apps/api/Dockerfile`, `apps/auth/Dockerfile`, `apps/web/Dockerfile`)**

---

## ✅ Fase 2: Multi-Tenant Organizations, Team RBAC & Better-Auth Suite *(100% SELESAI)*

- [x] **1. Kelima Fitur Better-Auth Aktif** (`apps/auth/src/auth.ts`, `apps/auth/src/index.ts`, `migrations/app/000007_better_auth_plugins_and_project_invites.up.sql`):
  - `organization()` plugin + custom RBAC untuk **Workspace Invite** maupun **Per-Project Invite** dengan pilihan role `owner`, `admin`, `viewer`.
  - `twoFactor()` plugin (TOTP Authenticator 6-digit + Backup Codes di `/app/profile` & `/login`).
  - `admin()` plugin (Platform User Directory, ubah role, verify email, ban/unban di `/app/settings`).
  - Email Verification & Forgot/Reset Password (`/forgot-password`) + tabel `auth_email_outbox`.
  - Social OAuth Providers (Google & GitHub).
- [x] **2. Halaman Workspace Settings (`apps/web/src/routes/app/settings/+page.svelte`)**:
  - Tab **Team & Invites (RBAC)**, **Organization & Billing**, dan **Admin & Outbox**.
- [x] **3. Enforcement Akses RBAC & Transactional Mailer**:
  - Enforcement akses `member` (Workspace & Project RBAC) di endpoint Go API (`apps/api`) sehingga user yang di-invite ke Workspace atau Project langsung dapat mengakses project terkait sesuai rolenya (`owner`, `admin`, `viewer`).
  - Adapter pengiriman email produksi (`SMTP` / `Resend`) dan persistensi PostgreSQL `auth_email_outbox`.

---

## ✅ Fase 3: End-to-End Alerting Engine & Real-Time Onboarding *(100% SELESAI)*

- [x] **1. Multi-Channel Alerting Engine (`apps/api/internal/alerting`)**:
  - Multi-channel notification dispatcher untuk Slack (`mrkdwn` blocks), Discord (`rich embeds`), Telegram Bot (`Markdown parse_mode`), dan Custom Webhook (`X-Tilik-Signature` & `X-StreamPulse-Signature` HMAC SHA-256).
  - Background sliding-window threshold evaluation & cooldown suppression di worker consumer.
  - CRUD API & Test Dispatch endpoint (`/api/v1/projects/:projectID/alerts`).
  - Web UI Settings Alert Rules table & interactive modal di `/app/projects/[projectId]/settings`.
- [x] **2. Real-Time Interactive SSE Onboarding Detector**:
  - Live SSE connection detector card pada project baru (0 event) di `/app/projects/[projectId]`.
  - Copyable cURL snippet & One-click "Kirim Simulasi Event Pertama" button dengan instant real-time celebration.

---

## ✅ Fase 4: Cloud Monetization — Payment Gateway (Midtrans/Stripe) & Quota Enforcement *(100% SELESAI)*

- [x] **1. UI Pemilihan Plan & Billing Provider (`midtrans` IDR / `stripe` USD)** di `/app/settings` + 1-Click Upgrade Checkout & Invoices Table.
- [x] **2. Backend Polymorphic Payment Engine (`apps/api/internal/billing`)**:
  - Checkout session creator untuk Midtrans Snap (QRIS/VA) & Stripe Checkout (USD Card).
  - Signed webhook handlers: verifikasi SHA-512 signature Midtrans & HMAC Stripe-Signature, auto-upgrade plan dan kuota event bulanan saat status pembayaran `settled`/`paid`.
  - Database schema & migration: tabel `payment_transactions`.
- [x] **3. Real-Time Monthly Event Quota Enforcement (`apps/api/internal/ingestion`)**:
  - Redis sliding-window event usage tracking `quota:usage:<projectID>:<YYYY-MM>`.
  - HTTP rate limit headers: `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset`.
  - HTTP `429 Too Many Requests` (`code: "QUOTA_EXCEEDED"`) dengan header `Retry-After` saat kuota 100% habis.
  - Warning header `Warning: 299 - "Monthly event quota usage exceeded 80%"` serta banner peringatan kuota interaktif di dashboard overview.

---

## ✅ Fase 5: Superadmin Backoffice, DLQ Management & Skala Produksi *(100% SELESAI)*

- [x] **1. User Admin Directory & Email Outbox Inspector** di `/app/settings`.
- [x] **2. Dead-Letter Queue (DLQ) Inspector & 1-Click Replay Engine (`event_dead_letters`)**:
  - REST API: `GET /api/v1/admin/dlq`, `POST /api/v1/admin/dlq/replay/:id`, `POST /api/v1/admin/dlq/replay-all`, `DELETE /api/v1/admin/dlq/:id`, `DELETE /api/v1/admin/dlq`.
  - UI Backoffice: Tab **Resilience & DLQ** di `/app/settings` dengan live badge status, metric cards (Pending, Replayed, Total), detail modal inspeksi payload JSON, 1-click Replay to stream, Replay All, dan Purge.
- [x] **3. Production Database Hardening & Storage Optimization**:
  - PostgreSQL BRIN (Block Range Index) time-series index `idx_events_occurred_at_brin` untuk efisiensi kueri miliaran baris `events`.
  - Indeks komposit `idx_dead_letters_project_failed` dan status kolom `replayed_at` di `event_dead_letters`.
  - Rolling Redis stream trimming (`XTrimMaxLenApprox`) di worker ingestion consumer untuk membatasi konsumsi memori tak terbatas.

---

## 🚀 Fase 6: Tilik Mission Control — Platform Owner Control Plane *(0% IN PROGRESS)*

Pusat kendali internal khusus **Pemilik Platform (Platform Owner / Founder)** untuk memonitor, mengaudit, dan mengintervensi operasional SaaS secara terpusat di `/app/admin`:

- [ ] **1. Real-Time Platform Vitals & Ingestion Telemetry**:
  - Live Ingestion Velocity (Throughput EPS - Events Per Second) di seluruh platform.
  - Redis Stream saturation & worker consumer group lag status (`events:stream`).
  - PostgreSQL pool health (Acquired, Idle, Max Connections) dan perkiraan ukuran database global.
  - Endpoint backend: `GET /api/v1/admin/overview`.
- [ ] **2. Tenant & Multi-Organization Governance**:
  - Global tenant browser (seluruh workspace, owners, dan proyek).
  - Proyek dengan traffic tertinggi (mendeteksi *spikes* dan *noisy neighbor*).
  - Force-Pause / Resume proyek bermasalah langsung oleh platform owner.
  - Endpoint backend: `GET /api/v1/admin/tenants`, `POST /api/v1/admin/projects/:id/force-pause`.
- [ ] **3. Quota Overrides, Rate Limit Bypasses & Abuse Shield**:
  - Manual monthly quota override per workspace untuk pelanggan enterprise / pilot trial tanpa perlu transaksi checkout.
  - Custom data retention assignment.
  - Endpoint backend: `PATCH /api/v1/admin/tenants/:orgId/quota`.
- [ ] **4. Global Financial Ledger & Revenue Analytics**:
  - Total omzet bulanan (split IDR via Midtrans & USD via Stripe).
  - Monitoring transaksi pending, settled, expired, atau failed.
  - Manual payment reconciliation activator (menandai transaksi paid secara darurat jika webhook gateway terputus).
  - Endpoint backend: `GET /api/v1/admin/financials`, `POST /api/v1/admin/financials/reconcile/:id`.
- [ ] **5. Security, User Impersonation & Audit Trail**:
  - Better-Auth Admin Impersonation (`admin.impersonateUser`): masuk ke dashboard tenant sebagai user terkait untuk investigasi customer support tanpa membocorkan kata sandi.
  - Reset 2FA darurat untuk user yang kehilangan authenticator & recovery key.
  - Audit Trail Log: mencatat riwayat tindakan administratif internal (siapa mengubah apa, kapan, dan dari IP mana).
  - Endpoint backend: `GET /api/v1/admin/audit-logs`, `POST /api/v1/admin/impersonate`.
- [ ] **6. Dedicated Mission Control Web UI (`/app/admin`)**:
  - Halaman command center mandiri bertema Emerald Command Grid, ticker status EPS real-time, tab navigasi komprehensif, dan security badge bagi pemegang platform role `owner`/`admin`.

