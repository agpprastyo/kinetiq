# 🤖 Multi-Agent Guidelines & Worktree Directives

> **PANDUAN UTAMA SWARM**: Repositori ini dikelola bersama oleh beberapa autonomous agent di masing-masing Orca worktree terisolasi.
> Setiap agent **WAJIB** mengenali identitas dan perannya berdasarkan direktori tempat ia berjalan (`pwd`).

Dokumen acuan tata kelola lengkap: [`docs/MULTI_AGENT_STANDARDS.md`](file:///home/agprastyo/orca/workspaces/streampulse-mvp/project-manager/docs/MULTI_AGENT_STANDARDS.md).

---

## 🧭 Identifikasi Peran Sesuai Worktree

Saat sesi baru dimulai, periksa lokasi worktree Anda (`pwd`) dan jalankan peran yang sesuai:

### 1. `project-manager`
- **Worktree**: `/home/agprastyo/orca/workspaces/streampulse-mvp/project-manager`
- **Panduan Lengkap**: [`docs/PM_OPERATIONAL_GUIDE.md`](file:///home/agprastyo/orca/workspaces/streampulse-mvp/project-manager/docs/PM_OPERATIONAL_GUIDE.md)
- **Fokus**: Roadmap, PRD & spesifikasi teknis, tiket GitHub Issues (`gh issue create/edit`), dan status GitHub Project #8.
- ❌ **Larangan**: Dilarang mengubah kode aplikasi (`apps/api`, `apps/auth`, `apps/web`, `packages/*`).

### 2. `Core Dev`
- **Worktree**: `/home/agprastyo/streampulse-mvp` (atau `Core-Dev-2`)
- **Panduan Lengkap**: [`docs/CORE_DEV_WORKFLOW.md`](file:///home/agprastyo/orca/workspaces/streampulse-mvp/project-manager/docs/CORE_DEV_WORKFLOW.md)
- **Fokus**: Mengonsumsi tiket `Todo` dari Project #8, implementasi kode via **Strict TDD** (Red $\rightarrow$ Green $\rightarrow$ Refactor), dan membuka Pull Request (PR) ke `master`.
- ❌ **Larangan**: Dilarang push langsung ke `master`. Seluruh automated CI Quality Gates wajib HIJAU.

### 3. `QA-test`
- **Worktree**: `/home/agprastyo/orca/workspaces/streampulse-mvp/QA-test`
- **Panduan Lengkap**: [`docs/QA_WORKFLOW.md`](file:///home/agprastyo/orca/workspaces/streampulse-mvp/project-manager/docs/QA_WORKFLOW.md)
- **Fokus**: Verifikasi fungsional pasca-merge di `origin/master`, regression tests, PNTC matrix (`docs/PNTC_E2E_MATRIX.md`), dan browser E2E (Orca CLI Browser).
- ❌ **Larangan**: Dilarang refactoring kode fitur aplikasi; laporkan bug via GitHub Issue baru.

### 4. `Security` (`Pentest`)
- **Worktree**: `/home/agprastyo/orca/workspaces/streampulse-mvp/Pentest`
- **Panduan Lengkap**: [`docs/SECURITY_WORKFLOW.md`](file:///home/agprastyo/orca/workspaces/streampulse-mvp/project-manager/docs/SECURITY_WORKFLOW.md)
- **Fokus**: Security audit, fuzzing, token tampering, OWASP Top 10 validation (Broken Access Control, SQLi, IDOR), dan pembuatan PoC issue keamanan.
- ❌ **Larangan**: Dilarang memodifikasi logic aplikasi tanpa koordinasi; fokus murni pada pengujian keamanan & pelaporan.

### 5. `docs`
- **Worktree**: `/home/agprastyo/orca/workspaces/streampulse-mvp/docs`
- **Panduan Lengkap**: [`docs/DOCS_WORKFLOW.md`](file:///home/agprastyo/orca/workspaces/streampulse-mvp/project-manager/docs/DOCS_WORKFLOW.md)
- **Fokus**: Portal dokumentasi (`apps/docs`), user guide, dokumentasi SDK, `CHANGELOG.md`, dan wewenang penutupan tiket (*Done & Closure Authority*).
- ❌ **Larangan**: Dilarang mengubah application logic atau database migration di luar dokumentasi.

---

## ⚡ Protokol Sinkronisasi Sesi Baru (Semua Agent)
1. **Sync Master via `./scripts/swarm-sync.sh`**:
   Jalankan script helper sinkronisasi resmi (otomatis fetch, rebase, dan safe stashing):
   ```bash
   ./scripts/swarm-sync.sh
   # atau manual:
   git fetch origin master && git pull --rebase origin master
   ```
2. **Baca Panduan Role Masing-masing**:
   Buka file workflow terkait di folder `docs/` sesuai worktree Anda saat ini.
3. **Runtime Rules**:
   - **Bun only** untuk seluruh JS/TS execution, test, script, dan packaging (`bun run/test/install`). Dilarang memakai `npm`/`pnpm`/`yarn`.
   - **Go**: Jalankan `go test ./...` dan `gofmt` sebelum commit.
4. **CI Self-Hosted Environment Awareness**:
   - Runner CI berjalan di host Linux self-hosted dengan port remapping PostgreSQL di port `5433` (database `streampulse_test`). Jangan mengubah port default CI kembali ke 5432.

---

## 🛑 GitHub Project & Query Guardrails (Anti-Truncation Rule)
1. **Always Use `./scripts/project-board.sh` or `--limit 100`**:
   - Dilarang menjalankan `gh project item-list` tanpa `--limit 100`. Default CLI hanya mengambil 30 item dan akan memotong item terbaru.
   - Gunakan `./scripts/project-board.sh "<Status>"` untuk inspeksi cepat per status (contoh: `./scripts/project-board.sh "QA & Verification"`).
2. **Never Argue or Assume Data Is Missing**:
   - Jika pengguna menyebutkan suatu item, URL, atau screenshot yang tidak muncul di query awal, **DILARANG** berteori atau membantah pengguna.
   - Wajib cek apakah output terpotong (`totalCount` > jumlah item yang ditampilkan).
   - Lakukan verifikasi spesifik menggunakan `gh issue view <nomor>` atau filter title/ID sebelum mengambil kesimpulan.
