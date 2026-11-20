# Panduan Alur Kerja Audit & Verifikasi Keamanan (Security Workflow)

Dokumen ini adalah panduan standar audit dan verifikasi keamanan (Security & Threat Verification) pada platform **Kinetiq (`kinetiq-cloud`)**. Tujuannya adalah memastikan setiap endpoint, komponen frontend, dan mekanisme multi-tenancy aman dari kerentanan kritis sesuai standar industri **OWASP Top 10**.

---

## 1. Domain Pengujian Keamanan (OWASP Top 10 Focus)

### A. Broken Access Control & Privilege Escalation (OWASP A01:2021)
- **Definisi**: Kondisi di mana user tanpa hak istimewa dapat mengakses data atau fungsi yang seharusnya dibatasi untuk role tertentu (misalnya `superadmin` / `platform_staff` / `workspace_owner`).
- **Titik Kritis pada Repositori**:
  - `GET /api/workspace/admin/users`: Wajib menolak akses dari user biasa (non-platform staff) dengan status `403 Forbidden`.
  - `PATCH /api/workspace/admin/users/:targetUserId`: Wajib menolak perubahan role atau status banned jika pemanggil bukan platform superadmin.
  - `PATCH/DELETE /api/workspace/members/:memberId`: Pemanggil wajib memiliki hak `owner` atau `admin` pada workspace target.
- **Kriteria Verifikasi**:
  - Aktor dengan role `member` atau `viewer` yang memanggil rute mutasi administratif harus menerima respon HTTP `403 Forbidden` atau `404 Not Found`.

### B. Insecure Direct Object References (IDOR) & Cross-Tenant Data Isolation
- **Definisi**: Pengguna dari satu workspace (Tenant A) dapat membaca, mengubah, atau menghapus resource milik workspace lain (Tenant B) dengan memanipulasi parameter ID.
- **Titik Kritis pada Repositori**:
  - Endpoint `GET /api/workspace`: Data member, invitations, dan outbox wajib di-*scoped* ketat ke `workspace_id` dan `user_id` yang sedang aktif.
  - API query tidak boleh melakukan `SELECT * FROM table LIMIT 100` tanpa klausa `WHERE tenant_id = :activeTenant` atau `WHERE user_id = :sessionUser`.
- **Kriteria Verifikasi**:
  - Pengguna Tenant A tidak boleh menerima payload data yang berisi identifier atau atribut milik Tenant B.

### C. Sensitive Data & Token Exposure (OWASP A02:2021 / A04:2021)
- **Definisi**: Kebocoran rahasia kritis seperti password reset link, invitation token, API key, atau internal telemetry pada response publik atau client-facing.
- **Titik Kritis pada Repositori**:
  - `auth_email_outbox` / `devEmailOutbox`: Outbox email global tidak boleh diekspos ke antarmuka client workspace (`/app/settings`).
  - Response DTO/JSON tidak boleh menyertakan credential reset tokens, magic tokens, atau hash password.
- **Kriteria Verifikasi**:
  - Endpoint publik dan workspace settings tidak boleh mengembalikan string token autentikasi pihak lain dalam format JSON maupun HTML.

### D. Information Disclosure: Internal Ops & Infrastructure Endpoints
- **Definisi**: Antarmuka client workspace memanggil atau membeberkan fungsionalitas internal ops yang tidak relevan dengan kebutuhan bisnis tenant.
- **Titik Kritis pada Repositori**:
  - `GET /api/v1/ops/dlq`, `POST /api/v1/ops/dlq/replay`, `POST /api/v1/ops/dlq/purge`: Fitur internal Dead-Letter Queue (DLQ) hanya boleh diakses melalui portal dedicated `/ops` oleh staf internal.
- **Kriteria Verifikasi**:
  - Tidak ada pemanggilan endpoint `/api/v1/ops/*` dari client workspace reguler (`apps/web/src/routes/app/*`).

### E. Rate Limiting, Abuse & Denial of Service (DoS) (OWASP A04:2021)
- **Definisi**: Ketiadaan pembatasan frekuensi request pada endpoint sensitif (login, reset password, email invite, event ingestion).
- **Kriteria Verifikasi**:
  - Panggilan beruntun melebihi ambang batas wajar harus mengembalikan `429 Too Many Requests`.

---

## 2. Alur Pengujian & Verifikasi (Verification Pipeline)

Alur kerja keamanan (*Security Workflow*) mengintegrasikan metodologi **`cloudflare/security-audit-skill`** berbasis trust-boundary reconnaissance, coverage tracking ledger, serta cross-verification:

```
[Tahap 1: Reconnaissance & Trust Boundary Mapping]
   │  • Petakan seluruh boundary masukan eksternal (HTTP Ingestion, Better-Auth, Dashboard)
   │  • Telusuri route handler di apps/auth/src/index.ts dan apps/api (Gorilla/Fiber handlers)
   │  • Periksa klausa WHERE SQL dan middleware otentikasi/otorisasi
   ▼
[Tahap 2: Coverage-Led Hunting & Attack Class Assessment]
   │  • Telusuri attack classes: Web Protocols, Broken Access Control, IDOR, Resource Exhaustion
   │  • Lacak target audit menggunakan coverage tracking
   ▼
[Tahap 3: Disproof Loop & Validation]
   │  • Setiap potensi celah diverifikasi ulang (disproof attempt) guna mengeliminasi false positive
   │  • Jalankan regression suite: `make security` & `bun test`
   ▼
[Tahap 4: Structured Finding & Issue Reporting]
   │  • Buat format PoC terverifikasi (Affected Principal, Resource, Impact, Minimal Fix)
   │  • Dokumentasikan dan buat/update GitHub Issue resmi
```

---

## 3. Eksekusi Pengujian Keamanan & Toolkit

### A. Automated Regression Runner
Pengujian keamanan regresi terotomatisasi dapat dijalankan melalui Makefile:

```bash
# Menjalankan seluruh regression test keamanan
make security

# Alias backward compatibility
make pentest
```

Perintah di atas akan mengeksekusi test suite keamanan berbasis `bun test` untuk memverifikasi isolasi tenant, penolakan akses unprivileged, dan pencegahan kebocoran token.

### B. Cloudflare Security Audit Skill Integration
Security Agent didukung oleh specialized skill **`security-audit`** (`~/.gemini/skills/security-audit`) dari Cloudflare:
- **Coverage Ledger**: Evaluasi cakupan pengujian codebase secara granular.
- **Domain Modules**:
  - `DATA-ISOLATION-AND-LIFECYCLE.md` (Multi-tenant data leak, IDOR, session context)
  - `WEB-PROTOCOL-AND-AUTH.md` (Broken Access Control, token tampering, cookie security)
  - `RESOURCE-EXHAUSTION-AND-AVAILABILITY.md` (DoS, batch flood, unconstrained memory)
  - `VALIDATION-AND-REPORTING.md` (Validator schema `validate-findings.cjs` untuk output PoC standar)
