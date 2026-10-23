# PRD Template: Standard Feature

> **Gunakan template ini untuk:** Fitur baru pada produk yang sudah berjalan, perbaikan alur pengguna (user flow), atau kapabilitas modul baru yang membutuhkan interaksi pengguna & logic bisnis lengkap.

---

## 1. Overview & Context
- **Feature Name**: [Nama Fitur]
- **Target Release / Fase**: [Contoh: Fase 13 / Sprint 4]
- **Owner (PM)**: `project-manager`
- **Target Worktree**: `Core Dev`
- **Status**: `Backlog / Specs` -> `Todo`
- **Priority**: `P0-Blocker` / `P1-High` / `P2-Medium` / `P3-Low`

### Summary & Background
[Deskripsi ringkas masalah yang dihadapi pengguna dan konteks mengapa fitur ini dibangun.]

### Current Experience & Workaround
[Bagaimana pengguna saat ini mengatasi masalah tersebut, serta friksi yang terjadi.]

---

## 2. Target Users & Jobs to be Done
- **Primary Users**: [Contoh: Workspace Admin, Project Owner]
- **Secondary Users**: [Contoh: Read-only Member, Developer]
- **Excluded Users**: [Contoh: Unauthenticated Guests, Non-member Users]
- **User Job**: When [situasi], I want to [aksi/kemampuan], so that [hasil yang diharapkan].

---

## 3. Goals & Non-Goals
### Goals
- [Goal 1: Tujuan utama yang terukur]
- [Goal 2: Dampak fungsional yang diharapkan]

### Non-Goals (Out of Scope)
- [Non-Goal 1: Hal yang secara eksplisit TIDAK dikerjakan pada iterasi ini]
- [Non-Goal 2: Batasan yang ditunda untuk rilis berikutnya]

---

## 4. Proposed Solution & User Flow
### User Flow
1. **Langkah 1**: Pengguna mengakses ...
2. **Langkah 2**: Sistem memvalidasi ...
3. **Langkah 3**: Pengguna melakukan aksi ...
4. **Langkah 4**: Sistem merespons dengan ...

---

## 5. Functional Requirements
- **REQ-001**: [Deskripsi kebutuhan fungsional 1]
- **REQ-002**: [Deskripsi kebutuhan fungsional 2]
- **REQ-003**: [Deskripsi penanganan otorisasi & role access]
- **REQ-004**: [Deskripsi penanganan validasi input & error feedback]

---

## 6. Acceptance Criteria (Checklist)
- [ ] **Happy Path**: [Skenario positif berjalan sesuai ekspektasi]
- [ ] **Validation**: [Input tidak valid ditolak dengan pesan error yang deskriptif]
- [ ] **Security & RBAC**: [User tanpa izin mendapatkan respon 403 Forbidden]
- [ ] **Test Coverage**: [Unit test & integration test dibuat dengan assertion lengkap]

---

## 7. Edge Cases & Guardrails
- **Edge Case 1**: [Kondisi ekstrem, misal payload parsial atau timeout]
- **Edge Case 2**: [Kondisi koneksi internet putus / reconnect]
- **Guardrail**: [Larangan atau batasan teknis agar tidak merusak fungsionalitas lain]

---

## 8. Target Files & Architecture
- **API (Go)**: `apps/api/internal/...`
- **Auth (TS)**: `apps/auth/src/...`
- **Web UI (SvelteKit)**: `apps/web/src/...`
- **Shared SDK**: `packages/sdk/...`

---

## 9. Verification & Quality Gates
```bash
# Frontend checks
cd apps/web && bun run check && bun test

# API checks
cd apps/api && go test ./... -v
```
