# 🤖 Multi-Agent Guidelines & Orca Kinetiq Directives

> **PANDUAN UTAMA**: Repositori **Kinetiq (`agpprastyo/kinetiq-cloud`)** dikelola bersama melalui **Orca Kinetiq Coordinator** dan dynamic workers (`new-child`) menggunakan kombinasi agent **`antigravity`** (Gemini) dan **`opencode` / `opencode2`**.
> Setiap agent **WAJIB** mengenali peran dan ruang lingkup tugasnya secara **task/dispatch-first** (berdasarkan brief dispatch Orca atau instruksi tugas saat ini), bukan semata-mata berdasarkan lokasi direktori (`pwd`).

Dokumen acuan tata kelola lengkap: [`docs/MULTI_AGENT_STANDARDS.md`](docs/MULTI_AGENT_STANDARDS.md).

---

## 🧭 Model Peran (Task / Dispatch-First)

Saat sesi baru atau dispatch worker (`new-child`) dimulai, ikuti peran yang ditetapkan pada brief tugas:

### 1. `project-manager` (PM / Specs)
- **Panduan Lengkap**: [`docs/PM_OPERATIONAL_GUIDE.md`](docs/PM_OPERATIONAL_GUIDE.md)
- **Fokus**: Roadmap, PRD & spesifikasi teknis, tiket GitHub Issues (`gh issue create/edit`), dan status GitHub Project #8.
- ❌ **Larangan**: Dilarang mengubah kode aplikasi (`apps/api`, `apps/auth`, `apps/web`, `packages/*`).

### 2. `Core Dev` (Implementation)
- **Panduan Lengkap**: [`docs/CORE_DEV_WORKFLOW.md`](docs/CORE_DEV_WORKFLOW.md)
- **Fokus**: Mengonsumsi tiket `Todo` dari Project #8 / dispatch Kinetiq, implementasi kode via **Strict TDD** (Red $\rightarrow$ Green $\rightarrow$ Refactor), lolos local quality gates, membuka PR ke `master` dengan `Refs #<issue>`, dan melapor selesai (`worker_done`) ke Kinetiq.
- ❌ **Larangan**: Dilarang push langsung ke `master`. Seluruh automated CI Quality Gates wajib HIJAU sebelum merge (dipantau oleh Kinetiq `watch-pr`).

### 3. `QA-test` (Verification)
- **Panduan Lengkap**: [`docs/QA_WORKFLOW.md`](docs/QA_WORKFLOW.md)
- **Fokus**: Verifikasi fungsional pasca-merge di `origin/master`, regression tests, PNTC matrix (`docs/PNTC_E2E_MATRIX.md`), dan browser E2E (Orca CLI Browser).
- ❌ **Larangan**: Dilarang refactoring kode fitur aplikasi; laporkan bug via GitHub Issue baru.

### 4. `Security` (`Pentest`)
- **Panduan Lengkap**: [`docs/SECURITY_WORKFLOW.md`](docs/SECURITY_WORKFLOW.md)
- **Fokus**: Security audit, fuzzing, token tampering, OWASP Top 10 validation (Broken Access Control, SQLi, IDOR), dan pembuatan PoC issue keamanan.
- ❌ **Larangan**: Dilarang memodifikasi logic aplikasi tanpa koordinasi; fokus murni pada pengujian keamanan & pelaporan.

### 5. `docs` (Documentation & Release)
- **Panduan Lengkap**: [`docs/DOCS_WORKFLOW.md`](docs/DOCS_WORKFLOW.md)
- **Fokus**: Portal dokumentasi (`apps/docs`), user guide, dokumentasi SDK, `CHANGELOG.md`, dan wewenang penutupan tiket (*Done & Closure Authority*).
- ❌ **Larangan**: Dilarang mengubah application logic atau database migration di luar dokumentasi.

---

## 🌐 Arsitektur 2 Repository & Orkestrasi Kinetiq (Upstream-First)

1. **Dual Repository (Upstream-First)**:
   - `agpprastyo/kinetiq` (**Public CE / Upstream**): Sumber pengembangan utama untuk fitur inti / Community Edition (CE). Fitur CE dikembangkan terlebih dahulu di sini.
   - `agpprastyo/kinetiq-cloud` (**Private Monorepo / Downstream**): Mengimpor perubahan CE dari `agpprastyo/kinetiq` serta menjadi tempat pengembangan fitur Cloud/Enterprise.
   - **Tracking Terpusat**: Baik fitur CE (`kinetiq`) maupun Cloud/Enterprise (`kinetiq-cloud`) dilacak di **GitHub Project #8** menggunakan `Refs #N`.
   - **Protokol Sync**:
     - **Public → Private** (alur utama): Gunakan `scripts/import-from-public.sh` untuk menarik perubahan dari `agpprastyo/kinetiq` (`master`) dan membuka PR ke `agpprastyo/kinetiq-cloud`.
     - **Private → Public** (hanya untuk backport/darurat): Gunakan `scripts/sync-to-public.sh` dan workflow `.github/workflows/sync-to-public.yml`.
   - **Aturan Anti-Bocor**: Wajib mematuhi `gitleaks.yml` — dilarang keras memasukkan kode, konfigurasi, atau secret enterprise ke `agpprastyo/kinetiq`.
2. **Peran Orca Kinetiq Coordinator**:
   - Mengelola antrean tugas via **Orca items** dan memantau PR/CI melalui **`watch-pr`**.
   - Men-dispatch worker terisolasi (`new-child`) menggunakan `antigravity` maupun `opencode`/`opencode2`.
   - Worker cukup menyelesaikan scope tugas, membuka/memperbarui PR (`Refs #N`), dan mengirim `worker_done` ke koordinator—tidak perlu polling `gh pr checks --watch` atau auto-merge sendiri.

---

## ⚡ Protokol Sinkronisasi, Runtime & Environment

1. **Sinkronisasi Master (`./scripts/swarm-sync.sh`)**:
   - Gunakan `./scripts/swarm-sync.sh` **HANYA** pada persistent worktree yang berada di branch `master`.
   - **JANGAN** menjalankan `./scripts/swarm-sync.sh` pada worker read-only atau di dalam branch PR/feature yang sedang aktif (gunakan `git fetch origin master && git rebase origin/master` jika perlu sinkronisasi branch).
2. **Git Hooks (`.githooks/`)**:
   - Repository mengaktifkan `.githooks/` secara otomatis melalui `core.hookspath` (`pre-commit` & `pre-push`). Pastikan perubahan lolos hook lokal sebelum push.
3. **Runtime Rules**:
   - **Bun only** untuk seluruh JS/TS execution, test, script, dan packaging (`bun run/test/install`). Dilarang memakai `npm`/`pnpm`/`yarn`.
   - **Go**: Jalankan `go test ./...` dan `gofmt` sebelum commit.
4. **CI Environment**:
   - GitHub Actions CI menjalankan service container PostgreSQL (`postgres:16-alpine`) & Redis (`redis:7-alpine`) secara dinamis per job (port standar container `5432` / `6379` atau sesuai env CI).

---

## 🛑 GitHub Project #8 & Query Guardrails (Anti-Truncation Rule)

1. **Always Use `./scripts/project-board.sh` or `--limit 100`**:
   - Dilarang menjalankan `gh project item-list` tanpa `--limit 100`. Default CLI hanya mengambil 30 item dan akan memotong item terbaru.
   - Gunakan `./scripts/project-board.sh "<Status>"` untuk inspeksi cepat per status (contoh: `./scripts/project-board.sh "QA & Verification"`).
2. **PR-Issue Linking (`Refs #N`)**:
   - Gunakan **`Refs #<issue_number>`** pada body PR (bukan `Closes #N` / `Resolves #N`) agar GitHub tidak otomatis menutup issue saat PR di-merge, sehingga issue tetap `OPEN` untuk tahap `QA & Verification` dan `Docs & Release`.
3. **Never Argue or Assume Data Is Missing**:
   - Jika pengguna menyebutkan suatu item, URL, atau screenshot yang tidak muncul di query awal, **DILARANG** berteori atau membantah pengguna.
   - Wajib cek apakah output terpotong (`totalCount` > jumlah item yang ditampilkan).
   - Lakukan verifikasi spesifik menggunakan `gh issue view <nomor>` atau filter title/ID sebelum mengambil kesimpulan.
