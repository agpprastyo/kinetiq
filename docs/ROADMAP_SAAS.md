# Tilik (ex-StreamPulse): Product Audit & E2E SaaS Master Roadmap
**Role:** Principal Product Manager (B2B DevTools & Open-Core SaaS)  
**Brand Identity:** **Tilik** *(Jawa/Indonesia: Mengamati dengan teliti, menengok, menginspeksi)*  
**SDK & Key Identity:** `@tilik/sdk` | `tilik.track()` | API Key Prefix: `tlk_live_<prefix>_<secret>`  
**Target Business Model:** Dual-Distribution (**100% Feature-Complete Open-Source Self-Hosted** + **Managed Cloud SaaS**)

---

## 1. Keputusan Strategis & Arsitektur Produk (Locked-In)

1. **Identitas Brand Baru — "Tilik"**:
   - **Filosofi**: Dalam bahasa Jawa & Indonesia, *Tilik* berarti menengok, mengamati dengan saksama, atau menginspeksi. Sangat relevan dengan esensi *real-time product analytics & live event inspection*.
   - **Developer Ergonomics**: Pendek (5 huruf, 2 suku kata), mudah diketik di kode (`tilik.track('checkout')`), dengan format kunci API `tlk_live_...` dan paket NPM `@tilik/sdk`.
2. **Design System Baru — "Tilik Emerald Bento" (Ref: Quixotic UI)**:
   - Mengadopsi estetika **Soft-Emerald Bento Grid** (`#127852` Forest Emerald, `#94C2AF` Sage Mint, latar `#EEF1F4`, kartu putih bersih `rounded-3xl`, *Floating Top Pill Bar*, *Floating Left Icon Dock*, dan **Ultra-Soft Ambient Shadow** tanpa shadow tebal/kasar).
   - Spesifikasi teknis lengkap tersedia di [`docs/DASHBOARD_REDESIGN_SPEC.md`](file:///home/agprastyo/streampulse-mvp/docs/DASHBOARD_REDESIGN_SPEC.md).
3. **Filosofi Open-Source Murah Hati (Generous Open-Core)**:
   - Seluruh fitur produk inti termasuk **Multi-Tenant Organizations, Team RBAC (`owner`, `admin`, `viewer`), Live SSE Tail, Funnel, Breakdown, CSV Export, dan Webhook Alerting** dibuka **100% di versi Open-Source**.
   - **Tilik Cloud** dimonetisasi murni dari **kemudahan tanpa urus server (Zero-Maintenance), SLA & High Availability, Automated Backup, dan Tier Kuota Event Bulanan**.
4. **Arsitektur Polymorphic (Multi-Provider Pattern)**:
   - **Payment Gateway (`billing.PaymentProvider` interface)**: Mendukung provider lokal Indonesia (**Midtrans / Xendit** — QRIS, Virtual Account, E-Wallet dalam IDR) sebagai prioritas utama, sekaligus siap dihubungkan ke provider global (**Stripe / LemonSqueezy** dalam USD).
   - **Transactional Email (`mailer.EmailProvider` interface)**: Mendukung **Standard SMTP** (Self-Hosted OSS), **Resend**, **Postmark**, dan **Console/Log Adapter** (Local Dev).

---

## 2. Master Product Roadmap (Urutan Fase Eksekusi)

```mermaid
flowchart LR
    P0["Fase 0 (FOUNDATION FIX)\nBento Redesign, Profile, Unique Name,\nShadow Fix & Multi-Key Settings"] --> P1["Fase 1\nRebrand ke Tilik, Bilingual LP\n& 1-Click Self-Hosted Docker"]
    P1 --> P2["Fase 2\nMulti-Tenant Workspace, RBAC\n& Polymorphic Mailer"]
    P2 --> P3["Fase 3\nAlerting Engine, Onboarding\nWizard & Live Test Event"]
    P3 --> P4["Fase 4\nCloud Billing (Midtrans/Stripe)\n& Quota Enforcement"]
    P4 --> P5["Fase 5\nSuperadmin Backoffice, DLQ UI\n& DB Partitioning"]
```

---

### Fase 0: Core UX Remediation, Bento Dashboard Redesign & Project Settings Overhaul *(Prioritas Fundamental)*
*Goal: Membereskan seluruh utang UX/UI dan melengkapi fitur manajemen dasar aplikasi sebelum dipamerkan ke publik.*
*(Detail System Design: [`docs/DASHBOARD_REDESIGN_SPEC.md`](file:///home/agprastyo/streampulse-mvp/docs/DASHBOARD_REDESIGN_SPEC.md))*

1. **Redesign Dashboard Bergaya "Quixotic" Soft-Emerald Bento UI**:
   - **Floating Pill Topbar & Left Icon Dock**: Navigasi kapsul melayang di bagian atas dan dock ikon vertikal di sisi kiri.
   - **Greeting Header**: `"Welcome Back, {user.name}"` + kapsul filter rentang waktu (`1h`, `24h`, `7d`, `30d`) + tombol aksi kapsul.
   - **Asymmetric Bento Grid**:
     - *Emerald Hero Card*: Kartu hijau zamrud menampilkan project aktif, total event, dan prefix API key.
     - *Pill-Bar Volume Chart*: Grafik batang kapsul membulat dengan tekstur garis diagonal dan sorotan hijau solid + badge `+%` pada titik tertinggi.
     - *Conversion Wave Card*: Persentase konversi funnel dengan sparkline area dan tombol kapsul `Live Tail ↑` / `Export ↓`.
     - *Clean Recent/Top Events Table*: Daftar event bersih dengan indikator status hijau.
2. **Reformasi Shadow di Seluruh Aplikasi (Fix Heavy Shadows)**:
   - Menghapus seluruh `shadow-xl`, `shadow-lg`, dan neon glow kasar; menggantinya dengan *ultra-soft ambient diffused shadow* (`--shadow-bento`, `--shadow-pill`).
3. **Profile & Account Management (`/app/profile`)**:
   - Halaman pengaturan akun user untuk **Ganti Foto Profil (Avatar)**, **Ubah Nama**, **Ganti Password**, serta **Manajemen Sesi Login Aktif (Revoke Device Sessions)**.
4. **Validasi Nama Project Unik (`/app` & `/app/projects/new`)**:
   - Mencegah pembuatan atau pengubahan nama project yang sama dalam satu akun/organisasi meskipun UUID berbeda (`UNIQUE INDEX ON projects(owner_user_id, LOWER(TRIM(name)))` + HTTP `409 Conflict` + validasi UI).
5. **Pembersihan "Slop" pada `/app/projects/new`**:
   - Menghapus warna hardcoded (`bg-[#090a0f]`, `text-white`) yang merusak tampilan Light Mode, memperbaiki snippet kode (tab `@tilik/sdk`, `cURL`, `Fetch`), dan menambahkan tombol *Send Test Event*.
6. **Overhaul Halaman Project Settings (`/app/projects/[projectId]/settings`)**:
   - **Rename Project**: Form ubah nama project secara langsung.
   - **Multi-API Key & Tabel Daftar Key**: Menghapus batasan 1-key-per-project; mendukung pembuatan banyak API key dengan label nama (*Web Prod*, *iOS App*, *Staging*), menampilkan daftar key aktif/revoked (`Prefix`, `Created At`, `Last Used At`, `Expires At`), serta tombol **Create**, **Rotate**, dan **Revoke** per key.
   - **Pengaturan Tambahan per Project**:
     - *Data Retention TTL* (`30 / 90 / 180 / 365 hari`).
     - *CORS Allowed Origins* (Domain Whitelist untuk keamanan Browser SDK).
     - *Ingestion Rate Limit & IP Anonymization Toggle*.
     - *Danger Zone*: Pause/Archive Project, Purge All Events (reset data testing), dan Delete Project Permanently.

---

### Fase 1: Full Rebrand ke "Tilik", Bilingual Landing Page (ID/EN) & 1-Click Self-Hosted Docker
*Goal: Mengubah wajah proyek menjadi **Tilik**, merilis Landing Page komersial dwibahasa (selaras dengan tema Soft-Emerald Bento), dan memastikan user bisa menjalankan seluruh stack dengan 1 perintah Docker.*

1. **Full Codebase & Brand Rebranding (`StreamPulse` -> `Tilik`)**:
   - **API Key Prefix**: Ubah generator menjadi `tlk_live_<prefix>_<secret>` (tetap mendukung validasi mundur untuk `sp_live_`).
   - **Client SDK (`packages/sdk`)**: Rename paket menjadi `@tilik/sdk`, class utama `TilikClient` (`Tilik.init(...)`, `tilik.track(...)`).
   - **Web Dashboard, Auth & Docker**: Ubah identitas visual, meta tags, dan konfigurasi ke **Tilik**.
2. **High-Converting Bilingual Landing Page (`apps/web/src/routes/+page.svelte`)**:
   - Halaman pemasaran dengan tema **Soft-Emerald Bento** + **Toggle Bahasa Indonesia / English**:
     - Hero Section + Preview Dashboard Bento Interaktif.
     - Interactive Live Demo Widget (klik tombol simulasi event -> grafik bergerak real-time).
     - Developer Experience Showcase (`@tilik/sdk` 5 baris kode).
     - Self-Hosted vs Tilik Cloud Comparison.
     - Pricing Section (Toggle **IDR Rp** & **USD $**).
3. **1-Click Self-Hosted Packaging (Production Docker Compose)**:
   - Multi-stage `Dockerfile` untuk `apps/api` (`api` + `worker`), `apps/auth`, dan `apps/web`.
   - `docker-compose.selfhost.yml` dengan Reverse Proxy tunggal + auto-migration saat startup.

---

### Fase 2: Multi-Tenant Organizations, Team RBAC & Polymorphic Mailer (Open-Source Core)
1. **Polymorphic Email Service (`internal/mailer` & `apps/auth`)**:
   - Interface `EmailProvider` dengan adapter `SMTPProvider` (Self-Hosted OSS), `ResendProvider` / `PostmarkProvider` (Cloud), dan `ConsoleProvider` (Dev).
2. **Penyelesaian Multi-Tenant Organization & RBAC**:
   - Menghubungkan tabel `organizations` dan `organization_members` ke seluruh alur project, workspace switcher, dan halaman undangan tim (`/app/settings/team`) dengan role `owner`, `admin`, `viewer`.
3. **Auth Hardening**:
   - Forgot/Reset Password, Email Verification, dan Login dengan **GitHub / Google OAuth**.

---

### Fase 3: End-to-End Alerting Engine & Interactive Onboarding
1. **Menghidupkan Alerting Engine (`apps/api/internal/alerting`)**:
   - CRUD API `/api/v1/projects/:id/alerts`, background worker evaluator per menit, dan dukungan webhook untuk **Slack**, **Discord**, **Telegram**, serta **Custom HMAC Webhook**.
2. **Interactive Onboarding ("Waiting for First Event")**:
   - Detektor event pertama secara real-time via SSE saat project baru dibuat.

---

### Fase 4: Cloud Monetization — Polymorphic Payment Gateway (Midtrans/Xendit + Stripe) & Quota Engine
1. **Polymorphic Billing Architecture (`apps/api/internal/billing`)**:
   - Interface `PaymentProvider` dengan **Adapter Indonesia (Midtrans / Xendit: QRIS, VA, E-Wallet dalam IDR)** sebagai fokus utama dan **Adapter Global (Stripe dalam USD)**.
2. **Real-Time Event Quota & Usage Metering**:
   - Counter atomik Redis per organisasi per bulan, peringatan email otomatis pada pemakaian **80%** & **100%**, dan proteksi `429 Quota Exceeded`.
3. **Halaman Billing & Langganan (`/app/settings/billing`)**:
   - Aktif saat `TILIK_EDITION=cloud` untuk upgrade paket, pembayaran instan QRIS/VA, dan riwayat invoice.

---

### Fase 5: Superadmin Backoffice, DLQ Management & Skala Produksi
1. **Superadmin Dashboard (`/admin`)**:
   - Pantau MRR (IDR & USD), daftar tenant/organisasi, manual plan override, suspend project spam, dan **Dead-Letter Queue (DLQ) Inspector & Replay**.
2. **Production Database & Queue Hardening**:
   - **PostgreSQL Time-Partitioning** pada tabel `events`, **Redis Stream Auto-Trimming (`XTRIM`)**, dan template dashboard **Grafana + Prometheus**.
