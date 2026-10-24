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

