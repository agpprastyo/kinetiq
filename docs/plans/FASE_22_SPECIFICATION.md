# PRD & Technical Specification: Fase 22 — Codebase Splitting & Self-Hosted Engine Sanitization

> **Template Reference**: Standard Feature & Release PRD (`docs/templates/PRD_FEATURE_TEMPLATE.md`)  
> **Target Release / Fase**: Fase 22 (Public Release Prep)  
> **Owner (PM)**: `project-manager`  
> **Target Worktree**: `Core Dev`  
> **Status**: `Backlog / Specs` ➔ `Todo`  
> **Priority**: `P0-Blocker` (Release Gating)  

---

## 1. Overview & Context

### Summary & Background
Kinetiq dirancang dengan dua target distribusi:
1. **Managed Cloud (SaaS)**: Monorepo privat internal saat ini yang memuat fitur enterprise/cloud seperti Multi-Tenant Organizations, Kuota Bulanan & Billing Overages (Midtrans/Stripe), Backoffice Superadmin Portal (`/ops`), Staff Impersonation, dan Audit Trail Internal Platform.
2. **Kinetiq Community Edition (Self-Hosted)**: Distribusi open-source murni yang dirilis ke repository publik GitHub (`agpprastyo/kinetiq`) di bawah lisensi open-source (misal Apache 2.0 / MIT) agar dapat dijalankan secara instan oleh engineer via `docker-compose up -d`.

Untuk memastikan keamanan komersial dan mencegah kebocoran kode hak milik (proprietary code), kredensial, skema database billing, maupun logic kontrol internal platform ke publik, dibutuhkan **automasi sanitasi dan pemisahan codebase yang deterministik, teruji, dan dapat direproduksi ulang (*reproducible automated sanitizer script*)**.

### Current Experience & Friction
Saat ini seluruh kode berada dalam satu monorepo campuran (`streampulse-mvp`). Jika repository publik langsung di-*push* tanpa sanitasi:
- Kode billing (`apps/api/internal/billing`), webhook Midtrans/Stripe, dan skema migrasi tabel finansial akan bocor ke publik.
- Route portal `/ops` (`apps/web/src/routes/ops`) dan API handler superadmin (`apps/api/internal/superadmin`) terekspos.
- Commit history lama monorepo berpotensi mengandung artefak audit internal dan referensi konfigurasi cloud privat.

---

## 2. Target Users & Jobs to be Done
- **Primary Users**: Developer / DevOps / Data Engineer yang ingin melakukan self-hosting telemetry & product analytics engine secara mandiri di server lokal / VPS / Kubernetes mereka.
- **Maintainers**: Core Maintainer Kinetiq yang membutuhkan command 1-baris untuk mengekspor rilis self-hosted bersih dari repo monorepo upstream ke staging repo publik.
- **User Job**: When I export and package Kinetiq for public release, I want an automated, air-gapped sanitization pipeline that strips all cloud/billing/superadmin code and produces a 100% working, standalone Dockerized distribution, so that community users can deploy in 1-click without any leak of cloud proprietary logic.

---

## 3. Goals & Non-Goals

### Goals
1. **Automated Sanitizer Engine (`scripts/export-self-hosted.sh`)**:
   - Skrip Bash portable yang mengekstrak kode sumber upstream ke direktori staging terisolasi (misal `/tmp/kinetiq-self-hosted` atau folder rilis).
   - Menghapus secara mutlak seluruh modul berorientasi Cloud/SaaS:
     - Backend Billing: `apps/api/internal/billing`
     - Backend Superadmin Ops: `apps/api/internal/superadmin`
     - Migrasi Cloud Khusus: Migrasi tabel billing (`000009_phase4_billing_and_quota.*`), platform staff (`000013_add_platform_staff_roles.*`), dan platform audit logs (`000012_create_platform_audit_logs.*`).
     - Frontend Ops Portal: `apps/web/src/routes/ops`
     - Web billing references di navbar/settings (sembunyikan tab Billing jika self-hosted).
2. **Clean Self-Hosted Application Wiring (`apps/api`)**:
   - Di mode self-hosted, modul billing dan superadmin ops tidak di-instansiasi (`c.BillingHandler = nil`, `c.SuperadminHandle = nil`).
   - Binary Go `cmd/api` dan `cmd/worker` tetap ter-compile 100% bersih tanpa import yang merujuk pada package yang dihapus.
3. **Standalone 1-Click Docker Compose Distribution (`deploy/docker-compose.self-hosted.yml`)**:
   - Menyediakan arsitektur compose mandiri berisi:
     - `postgres` (TimescaleDB / Postgres 16)
     - `redis` (Cache & Ingestion Stream Queue)
     - `kinetiq-auth` (Better-Auth service dengan skema SQLite/Postgres lokal)
     - `kinetiq-api` (Go Ingestion & Analytics Engine)
     - `kinetiq-worker` (Go Redis Consumer & Aggregation Worker)
     - `kinetiq-web` (SvelteKit UI Dashboard)
4. **Automated Smoke & Regression Verification (`scripts/test-self-hosted-distribution.sh`)**:
   - Menjalankan linting, build binary Go, build frontend SvelteKit, dan unit test pada hasil direktori sanitasi untuk memastikan tidak ada broken imports (*zero compile errors*).

### Non-Goals (Out of Scope)
- Mengunggah / mem-publish commit ke repo GitHub publik `agpprastyo/kinetiq` (dieksekusi pada **Fase 23**).
- Mengatur CI/CD GitHub Actions release tagging dan publish ke `ghcr.io` (dieksekusi pada **Fase 23**).
- Mengubah core ingestion engine atau skema hypertable events analitik.

---

## 4. Technical Architecture & Sanitization Manifest

### A. Sanitization Exclusion Matrix (Strict Blacklist)

| Komponen | Jalur Direktori / File | Tindakan Sanitasi | Alasan Keamanan |
| :--- | :--- | :--- | :--- |
| **API Billing** | `apps/api/internal/billing/` | **DELETE** | Proprietary payment integration (Midtrans & Stripe). |
| **API Superadmin** | `apps/api/internal/superadmin/` | **DELETE** | Internal ops oversight, quota overrides, & staff telemetry. |
| **Frontend Ops** | `apps/web/src/routes/ops/` | **DELETE** | Internal mission control portal & sensitive impersonation UI. |
| **Cloud Migrations** | `migrations/app/000009_phase4_billing_and_quota.*` | **DELETE / REPLACE** | Skema kuota komersial dan tabel invoice/transaksi. |
| **Staff Migrations** | `migrations/app/000012_create_platform_audit_logs.*`<br>`migrations/app/000013_add_platform_staff_roles.*` | **DELETE / REPLACE** | Skema internal audit logs & RBAC platform staff. |
| **Env Cloud Secrets**| `.env.example` (khusus cloud) | **SANITIZE** | Hapus variabel `MIDTRANS_*`, `STRIPE_*`, `INTERNAL_OPS_*`. |

### B. Conditional Architecture Seam (`apps/api/internal/app/app.go`)
Agar engine API Go dapat berjalan di kedua mode (Cloud Monorepo maupun Sanitized Community Edition):
- `SetupWithContainer(c *Container)` sudah menerapkan defensive nil check:
  ```go
  if c.BillingHandler != nil {
      // route billing hanya dipasang jika handler aktif
  }
  if c.SuperadminHandle != nil {
      // route ops hanya dipasang jika handler aktif
  }
  ```
- Di repositori self-hosted, file `container.go` disederhanakan tanpa memanggil konstruktor billing dan superadmin, atau sanitasi dilakukan dengan stub/dummy interface yang bersih.

### C. Self-Hosted Packaging Manifest (`docker-compose.self-hosted.yml`)
Konfigurasi compose ramah pengguna yang langsung menjalankan seluruh stack:
```yaml
services:
  kinetiq-db:
    image: timescale/timescaledb:latest-pg16
    environment:
      POSTGRES_DB: kinetiq
      POSTGRES_USER: kinetiq
      POSTGRES_PASSWORD: kinetiq_secure_password
    volumes:
      - kinetiq_data:/var/lib/postgresql/data
    ports:
      - "5432:5432"

  kinetiq-redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"

  kinetiq-auth:
    image: kinetiq-auth:latest
    environment:
      DATABASE_URL: postgres://kinetiq:kinetiq_secure_password@kinetiq-db:5432/kinetiq
      BETTER_AUTH_SECRET: ${BETTER_AUTH_SECRET}
      INTERNAL_AUTH_SECRET: ${INTERNAL_AUTH_SECRET}

  kinetiq-api:
    image: kinetiq-api:latest
    environment:
      PORT: 8080
      DATABASE_URL: postgres://kinetiq:kinetiq_secure_password@kinetiq-db:5432/kinetiq
      REDIS_URL: redis://kinetiq-redis:6379
      AUTH_BASE_URL: http://kinetiq-auth:3001

  kinetiq-worker:
    image: kinetiq-worker:latest
    environment:
      DATABASE_URL: postgres://kinetiq:kinetiq_secure_password@kinetiq-db:5432/kinetiq
      REDIS_URL: redis://kinetiq-redis:6379

  kinetiq-web:
    image: kinetiq-web:latest
    ports:
      - "3000:3000"
    environment:
      PUBLIC_API_URL: http://localhost:8080
      PUBLIC_AUTH_URL: http://localhost:3001
```

---

## 5. Implementation Steps for Core Dev

1. **Buat Script Sanitasi Export (`scripts/export-self-hosted.sh`)**:
   - Meng-copy repositori ke direktori target tanpa folder `.git` lama.
   - Melakukan iterasi sanitasi file blacklist sesuai tabel matriks.
   - Memperbarui `package.json`, `go.mod`, dan `apps/docs` ke identitas `Kinetiq`.
   - Menginjeksi `docker-compose.yml` khusus self-hosted dan template `.env.example.selfhosted`.
2. **Kompabilitas Compilation Guard**:
   - Pastikan binary `cmd/api` dan `cmd/worker` pada folder hasil export dapat di-compile dengan `go build -v ./cmd/api` tanpa error package missing.
   - Pastikan `apps/web` dapat di-build dengan `bun run build` tanpa rujukan ke rute `/ops`.
3. **Buat Script Validasi Test Distribution (`scripts/test-self-hosted-distribution.sh`)**:
   - Script otomatis untuk memverifikasi direktori hasil export:
     - Check: Tidak ada string `Midtrans`, `Stripe`, `superadmin` di codebase hasil sanitasi.
     - Check: `go test ./...` lulus 100%.
     - Check: `bun test` pada web & auth lulus 100%.
     - Check: `docker compose config` valid.

---

## 6. Acceptance Criteria (Checklist)

- [ ] Script `scripts/export-self-hosted.sh` tersedia dan berstatus executable (`chmod +x`).
- [ ] Skrip berhasil mengekstrak codebase bersih ke direktori tujuan yang dapat ditentukan via parameter (default: `dist/kinetiq-self-hosted`).
- [ ] Direktori hasil export terbukti **BEBAS** dari:
  - Package `apps/api/internal/billing`
  - Package `apps/api/internal/superadmin`
  - Halaman `apps/web/src/routes/ops`
  - Referensi secret pembayaran Midtrans / Stripe
- [ ] Aplikasi hasil export lulus audit kompilasi:
  - `go build ./cmd/api` dan `go build ./cmd/worker` sukses tanpa broken imports.
  - `apps/web` build sukses via `bun run build`.
- [ ] Tersedia `docker-compose.self-hosted.yml` dan panduan run 1-click di folder hasil export.
- [ ] Script verifikasi `scripts/test-self-hosted-distribution.sh` sukses dengan output hijau (*zero vulnerabilities, zero missing dependencies*).
- [ ] Tidak ada regresi pada repositori utama (`make lint && make test-unit` 100% PASS).
