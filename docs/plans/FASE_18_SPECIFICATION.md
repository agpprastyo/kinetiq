# Technical Specification: Fase 18 — Enterprise Compliance: Workspace Audit Trail & Activity Logs

## 1. Executive Summary & Objective

Saat ini, Kinetiq hanya memiliki tabel audit log internal untuk staf superadmin platform (`platform_audit_logs` di portal `/ops`). Namun, bagi organisasi tenant di level workspace (khususnya paket Pro & Enterprise), belum tersedia pencatatan audit trail yang dapat diakses oleh **Workspace Owner** dan **Workspace Admin** (`/app/settings`).

Hal ini penting untuk kepatuhan (compliance), keamanan, dan akuntabilitas tim:
1. **Pencegahan Unauthorized Actions**: Mengetahui siapa yang mengundang anggota baru, mencabut API key, mengubah webhook URL alert, atau mengedit retention policy.
2. **Keamanan Akun & Forensik**: Melacak IP address dan user agent saat terjadi tindakan administratif penting di workspace.
3. **Penyaringan Terstruktur**: Memberikan kemampuan filter berdasarkan aktor, jenis aksi, rentang tanggal, dan resource target.

---

## 2. Analisis Arsitektur & Perubahan Teknis (To-Be Architecture)

### Komponen 1: Database Schema Migration (`migrations/app/`)
- Buat tabel baru khusus untuk tenant workspace audit log:
  ```sql
  -- Migration: 000020_create_workspace_audit_logs.up.sql
  CREATE TABLE IF NOT EXISTS workspace_audit_logs (
      id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
      workspace_id TEXT NOT NULL, -- references organization id
      project_id UUID NULL REFERENCES projects(id) ON DELETE SET NULL,
      actor_id TEXT NOT NULL,
      actor_name TEXT,
      actor_email TEXT,
      action TEXT NOT NULL, -- e.g., 'api_key.create', 'api_key.revoke', 'member.invite', 'member.remove', 'member.role_update', 'project.create', 'project.delete', 'storage_sync.update'
      target_type TEXT NOT NULL, -- 'api_key', 'member', 'project', 'alert_rule', 'storage_sync', 'billing'
      target_id TEXT NOT NULL,
      metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
      ip_address TEXT,
      user_agent TEXT,
      created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
  );

  CREATE INDEX IF NOT EXISTS idx_workspace_audit_logs_workspace_created
  ON workspace_audit_logs (workspace_id, created_at DESC);

  CREATE INDEX IF NOT EXISTS idx_workspace_audit_logs_project_created
  ON workspace_audit_logs (project_id, created_at DESC)
  WHERE project_id IS NOT NULL;
  ```

---

### Komponen 2: Backend Audit Logging Interceptor & Service (`apps/auth` & `apps/api`)
- **Audit Helper Module**:
  - Fungsi terpusat: `RecordAuditLog(ctx, WorkspaceAuditLogPayload)`.
  - Terintegrasi secara transparan ke endpoint-endpoint sensitif:
    1. **Project & API Keys**:
       - `POST /api/v1/projects` $\rightarrow$ action: `project.create`
       - `DELETE /api/v1/projects/:id` $\rightarrow$ action: `project.delete`
       - `POST /api/v1/projects/:id/keys` $\rightarrow$ action: `api_key.create`
       - `DELETE /api/v1/projects/:id/keys/:keyId` $\rightarrow$ action: `api_key.revoke`
    2. **Team & Members** (`apps/auth`):
       - `POST /api/workspace/invitations` $\rightarrow$ action: `member.invite`
       - `PATCH /api/workspace/members/:id` $\rightarrow$ action: `member.role_update`
       - `DELETE /api/workspace/members/:id` $\rightarrow$ action: `member.remove`
    3. **Alerting & Storage Sync**:
       - `POST/PUT /api/v1/projects/:id/alerts/rules` $\rightarrow$ action: `alert_rule.update`
       - `PUT /api/v1/projects/:id/storage-sync` $\rightarrow$ action: `storage_sync.update`

- **Endpoints REST API Query Audit Log**:
  - `GET /api/v1/workspace/audit-logs` (atau di bawah router auth/api)
    - Query params: `page`, `limit` (default 50), `action` (filter opsional), `target_type` (filter opsional), `search` (actor email).
    - Guard: Memerlukan role `owner` atau `admin` pada workspace aktif (viewer dilarang atau hanya read-only).

---

### Komponen 3: Frontend Audit Trail Log Viewer UI (`apps/web`)
- **Lokasi**: [`apps/web/src/routes/app/settings/+page.svelte`](file:///home/agprastyo/orca/workspaces/streampulse-mvp/project-manager/apps/web/src/routes/app/settings/+page.svelte) (Tab baru: **"Audit Logs"**)
- **Tampilan UI**:
  - Tabel log interaktif:
    - **Timestamp**: Waktu kejadian (format lokal dan relative time).
    - **Actor**: Avatar inisial, Nama, dan Email.
    - **Action**: Badge semantic (misal: `api_key.revoke` dengan badge merah, `member.invite` badge hijau, dll).
    - **Target & Resource**: Nama project atau target ID.
    - **Client Context**: IP address dan browser form-factor.
    - **Details**: Tombol untuk membuka popover/drawer payload JSON perubahan (*Before / After diff metadata*).
  - Search & Filter bar: Filter berdasarkan jenis aksi (API Keys, Members, Projects, Billing).

---

## 3. Acceptance Criteria & Quality Gates

### Backend (`apps/api` & `apps/auth`):
- [ ] File migrasi database `000020_create_workspace_audit_logs.up.sql` dan `.down.sql` dibuat dengan benar.
- [ ] Unit & Seam test `TestWorkspaceAudit_RecordAndQuery`:
  - Aksi pembuatan dan pencabutan API key otomatis menghasilkan entri audit log yang terhubung ke `workspace_id`.
  - Perubahan role member mencatat actor dan detail role lama vs role baru di `metadata`.
- [ ] Broken Access Control Guard:
  - User dari workspace lain tidak dapat membaca audit log milik workspace target.
- [ ] Seluruh unit test Golang dan Bun test lulus: `go test ./...` dan `bun test`.

### Frontend (`apps/web`):
- [ ] Tab "Audit Logs" tersedia di halaman Settings workspace.
- [ ] Paginasi, filter jenis aksi, dan inspeksi detail metadata berjalan mulus.
- [ ] Validasi build dan type check lulus: `bun run check && bun run build`.
