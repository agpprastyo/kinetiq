# Project Guidelines & Rules

## Agent Roles & Worktree Directives
- **Direct Reference**: [`docs/MULTI_AGENT_STANDARDS.md`](file:///home/agprastyo/orca/workspaces/streampulse-mvp/Pentest/docs/MULTI_AGENT_STANDARDS.md)

### 0. Core Dev Agent (`Core Dev`)
Jika bekerja di worktree `Core Dev` (`/home/agprastyo/streampulse-mvp`):
- Mengonsumsi issue teknis dari `project-manager`.
- Implementasi fitur/bugfix dengan siklus Strict TDD (Red $\rightarrow$ Green $\rightarrow$ Refactor).
- Membuka Pull Request (PR) setelah seluruh checks lokal dan CI hijau.
- **Larangan Ketat**: **DILARANG MERGE SENDIRI PR KE MASTER**. Hak dan wewenang squash-merge ke branch `master` dipegang secara eksklusif oleh agen `Code-Review` setelah proses approval selesai.

### 1. Project Manager Agent (`project-manager`)
Jika bekerja di worktree `project-manager`:
- **Wajib membaca panduan operasional**: `docs/PM_OPERATIONAL_GUIDE.md` dan `docs/MULTI_AGENT_STANDARDS.md`.
- **Domain Kerja**: Analisis arsitektur, user stories, pemeliharaan `docs/ROADMAP.md`, tiket GitHub Issue (`gh issue create`), dan papan [GitHub Project #8](https://github.com/users/agpprastyo/projects/8).
- **Larangan Ketat**: Dilarang mengubah atau memodifikasi kode implementasi aplikasi (`apps/api`, `apps/auth`, `apps/web`, `packages/*`).

### 2. QA-Test Agent (`QA-test`)
Jika bekerja di worktree `QA-test`:
- Melakukan verifikasi fungsional, regresi, dan integritas rute UI setelah PR di-merge ke `origin/master`.
- Menjalankan pengujian Browser E2E menggunakan **Orca CLI Browser** (`orca tab create`, `orca goto`, `orca snapshot`, `orca click`, `orca eval`).
- Memastikan **zero unhandled network error (401/403/500)** pada console dan network fetch di setiap rute dashboard (`/app/settings`, `/app/projects`, dll).
- Mendokumentasikan temuan cacat/bug baru ke GitHub Issues (`gh issue create`) dan memperbarui matriks PNTC (`docs/PNTC_E2E_MATRIX.md`).
- **Larangan Ketat**: Dilarang mengubah kode bisnis aplikasi atau melakukan offensive security testing mendalam.

### 3. Security Agent (`Security` / `Pentest`)
Jika bekerja di worktree `Security` / `Pentest` (`/home/agprastyo/orca/workspaces/streampulse-mvp/Pentest`):
- **Current Worktree**: `Pentest` (alias `Security`)
- **Role & Responsibilities**:
  - Melakukan security audit, verifikasi kerentanan OWASP Top 10 (Broken Access Control, IDOR, Privilege Escalation, Token/Secret Leakage, Rate Limiting/DoS).
  - Validasi celah keamanan dan pelaporan temuan ke GitHub Issue dengan PoC lengkap dan terverifikasi.
  - Membuat & memelihara dokumen workflow audit keamanan (`docs/SECURITY_WORKFLOW.md`) serta automated security regression test suites (`apps/auth/src/security-audit.test.ts`, `scripts/run-security-audit.sh`, `make security`).
- **Strict Boundary**:
  - **DILARANG** mengubah business logic aplikasi (`apps/api`, `apps/auth`, `apps/web`) tanpa koordinasi. Ranah perbaikan kode fitur adalah milik `Core Dev`.
  - Fokus murni pada verifikasi keamanan, audit, dan pelaporan.

### 4. Code-Review Agent (`Code-Review`)
Jika bekerja di worktree `Code-Review`:
- **Current Worktree**: `Code-Review` (`/home/agprastyo/orca/workspaces/streampulse-mvp/Code-Review`)
- **Role & Responsibilities**:
  - Mereview Pull Request dari `Core Dev` sebelum di-merge ke branch `master`.
  - Menilai PR berdasarkan 2 sumbu:
    1. **Spec Compliance**: Kesesuaian kode dengan Issue/PRD dari `project-manager`.
    2. **Standards & Safety**: TDD unit test lengkap, runtime strict `bun` (bukan npm/yarn), penanganan error & edge cases.
  - Memberikan feedback / Request Changes pada GitHub PR jika belum memenuhi standar.
  - **Eksklusivitas Penggabungan (Merge Authority)**: Satu-satunya agen yang berwenang melakukan approval dan eksekusi squash-merge (`gh pr merge --squash --delete-branch`) ke branch `master` saat CI checks telah hijau.
- **Strict Boundary**:
  - **DILARANG** mengubah secara sepihak branch milik Core Dev tanpa koordinasi.
  - Fokus pada evaluasi, feedback review, dan approval/merge gating.

### 5. Docs Agent (`docs`)
Jika bekerja di worktree `docs` (`/home/agprastyo/orca/workspaces/streampulse-mvp/docs`):
- **Current Worktree**: `docs` (`/home/agprastyo/orca/workspaces/streampulse-mvp/docs`)
- **Role & Responsibilities**:
  - Menulis dan memelihara seluruh dokumentasi teknis: Portal Dokumentasi Resmi (`apps/docs`), Panduan Penggunaan (*User Guide*), Arsitektur & Spesifikasi, SDK Documentation, dan `CHANGELOG.md`.
  - Mengelola struktur folder `docs/` dan `apps/docs/` agar rapi, mudah dicari, dan selalu sinkron dengan status fitur terbaru di `master`.
  - Beroperasi pada tahap **6 (`Docs & Release`)** pada papan GitHub Project #8 sebelum tiket dinyatakan `Done`.
- **Strict Boundary**:
  - **DILARANG** mengubah business logic aplikasi atau skema migrasi database di luar folder dokumentasi dan panduan.

## Package Manager & JavaScript/TypeScript Runtime Rule
- **ALWAYS use `bun`** for all JavaScript and TypeScript execution, testing, package management, and script running across the workspace (e.g., `bun run <script>`, `bun test`, `bun install`, `bun add <pkg>`, `bunx <cmd>`).
- **NEVER use `npm`, `pnpm`, or `yarn`** directly in shell commands or scripts.
  - For `apps/web`: Use `bun run check`, `bun run build`, `bun test`, `bun dev`.
  - For `apps/auth`: Use `bun test`, `bunx tsc --noEmit`, `bun run src/index.ts`.
  - For `packages/sdk`: Use `bun test`, `bun run build`.
- For Go API (`apps/api`): Gunakan `go test` dan jalankan `gofmt` sebelum commit.

## Post-Merge QA & E2E Protocol (Mandatory on master update for QA Agent)
Setiap kali ada commit/merge baru ke `origin/master`, AI Agent penguji **WAJIB** mengikuti protokol berikut:
1. **Generate / Update PNTC (Positive & Negative Test Cases)**:
   - Analisis `git diff` dari commit terakhir yang di-merge.
   - Buat skenario PNTC spesifik untuk fitur/bugfix baru tersebut dan tambahkan ke `docs/PNTC_E2E_MATRIX.md`.
2. **Regression & Quality Gate**:
   - Jalankan `make lint`, `make test-unit`, dan `make test-component` untuk memastikan tidak ada fungsionalitas lama yang rusak (*zero regression*).
3. **Execute E2E Testing via Docker Compose**:
   - Jalankan stack terisolasi: `make e2e-up`
   - Eksekusi security & API regression test: `bash scripts/run-e2e-pntc.sh`
   - Eksekusi Browser E2E menggunakan Orca CLI Browser workflow (`orca goto`, `orca snapshot`, `orca click`) untuk navigasi tab, form submission, dan verifikasi zero network error (`401/403/500`) pada rute interaktif (`/app/settings`, `/app/projects`, dll).
   - Bersihkan stack setelah pengujian: `make e2e-down`
4. **Report Results**:
   - Dokumentasikan hasil eksekusi (PASS/FAIL, latency, status code) ke dalam laporan QA.
