# Kinetiq (ex-Kinetiq): Product Audit & E2E SaaS Master Roadmap
**Role:** Principal Product Manager (B2B DevTools & Open-Core SaaS)  
**Brand Identity:** **Kinetiq** *(Jawa/Indonesia: Mengamati dengan teliti, menengok, menginspeksi)*  
**SDK & Key Identity:** `@kinetiq/sdk` | `kinetiq.track()` | API Key Prefix: `tlk_live_<prefix>_<secret>`  
**Target Business Model:** Dual-Distribution (**100% Feature-Complete Open-Source Self-Hosted** + **Managed Cloud SaaS**)  
**Last Updated:** 2026-10-23

---

## 📊 Ringkasan Status Eksekusi Saat Ini

| Fase | Fokus Utama | Status | Progress |
| :--- | :--- | :---: | :---: |
| **Fase 0** | Core UX Remediation, Soft-Emerald Bento Redesign, 3-Tier Navigation, Profile & Project Settings Overhaul | ✅ **SELESAI** | **100%** |
| **Fase 1** | Full SDK Rebrand (`@kinetiq/sdk`), Bilingual Commercial Landing Page (ID/EN) & 1-Click Self-Hosted Docker | ✅ **SELESAI** | **100%** |
| **Fase 2** | Better-Auth 5 Plugins, Multi-Tenant Workspace/Project RBAC Invites & Transactional Mailer | ✅ **SELESAI** | **100%** |
| **Fase 3** | End-to-End Alerting Engine (Slack/Discord/Telegram/Webhook) & Real-Time Onboarding Detector | ✅ **SELESAI** | **100%** |
| **Fase 4** | Cloud Monetization — Polymorphic Payment Gateway (Midtrans/Xendit + Stripe) & Redis Quota Enforcement | ✅ **SELESAI** | **100%** |
| **Fase 5** | Resilience Backoffice, DLQ Inspector & 1-Click Replay Engine, PostgreSQL BRIN & Redis Stream Trimming | ✅ **SELESAI** | **100%** |
| **Fase 6** | Kinetiq Mission Control — Dedicated `/ops` Portal, Multi-Staff Roles, Granular RBAC Permissions & Audit Logs | ✅ **SELESAI** | **100%** |
| **Fase 7** | Platform Support Excellence — Live User Impersonation & Emergency 2FA Account Recovery | ✅ **SELESAI** | **100%** |
| **Fase 8** | Advanced Product Analytics — User Retention Heatmap & N-Day/N-Week Cohort Matrix | ✅ **SELESAI** | **100%** |
| **Fase 9** | Custom Dashboard Insights & Saved Charts (Widget Builder) | ✅ **SELESAI** | **100%** |
| **Fase 10** | Automated Intelligence — Weekly Email Digest & Anomaly Traffic Drop Detector | ✅ **SELESAI** | **100%** |
| **Fase 11** | Security Hardening & Client Resilience (Issue #45 Broken Access Control & Issue #43 Auth Resilience) | 📋 **TERENCANA (PRIORITAS TINGGI)** | **0%** |
| **Fase 12** | High-Throughput Pipeline Optimization & Custom Insights Advanced Aggregations | 📋 **TERENCANA** | **0%** |
| **Fase 13** | Developer Experience & Alerting Resilience (Live Inspector & Smart Snooze) | 📋 **TERENCANA** | **0%** |
| **Fase 14** | Transactional Mailer Engine & Outbox Reliability Dispatcher | 📋 **TERENCANA** | **0%** |
| **Fase 15** | Deep Product Analytics — User Explorer & Activity Timeline View | 📋 **TERENCANA** | **0%** |
| **Fase 16** | Ingestion Intelligence — Client Fingerprinting & Geo-IP/Device Breakdown | 📋 **TERENCANA** | **0%** |
| **Fase 17** | Enterprise Data Portability — Automated Parquet/JSONL Cloud Storage Sync (S3/R2/GCS) | 📋 **TERENCANA** | **0%** |
| **Fase 26** | Plugin & Webhook Extensibility Framework (Ecosystem & Integrations) | 📋 **TERENCANA** | **0%** |
| **Fase 27** | Self-Hosted Deployment & Operations — 1-Click Installer, Air-Gapped, Backup/Restore | 📋 **TERENCANA** | **0%** |
| **Fase 28** | Self-Hosted Scalability & High Availability — Read Replica, Redis Sentinel, Helm | 📋 **TERENCANA** | **0%** |
| **Fase 29** | Self-Hosted Enterprise Authentication — SSO (SAML/OIDC), LDAP, SCIM | 📋 **TERENCANA** | **0%** |
| **Fase 30** | Self-Hosted Data Lifecycle — Retention, GDPR Deletion, Migration Tooling | 📋 **TERENCANA** | **0%** |
| **Fase 31** | Self-Hosted Observability & Backup Automation — Monitoring Stack, DR Runbook | 📋 **TERENCANA** | **0%** |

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

- [x] **API Key Generator `tlk_live_` & Web UI Rebrand ke Kinetiq**
- [x] **1. Rebrand Package SDK (`packages/sdk`) menjadi `@kinetiq/sdk`** (`Kinetiq` / `KinetiqClient` dengan metode `track()`, `identify()`, `flush()`, serta backward-compatibility alias `KinetiqClient`)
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
  - Multi-channel notification dispatcher untuk Slack (`mrkdwn` blocks), Discord (`rich embeds`), Telegram Bot (`Markdown parse_mode`), dan Custom Webhook (`X-Kinetiq-Signature` & `X-Kinetiq-Signature` HMAC SHA-256).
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

## ✅ Fase 7: Platform Support Excellence — Live Impersonation & Emergency 2FA Recovery *(100% SELESAI)*

Menyempurnakan kapabilitas customer support internal di portal `/ops`:

- [x] **1. Better-Auth Admin Impersonation (`admin.impersonateUser`)**:
  - Endpoint backend untuk meng-generate impersonation session token ke tenant tertentu tanpa membocorkan kata sandi.
  - Tombol *"Impersonate Tenant"* di daftar tenant `/ops` yang memungkinkan platform staff membuka dashboard tenant dengan banner peringatan audit visual (*"You are currently impersonating [User] - Audit Logging Active"*).
  - Mekanisme 1-Click Stop Impersonation untuk kembali ke `/ops`.
- [x] **2. Emergency 2FA Account Recovery**:
  - Tombol aksi darurat di portal staff untuk me-reset 2FA bagi user yang kehilangan Authenticator app & recovery codes setelah verifikasi identitas manual.
  - Pencatatan otomatis ke `platform_audit_logs` dengan alasan reset wajib diisi.

---

## ✅ Fase 8: Advanced Product Analytics — User Retention Heatmap & Cohort Matrix *(100% SELESAI)*

Meningkatkan kedalaman analisis produk ke level enterprise (setara Mixpanel/PostHog):

- [x] **1. Backend Cohort Retention Engine (`apps/api/internal/analytics`)**:
  - SQL kueri efisien untuk menghitung N-Day (Day 0, 1, 7, 14, 30) dan N-Week retention rate berdasarkan `distinct_id` / `user_id`.
  - Definisi initial event (misal: `signup` atau `app_opened`) vs return event (misal: `feature_used` atau `purchase`).
  - Endpoint REST API: `GET /api/v1/projects/:projectId/analytics/retention`.
- [x] **2. Retention Heatmap Grid UI**:
  - Tabel matriks kohort interaktif di halaman proyek dashboard (`/app/projects/[projectId]`) dengan degradasi warna emerald (gradien intensitas persentase retensi).
  - Filter rentang tanggal dan segmentasi kohort (Harian / Mingguan).

---

## ✅ Fase 9: Custom Dashboard Insights & Saved Charts (Widget Builder) *(100% SELESAI)*

Memberikan fleksibilitas bagi pengguna untuk menyusun metrik dashboard sesuai kebutuhan bisnis spesifik:

- [x] **1. Schema & Backend Custom Widgets**:
  - Tabel `project_insights` / `custom_widgets` (nama widget, tipe visualisasi: bar/line/metric, aggregation: count/unique/sum, target event, dan filter properti).
  - CRUD REST API: `GET/POST/PUT/DELETE /api/v1/projects/:projectId/insights`.
- [x] **2. Interactive Widget Builder UI**:
  - Modal "Add Custom Insight / Widget" dengan live preview chart.
  - Custom insight widget grid di Bento dashboard proyek (`/app/projects/[projectId]`) dengan auto-computed real-time values.

---

## ✅ Fase 10: Automated Intelligence — Weekly Email Digest & Anomaly Traffic Drop Detector *(100% SELESAI)*

Automasi notifikasi cerdas agar user tidak perlu setiap hari membuka dashboard:

- [x] **1. Weekly Performance Email Digest**:
  - Background worker cron yang mengompilasi total event, top events, conversion rate funnel, dan kuota tersisa selama 7 hari terakhir.
  - Template email HTML responsif yang dikirim ke Workspace Owner & Admin setiap Senin pagi via mailer outbox.
- [x] **2. Anomaly Traffic Drop Detector**:
  - Deteksi penurunan drastis volume event (>50% drop dibandingkan rata-rata 3 hari terakhir di jam yang sama).
  - Trigger instant alert ke channel Slack/Discord/Telegram untuk mencegah SDK mati atau integrasi frontend klien yang rusak.

---

## 📋 Fase 11: Security Hardening & Client Resilience (Issue #45 & Issue #43) *(Prioritas Utama)*

Fokus pada remediasi celah keamanan broken access control, pencegahan kebocoran data antar-tenant, dan ketahanan UI saat service backend/auth offline:

- [ ] **1. Remediasi Broken Access Control & Cross-Tenant Data Leakage (Issue #45)**:
  - **Pembersihan Frontend (`/app/settings`)**:
    - Hapus tab dan seluruh markup **"Resilience & DLQ"** dari halaman client settings (fitur ini eksklusif milik portal internal `/ops`).
    - Hapus tab dan markup **"Admin & Outbox"** (Platform User Directory & Local Dev Email Outbox) dari halaman client settings.
    - Bersihkan pemanggilan `dlqApi`, `fetchDLQ()`, `workspaceApi.listAdminUsers()`, dan `adminUsers` dari `loadAll()`.
  - **Otorisasi Backend (`apps/auth/src/index.ts`)**:
    - Batasi endpoint `/api/workspace/admin/users*` agar hanya dapat diakses oleh staf platform internal (`isPlatformStaff = true` atau role superadmin).
    - Filter query outbox di `GET /api/workspace` agar hanya menampilkan email milik pengguna yang sedang login atau organisasi aktif terkait (bukan outbox global seluruh sistem).
    - Tambahkan authorization guard pada mutasi workspace (`PATCH /api/workspace`, `PATCH/DELETE /api/workspace/members/*`, `DELETE /api/workspace/invitations/*`) untuk memastikan pemanggil berstatus `owner` atau `admin` pada workspace tersebut.
- [ ] **2. Web Client Resilience & Network Connection Feedback (Issue #43)**:
  - Global network error interceptor / toast alert untuk mendeteksi ketika auth service `:3001` atau backend API unreachable (`ERR_CONNECTION_REFUSED`), menggantikan console error spam dengan feedback UI yang ramah (*"Auth service unreachable, please check connection"*).
  - Fallback error boundary pada dynamically imported route chunks saat Vite HMR dev server melakukan polling restart.

---

## 📋 Fase 12: High-Throughput Pipeline Optimization & Custom Insights Advanced Aggregations *(Improvement)*

Fokus pada efisiensi skala data masif dan fleksibilitas metrik kustom di dashboard:

- [ ] **1. Ingestion Pipeline & High-Throughput Batching**:
  - In-memory adaptive buffer & sliding batch flusher di API untuk ingestion masif (ribuan event per detik).
  - Optimalisasi Redis pipeline multi-exec (`XADD` batches) dan zero-allocation JSON streaming decoding.
  - Minimalisasi alokasi memori dan latency p99 ingestion di bawah 20ms.
- [ ] **2. Custom Insights Widget Enhancements**:
  - Dukungan fungsi agregasi lanjutan pada `project_insights`: `avg_property`, `min_property`, `max_property`.
  - Filter rentang waktu per-widget independen (*"Last 24h"*, *"Last 7d"*, *"Last 30d"*).
  - Fleksibilitas visual: dukungan reorder posisi widget di Bento grid dashboard.

---

## 📋 Fase 13: Developer Experience & Alerting Resilience *(Improvement)*

Meningkatkan kenyamanan developer saat melakukan debugging live dan keandalan sistem notifikasi:

- [ ] **1. Real-Time Live Stream Inspector & Filter**:
  - Filter instan di sisi klien pada halaman `/app/projects/[projectId]/live` berdasarkan `event_name`, `distinct_id`, atau nilai properti.
  - Kontrol stream interaktif: tombol *"Pause/Resume Stream"* untuk membekukan feed tanpa memutus koneksi SSE.
  - Fitur *"Copy as cURL"* dan *"Copy Raw JSON"* per-event untuk mempermudah reproduksi bug integrasi SDK.
- [ ] **2. Alerting Resilience & Smart Snooze / Recovery**:
  - Notifikasi *"Resolved / Recovered"* otomatis saat traffic atau kondisi alert kembali normal di bawah threshold.
  - Fitur *"Snooze Alert"* (pilihan: 1 jam, 6 jam, 24 jam) langsung dari dashboard agar tim on-call tidak terganggu *alert fatigue*.
  - Live preview payload uji coba alert sebelum rule disimpan.

---

## 📋 Fase 14: Transactional Mailer Engine & Outbox Reliability Dispatcher *(Improvement)*

Memastikan seluruh email transaksional dan weekly digest terkirim dengan jaminan keandalan tinggi:

- [ ] **1. Asynchronous Outbox Worker & Retries**:
  - Background worker berdedikasi untuk memproses antrean tabel `auth_email_outbox`.
  - Strategi *Exponential Backoff Retry* untuk kegagalan sementara pada SMTP atau provider Resend.
  - Pelacakan status siklus hidup email: `stored` $\rightarrow$ `sending` $\rightarrow$ `sent` / `failed` disertai pencatatan `error_message` mendalam.
- [ ] **2. Outbox Retention & Housekeeping**:
  - Auto-purge riwayat email yang telah berstatus `sent` lebih dari 30 hari guna menjaga kebersihan storage database.

---

## 📋 Fase 15: Deep Product Analytics — User Explorer & Activity Timeline View *(Fitur Baru)*

Memberikan visibilitas 360 derajat terhadap perilaku setiap pengguna aplikasi:

- [ ] **1. User Explorer Directory (`/app/projects/[projectId]/users`)**:
  - Daftar seluruh user / pelanggan yang terlacak berdasarkan `distinct_id`.
  - Pencarian cepat berdasarkan ID, email, atau atribut first-seen / last-seen.
  - Ringkasan metrik per-user: Total events, session count, dan properti user profil (`identify()` payload).
- [ ] **2. Vertical Interactive Activity Timeline**:
  - Visualisasi kronologis vertikal seluruh event yang dilakukan oleh user terpilih (misal: `signup` $\rightarrow$ `dashboard_viewed` $\rightarrow$ `plan_upgraded`).
  - Drawer inspeksi detail payload properties dan timestamp presisi per-event.

---

## 📋 Fase 16: Ingestion Intelligence — Client Fingerprinting & Geo-IP/Device Breakdown *(Fitur Baru)*

Pengayaan metadata event otomatis tanpa membebani developer klien:

- [ ] **1. Server-Side Client Enrichment**:
  - Deteksi otomatis Geo-IP (Negara, Kota) dari IP remote klien tanpa menyimpan IP sensitif secara permanen.
  - Parser User-Agent otomatis untuk mengekstrak Browser (Chrome/Safari/Firefox), Sistem Operasi (macOS/Windows/Linux/iOS/Android), dan Form-Factor Device (Desktop/Mobile/Tablet).
  - Injeksi otomatis metadata enrichment ke kolom `properties` (`$geo_country`, `$device_type`, `$os`, `$browser`).
- [ ] **2. Demographic & Device Analytics Widgets**:
  - Komponen visual donat & bar chart distribusi Device dan Peta Negara di overview dashboard proyek.

---

## 📋 Fase 17: Enterprise Data Portability — Automated Cloud Storage Sync (S3/R2/GCS) *(Fitur Baru)*

Mencegah *vendor lock-in* dan memberikan kebebasan akses data bagi tim data warehouse / BI:

- [ ] **1. Scheduled Data Batch Exporter**:
  - Background export job harian/mingguan yang mengekspor seluruh raw event ke format terkompresi `JSONL.gz` atau `Apache Parquet`.
  - Integrasi multi-cloud storage: AWS S3, Cloudflare R2, dan Google Cloud Storage via S3-compatible API.
- [ ] **2. Storage Integration Settings UI**:
  - Menu konfigurasi bucket storage di `/app/projects/[projectId]/settings` dengan validasi kredensial dan tes koneksi langsung.

---

## 📋 Fase 18: Enterprise Compliance — Workspace Audit Trail & Activity Logs *(Improvement)*

Memberikan akuntabilitas dan jejak forensik bagi Workspace Owner & Admin terhadap seluruh tindakan sensitif:

- [ ] **1. Dedicated Workspace Audit Logging Interceptor**:
  - Tabel `workspace_audit_logs` untuk mencatat mutasi API key (create/revoke), pengelolaan member & role, perubahan billing plan, dan update alert rules / storage sync.
  - Pencatatan konteks aktor: Actor ID, Email, IP Address, User Agent, dan metadata perubahan sebelum/sesudah.
- [ ] **2. Workspace Audit Logs UI**:
  - Tab *"Audit Logs"* di `/app/settings` dengan filter jenis aksi, pencarian aktor, dan drawer inspeksi diff JSON metadata.

---

## 📋 Fase 19: Database Query Performance & Read Replica Routing *(Improvement)*

Mengoptimalkan throughput kueri analitik berat pada skala data jutaan event:

- [ ] **1. Connection Pool Separation & Read-Replica Routing**:
  - Pemisahan pool write (ingestion & mutasi) dan pool read (dashboard analytics).
- [ ] **2. Adaptive Redis Query Caching**:
  - Caching bertingkat untuk kueri agregasi historis (Cohort Matrix, Funnels, Top Events) dengan TTL adaptif guna mencegah full table scan berulang.

---

## 📋 Fase 20: SDK Telemetry Resilience & Offline Persistence *(Improvement)*

Mencegah hilangnya event di browser saat terjadi network drop atau penutupan tab secara tiba-tiba:

- [ ] **1. Pluggable Local Storage Engine (`IndexedDB` / `localStorage` / `Memory`)**:
  - Penyimpanan event asinkron ke storage browser klien jika network offline, dengan auto-sync instan saat event `online` terdeteksi.
- [ ] **2. Beacon API & Page Lifecycle Unload**:
  - Pemanggilan `fetch(..., { keepalive: true })` atau `navigator.sendBeacon` pada event `visibilitychange` / `pagehide` agar payload terakhir tetap terkirim saat tab ditutup.

---

## 📋 Fase 21: Kinetiq Rebranding & Documentation Decoupling *(Public Release Prep)*

Rebranding menyeluruh ke nama **Kinetiq** dan restrukturisasi dokumentasi (`apps/docs`) agar memisahkan secara ketat panduan **Self-Hosted Community Edition** dengan kapabilitas **Managed Cloud Platform**:

- [ ] **1. Project Rebranding to Kinetiq**:
  - Rebranding identitas nama aplikasi dari `kinetiq` / `kinetiq` menjadi **`Kinetiq`** (Open-Source Real-Time Event Telemetry & Product Analytics Engine).
  - Clean rebrand SDK murni menjadi `@kinetiq/sdk` (clean cutover, tanpa backward compatibility alias).
- [ ] **2. Documentation Taxonomy Decoupling (`apps/docs`)**:
  - Pemisahan navigasi Astro Starlight:
    - **Kinetiq Self-Hosted (Community Edition)**: 1-Click Docker Quickstart, Environment Variables, Reverse Proxy (Nginx/Caddy), Backup/Restore TimescaleDB, Hardware Sizing, REST API reference.
    - **Kinetiq Cloud (Enterprise / SaaS)**: Quotas & Pricing, Midtrans/Stripe Billing, Platform Superadmin Ops (`/ops`), Multi-Tenant RBAC Invites, Emergency 2FA & Impersonation.
  - Sembunyikan endpoint internal superadmin (`/api/v1/ops/*`) dari dokumentasi publik self-hosted.

---

## 📋 Fase 22: Codebase Splitting & Self-Hosted Engine Sanitization *(Public Release Prep)*

Menyiapkan distribusi open-source self-hosted yang aman dan bersih dari kode/rahasia monetisasi cloud:

- [ ] **1. Automated Sanitization Script (`scripts/export-self-hosted.sh`)**:
  - Script otomatis untuk mengekstrak core ingestion, worker, timescaleDB storage, analytics dashboard, dan SDK ke direktori distribusi mandiri.
  - Pengecualian mutlak (*exclusion rules*): Hapus kode billing (`apps/api/internal/billing`, Midtrans/Stripe), modul superadmin backoffice (`apps/api/internal/superadmin`, portal `/ops`), dan audit internal platform.
- [ ] **2. Self-Hosted Packaging & Standalone Verification**:
  - Verifikasi file `docker-compose.yml` 1-click self-hosted (TimescaleDB, Redis, Kinetiq API, Kinetiq Web) dapat berjalan sukses dari nol tanpa dependensi cloud.
  - Health check & automated regression test pada distribusi self-hosted hasil sanitasi.

---

## 📋 Fase 23: Public Repository Provisioning & 1-Click Open-Source Release *(Public Release)*

Mempublikasikan Kinetiq ke komunitas open-source global:

- [ ] **1. New Public GitHub Repository Provisioning (`agpprastyo/kinetiq`)**:
  - Inisialisasi repository publik baru dengan commit history bersih (clean initial commit tanpa commit audit/rahasia masa lalu).
  - README.md interaktif kelas dunia: Badges, Architecture Diagram, 1-Click Deploy button, Demo GIF, dan Benchmark Comparison vs PostHog/Mixpanel.
- [ ] **2. Automated Release Workflow & Container Registry**:
  - GitHub Actions CI/CD untuk build dan publish Docker Image publik ke GitHub Container Registry (`ghcr.io/agpprastyo/kinetiq-api`, `ghcr.io/agpprastyo/kinetiq-web`).
  - Pembuatan GitHub Release `v1.0.0` (Community Edition).


---

## 📋 Fase 24: OpenTelemetry Instrumentation & Monitoring Stack *(Observability)*

Melengkapi observabilitas yang sudah ada (W3C `traceparent`, `/metrics` Prometheus, `slog` JSON) dengan OTel SDK resmi dan stack monitoring siap pakai untuk **Self-Hosted** maupun **Cloud**:

- [ ] **1. OTel SDK & OTLP Exporter (opt-in)**:
  - Integrasi `go.opentelemetry.io/otel` di API & Worker; aktif hanya jika `OTEL_EXPORTER_OTLP_ENDPOINT` di-set (default: off, zero overhead).
  - Span otomatis untuk HTTP (Fiber), pgx (SQL), dan Redis; propagasi konteks ke service Auth (Bun/Hono).
- [ ] **2. Self-Hosted Monitoring Profile**:
  - `docker-compose.monitoring.yml` opsional (Prometheus + Grafana) dengan dashboard `kinetiq-overview.json` (ingestion EPS, worker lag, DLQ, p99 latency, cache hit ratio).
- [ ] **3. Cloud Observability**:
  - Konfigurasi OTLP ke APM terkelola (Grafana Cloud/Honeycomb/Datadog), alert SLO dasar, dan sampling (head-based).

---

## 📋 Fase 25: Dual-Repo Governance, Sync & Community Contribution *(Public Release — wajib sebelum Fase 23 publish)*

Mengatur pemeliharaan dua repo (private monorepo + public `kinetiq`), sinkronisasi, dan kontribusi komunitas tanpa kebocoran kode cloud:

- [ ] **1. Keputusan Fondasi**: lisensi (Apache-2.0/AGPL/BSL), DCO vs CLA, source of truth (A: private-first → B: open-core).
- [ ] **2. Sync Tooling**: `export-manifest.txt`, `leak-scan.sh`, `sync-to-public.sh` (PR bot, deteksi drift), `import-from-public.sh` (reverse-import + attribution).
- [ ] **3. Governance & Security**: CONTRIBUTING/GOVERNANCE/SECURITY/CODEOWNERS, fork-PR tanpa secret, embargo vulnerability, runbook hotfix.
- [ ] **4. Migrasi DB**: pisah `migrations/core` & `migrations/cloud` + test upgrade antar versi.
- [ ] **5. Fase 25b (RFC)**: Open-Core — public jadi upstream, modul cloud sebagai overlay private.

---

## 📋 Fase 26: Plugin & Webhook Extensibility Framework *(Ecosystem & Integrations)*

Menyediakan integrasi ekosistem pihak ketiga dan pengiriman event *real-time* yang andal untuk **Community** dan **Cloud**:

- [ ] **1. Outbound Webhook Delivery Engine (Reliable Event Dispatcher)**:
  - Antrean terpisah via Redis Stream / Worker goroutine pool di Go untuk dispatching HTTP POST asinkron tanpa membebani throughput ingestion.
  - HMAC SHA-256 Signature verification (`X-Kinetiq-Signature`) dan timestamp untuk verifikasi integritas target endpoint.
  - Exponential retry backoff (5x retries) dan circuit breaking otomatis (status `degraded`/`suspended`) untuk webhook yang gagal berkelanjutan.
  - Webhook delivery history logger (100 log pengiriman terakhir per webhook: status code, latency ms, error message).
- [ ] **2. SSRF Protection & Security Guardrails**:
  - DNS pre-resolution & private IP filter (memblokir loopback `127.0.0.1`, RFC1918 internal subnets, dan link-local/cloud metadata `169.254.169.254`).
  - Strict network timeout (connect: 3s, read: 5s).
- [ ] **3. Webhooks & Integrations UI (`apps/web`)**:
  - Manajemen webhook di dashboard (`/app/projects/:id/webhooks`): Create/Edit webhook modal, HMAC secret key viewer, dan Event Filter selector.
  - Live test delivery button (`kinetiq.ping`) dengan modal preview payload & status response.
  - Log viewer & drawer untuk inspeksi detail payload, response headers, dan tombol retry manual.



---

## 📋 Fase 27: Self-Hosted Deployment & Operations — 1-Click Installer, Air-Gapped, Backup/Restore *(Improvement — Self-Hosted)*

Mempermudah adopsi Community Edition di lingkungan self-hosted (on-premise, air-gapped, edge) dengan deployment 1-click dan operasi hari-ke-2 (backup/restore/upgrade) yang andal. Spesifikasi detail: [`docs/plans/FASE_27_SPECIFICATION.md`](file:///home/agprastyo/orca/workspaces/streampulse-mvp/project-manager/docs/plans/FASE_27_SPECIFICATION.md).

- [ ] **1. 1-Click Installer & Bootstrap Wizard**: `install.sh` (Linux/macOS), web `/setup` first-run wizard, preflight checks.
- [ ] **2. Reverse Proxy & TLS Terintegrasi**: Profil `docker-compose.tls.yml` (Caddy auto-LE / Nginx+certbot), custom cert mount, HSTS.
- [ ] **3. Backup & Restore Terstandarisasi**: `kinetiq backup`/`restore` CLI, checksum validation, dry-run, scheduled backup sidecar.
- [ ] **4. Air-Gapped / Offline Deployment**: Bundle image tarball + manifest digest, `install.sh --offline`.
- [ ] **5. Health Check & Auto-Update Notifier**: `/healthz`, `/readyz`, opt-in update banner (no auto-apply).

---

## 📋 Fase 28: Self-Hosted Scalability & High Availability *(Improvement — Self-Hosted)*

Pola deployment HA untuk self-hosted skala menengah-besar. Spesifikasi: [`docs/plans/FASE_28_SPECIFICATION.md`](file:///home/agprastyo/orca/workspaces/streampulse-mvp/project-manager/docs/plans/FASE_28_SPECIFICATION.md).

- [ ] **1. PostgreSQL HA & Read-Replica Routing**: `DATABASE_READ_URL`, replica lag fallback.
- [ ] **2. Redis HA (Sentinel / Cluster)**: auto-failover.
- [ ] **3. Horizontal Worker Scaling**: stateless worker, leader election, graceful drain.
- [ ] **4. Kubernetes / Helm Chart**: HPA, PDB, anti-affinity.
- [ ] **5. Capacity Planning Docs**: sizing guide.

---

## 📋 Fase 29: Self-Hosted Enterprise Authentication — SSO, LDAP, SCIM *(Improvement — Self-Hosted)*

Autentikasi enterprise untuk self-hosted. Spesifikasi: [`docs/plans/FASE_29_SPECIFICATION.md`](file:///home/agprastyo/orca/workspaces/streampulse-mvp/project-manager/docs/plans/FASE_29_SPECIFICATION.md).

- [ ] **1. SAML 2.0 & OIDC SSO**: IdP metadata config, JIT provisioning, group-to-role mapping.
- [ ] **2. LDAP / Active Directory**: bind/search/sync.
- [ ] **3. SCIM 2.0 Provisioning**: `/scim/v2/Users`, `/Groups`.
- [ ] **4. Session & Security**: SSO-only mode, MFA step-up.

---

## 📋 Fase 30: Self-Hosted Data Lifecycle — Retention, GDPR, Migration Tooling *(Improvement — Self-Hosted)*

Siklus hidup data di self-hosted. Spesifikasi: [`docs/plans/FASE_30_SPECIFICATION.md`](file:///home/agprastyo/orca/workspaces/streampulse-mvp/project-manager/docs/plans/FASE_30_SPECIFICATION.md).

- [ ] **1. Retention Policy Engine**: per-project retention, partition drop, preview affected rows.
- [ ] **2. GDPR / Privacy Deletion**: delete by distinct_id, right-to-be-forgotten API, audit log.
- [ ] **3. Migration Tooling**: `kinetiq import posthog/mixpanel`, dry-run, idempotent.
- [ ] **4. Storage Optimization**: TimescaleDB compression policy, vacuum scheduling.

---

## 📋 Fase 31: Self-Hosted Observability & Backup Automation — Monitoring Stack, DR Runbook *(Improvement — Self-Hosted)*

Operasi hari-ke-2 untuk self-hosted. Spesifikasi: [`docs/plans/FASE_31_SPECIFICATION.md`](file:///home/agprastyo/orca/workspaces/streampulse-mvp/project-manager/docs/plans/FASE_31_SPECIFICATION.md).

- [ ] **1. Monitoring Stack Siap Pakai**: `docker-compose.monitoring.yml`, dashboard `kinetiq-overview.json`.
- [ ] **2. Ops Alerting**: Prometheus alert rules + Alertmanager.
- [ ] **3. Automated Backup & DR**: scheduled backup ke S3/R2/GCS, retention rotation, restore drill.
- [ ] **4. Incident Response Runbook**: triage runbook, graceful degradation mode.
