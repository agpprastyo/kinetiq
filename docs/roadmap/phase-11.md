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

