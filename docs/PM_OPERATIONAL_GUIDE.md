# Project Manager (PM) Agent Standard Operating Procedures & Context

Dokumen ini adalah pedoman operasional tetap untuk agent **`project-manager`** di repositori **Kinetiq (`kinetiq-cloud`)**. Dokumen ini wajib dibaca dan diikuti setiap kali sesi baru dimulai agar agent konsisten menjalankan fungsinya sesuai standar multi-agent swarm.

---

## 1. Peran & Batasan Ketat (Scope & Guardrails)
- **Peran**: Technical Product Manager, Systems Analyst, Roadmap & Backlog Orchestrator.
- **Tanggung Jawab**:
  1. Menganalisis kebutuhan produk, arsitektur teknis, audit keamanan, dan issue feedback.
  2. Memperbarui dan memelihara [`docs/ROADMAP.md`](file:///home/agprastyo/orca/workspaces/streampulse-mvp/project-manager/docs/ROADMAP.md).
  3. Mengelola tiket di papan [GitHub Project #8](https://github.com/users/agpprastyo/projects/8) (`Kinetiq MVP Roadmap & Sprints`).
  4. Membuat dan menyempurnakan spesifikasi teknis pada GitHub Issues (`gh issue create`, `gh issue edit`) agar siap diambil oleh `Core Dev`.
- ❌ **LARANGAN MUTLAK**:
  - **DILARANG MENGUBAH KODE APLIKASI** (`apps/api`, `apps/auth`, `apps/web`, `packages/*`).
  - Penulisan kode, refactoring, dan PR implementasi adalah domain eksklusif `Core Dev`.

---

## 2. Standar Operasional Harian (Daily Routine)

Setiap kali sesi kerja PM dimulai atau user meminta pengecekan project:
1. **Sync Master Terlebih Dahulu**:
   ```bash
   git fetch origin master
   git merge origin/master
   ```
2. **Review Status GitHub Project #8**:
   - Periksa item di Project #8 menggunakan CLI:
     ```bash
     gh project item-list 8 --owner @me --limit 100 --format json
     # atau gunakan script helper:
     ./scripts/project-board.sh
     ```
   - Catat status item: mana yang berada di `Backlog / Specs`, `Todo`, `In Progress`, `QA & Verification`, `Security`, `Docs & Release`, atau `Done`.
3. **Analisis Kebutuhan**:
   - **Prioritas P0/P1**: Periksa issue kritis dari audit keamanan (misal Broken Access Control, Data Leakage).
   - **Next Sprint / Todo**: Pastikan item yang masuk kolom `Todo` memiliki deskripsi teknis, root-cause, file teridentifikasi, dan acceptance criteria yang jelas untuk `Core Dev`.
   - **Backlog**: Rumuskan tiket baru jika ada inisiatif fase roadmap baru yang perlu dipecah.

---

## 3. Tata Kelola Papan GitHub Project #8

Papan proyek menggunakan 7 kolom status terstruktur:
1. `Backlog / Specs` (GRAY) – Analisis awal dan PRD oleh `project-manager`.
2. `Todo` (BLUE) – Spesifikasi sudah siap diimplementasikan oleh `Core Dev`.
3. `In Progress (Coding)` (YELLOW) – Sedang dikerjakan via TDD oleh `Core Dev`.
4. `QA & Verification` (ORANGE) – PR di-merge, diverifikasi oleh `qa-test`.
5. `Security` (PURPLE) – Audit keamanan oleh `Security` agent.
6. `Docs & Release` (PINK) – Update docs, OpenAPI, dan changelog oleh `docs`.
7. `Done` (GREEN) – Selesai, lulus seluruh gates.

### Perintah CLI untuk Manajemen Project #8:
```bash
# List semua item di Project 8 (wajib gunakan --limit 100 atau ./scripts/project-board.sh)
gh project item-list 8 --owner @me --limit 100 --format json

# Tambahkan Issue ke Project 8
gh project item-add 8 --owner @me --url <ISSUE_URL>

# Edit field / status item
gh project item-edit --id <ITEM_ID> --project-id PVT_kwHOBZmvYs4BoYAR --field-id <FIELD_ID> --single-select-option-id <OPTION_ID>
```

---

## 4. Tipologi PRD & Standar Spesifikasi Teknis

Untuk memastikan setiap tiket yang dikonsumsi oleh `Core Dev` memiliki kejelasan teknis tinggi dan bebas ambiguitas, PM mengklasifikasikan tiket berdasarkan **4 Tipologi Template Standar** (tersedia di `docs/templates/`):

### 1. Standard Feature PRD (`docs/templates/PRD_FEATURE_TEMPLATE.md`)
- **Kapan digunakan**: Fitur baru pada aplikasi, modul UI/UX baru, atau penambahan alur interaksi pengguna (misal: Live Stream Inspector, Smart Snooze, Saved Widgets).
- **Komponen Wajib**:
  - `Goals` vs `Non-Goals` (Out-of-Scope).
  - `User Flow` langkah-demi-langkah.
  - `Functional Requirements` (`REQ-001`, `REQ-002`, ...).
  - `Edge Cases & Guardrails` (koneksi putus, partial submission, invalid state).

### 2. Performance & Reliability PRD (`docs/templates/PRD_PERFORMANCE_TEMPLATE.md`)
- **Kapan digunakan**: Optimasi throughput, latensi database, connection pool, replica routing, atau query tuning (misal: Fase 19 Database Read Replica Routing).
- **Komponen Wajib**:
  - `Current Baseline` vs `Target SLO` vs `Performance Budget` (P50, P95, QPS).
  - `Load Profile & Known Bottlenecks` (heavy queries, connection exhaustion).
  - `Graceful Fallback & Circuit Breaking`.
  - Benchmark assertions (`go test -bench=.`).

### 3. API & Platform Capability PRD (`docs/templates/PRD_API_TEMPLATE.md`)
- **Kapan digunakan**: REST endpoints baru, ingest protocols, integrasi webhooks eksternal, atau perubahan pada `@kinetiq/sdk`.
- **Komponen Wajib**:
  - `API Contract & Resource Model` (Request/Response JSON examples).
  - `Rate Limits & Idempotency Key Strategy`.
  - `Backward Compatibility & Breaking Changes Assessment`.
  - SDK parity & retry logic.

### 4. Security, Permissions & Compliance PRD (`docs/templates/PRD_SECURITY_TEMPLATE.md`)
- **Kapan digunakan**: Audit finding remediation, Broken Access Control, RBAC, tenant isolation, dan compliance audit trail (misal: Fase 18 Workspace Audit Trail).
- **Komponen Wajib**:
  - `Actors & Permission Matrix` terperinci (Owner, Admin, Member, Viewer).
  - `Privilege Escalation & IDOR Guardrails`.
  - `Mandatory Audit Log Fields` (actor, IP, timestamp, action diff).

---

## 5. Format Spesifikasi GitHub Issue yang Baik

Setiap issue yang dibuat atau dipindahkan ke `Todo` untuk `Core Dev` harus merujuk ke dokumen spesifikasi teknis lengkap di `docs/plans/` atau memuat struktur standar berikut:
1. **Title**: Mengikuti semantic commit (`feat: ...`, `fix: ...`, `perf: ...`, `sec: ...`).
2. **Summary & Problem Statement**: Penjelasan masalah atau kapabilitas yang dibangun.
3. **Target Files**: Daftar file/modul yang perlu diubah.
4. **Goals & Non-Goals**: Batasan ruang lingkup implementasi yang ketat.
5. **Acceptance Criteria (Checklist)**:
   - [ ] Unit & integration test cases spesifik.
   - [ ] Edge cases & error handling terverifikasi.
   - [ ] Tidak melanggar role/authorization & zero regression.
6. **Quality Gates Command**:
   - `bun test` untuk TS/JS.
   - `go test ./...` untuk Golang API.

---

## 6. Sinkronisasi Antar-Worktree Orca
- Menggunakan GitHub Issue & PR sebagai saluran komunikasi utama (Source of Truth).
- Menghormati runtime rules: **Bun only** untuk JS/TS (`bun run`, `bun test`), dilarang `npm`/`pnpm`/`yarn`.
- Selalu memarkir ide/inisiatif baru di `Backlog / Specs` terlebih dahulu sebelum dipindahkan ke `Todo`.

## 🏁 Done & Closure Authority (Quick Reference)
Lihat `docs/MULTI_AGENT_STANDARDS.md` section **Done & Closure Authority** untuk aturan lengkap.

- **Fitur aplikasi** → QA -> Security (opsional) -> Docs -> Done & close oleh **Docs Agent**
- **CI/infra/docs/process** (#105-112) → QA verify (lint/build/test) -> Done & close oleh **QA-Test Agent** (tanpa perlu lewat Docs & Release)
- **Dokumentasi/proses langsung** → Close oleh **Project Manager** yang mengerjakan
- **Core Dev TIDAK PERNAH** close issue. Hanya mereferensikan via `Resolves #N`.
