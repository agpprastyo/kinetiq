# PRD Template: Security, Permissions & Compliance

> **Gunakan template ini untuk:** Perubahan hak akses (RBAC), pencegahan kerentanan (Broken Access Control, IDOR), audit logging compliance, token lifecycle, dan hardening autentikasi.

---

## 1. Overview & Context
- **Security Initiative**: [Nama Inisiatif Keamanan / Kepatuhan]
- **Target Release / Fase**: [Contoh: Fase 18 Enterprise Compliance]
- **Owner (PM)**: `project-manager`
- **Target Worktree**: `Core Dev`
- **Audit Verification**: `Security` / `QA-test`
- **Priority**: `P0-Blocker` / `P1-High`

### Problem & Threat Vector
[Deskripsi risiko keamanan, temuan audit keamanan, potensi privilege escalation, atau kepatuhan compliance yang harus dipenuhi.]

---

## 2. Actors, Resources & Permission Matrix
### Actors & Roles
- `platform_admin`: Superadmin platform Kinetiq.
- `workspace_owner`: Pemilik akun workspace.
- `workspace_admin`: Pengelola project & member dalam workspace.
- `workspace_member`: Pengguna biasa dengan akses read/write terbatas.
- `workspace_viewer`: Pengguna hanya-baca.

### Permission Matrix
| Operasi / Endpoint | Owner | Admin | Member | Viewer | Anonymous |
|---|:---:|:---:|:---:|:---:|:---:|
| Create / Delete Project | ✅ | ✅ | ❌ | ❌ | ❌ |
| Generate / Revoke API Keys | ✅ | ✅ | ❌ | ❌ | ❌ |
| View Audit Logs | ✅ | ✅ | ❌ | ❌ | ❌ |
| View Analytics Data | ✅ | ✅ | ✅ | ✅ | ❌ |
| Modify Workspace Billing | ✅ | ❌ | ❌ | ❌ | ❌ |

---

## 3. Sensitive Operations & Privilege Escalation Guardrails
- **Actor Impersonation & Delegation**: [Batas aman impersonation, audit justification wajib]
- **IDOR Safeguards**: [Validasi eksplisit bahwa `resource.workspace_id == session.active_workspace_id`]
- **Input Sanitization**: [Pencegahan injection pada query filter atau metadata JSON]

---

## 4. Audit Trail & Compliance Requirements
- **Mandatory Audit Fields**:
  - `actor_id` (User ID yang mengeksekusi)
  - `actor_email` & `ip_address` & `user_agent`
  - `action` (contoh: `api_key.created`, `member.removed`)
  - `target_resource_id`
  - `timestamp` (UTC ISO-8601)
  - `metadata` (Diff payload sebelum vs sesudah perubahan)
- **Retention & Immutability**: [Tabel audit bersifat append-only, dilarang ada hard-delete tanpa izin compliance]

---

## 5. Acceptance Criteria (Checklist)
- [ ] **Strict Authorization**: Aktor di bawah privilege minimal mendapatkan `403 Forbidden`.
- [ ] **Audit Completeness**: Setiap mutasi sensitif memicu pencatatan audit trail yang lengkap.
- [ ] **No Secret Leak**: Response API tidak pernah mengembalikan raw API key hash, password, atau session signature.
- [ ] **Security Test Suite**: Ditambahkan skenario verifikasi keamanan di `apps/auth/src/security-audit.test.ts` atau Go test.

---

## 6. Verification Commands
```bash
# Security & Auth test suite
cd apps/auth && bun test src/security-audit.test.ts

# Integration tests
cd apps/api && go test -v ./tests
```
