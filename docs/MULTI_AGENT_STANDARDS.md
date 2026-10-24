# Standar Operasional & Tata Kelola Multi-Agent Swarm (Orca Worktrees)

Dokumen ini adalah **kontrak standar (Source of Truth)** untuk koordinasi seluruh autonomous agent yang bekerja di worktree Orca pada repositori **Tilik (`streampulse-mvp`)**.

Setiap agent **WAJIB** membaca dan mematuhi batasan tanggung jawab, alur kerja (workflow), serta protokol sinkronisasi di bawah ini sebelum mengeksekusi tugas apa pun.

---

## 🎯 Peta Peran & Tanggung Jawab Worktree

| Worktree / Agent | Lokasi Direktori | Tanggung Jawab Utama | Larangan / Batasan |
| :--- | :--- | :--- | :--- |
| **1. `project-manager`** | `.../workspaces/streampulse-mvp/project-manager` | • Analisis produk, user story & arsitektur teknis.<br>• Pembaruan `docs/ROADMAP.md` & pembuatan GitHub Issues (`gh issue create`).<br>• Manajemen papan [GitHub Project #8](https://github.com/users/agpprastyo/projects/8). | ❌ **DILARANG** mengubah kode aplikasi (`apps/api`, `apps/auth`, `apps/web`). |
| **2. `Core Dev (Coding)`** | `/home/agprastyo/streampulse-mvp` | • Mengonsumsi spesifikasi/analisis dari `project-manager`.<br>• Implementasi kode via **Strict TDD** (Red $\rightarrow$ Green $\rightarrow$ Refactor).<br>• Menjalankan pre-commit/pre-push quality gates dan membuka Pull Request (PR). | ❌ **DILARANG** langsung commit/push atau merge sendiri ke branch `master`. Wajib melewati approval dari `Code-Review`. |
| **3. `Code-Review`** | `.../workspaces/streampulse-mvp/Code-Review` | • Review PR dari `Core Dev` (verifikasi kepatuhan spesifikasi, kelengkapan unit test, dan standar runtime `bun`).<br>• Request changes jika ada cacat/pelanggaran, atau Approve & Squash-Merge ke `master`. | ❌ **DILARANG** mengubah branch fitur milik Core Dev secara langsung tanpa koordinasi. Fokus pada review, feedback, dan merge gating. |
| **4. `qa-test`** | `.../workspaces/streampulse-mvp/QA-test` | • Verifikasi hasil merge di branch `master`.<br>• E2E smoke tests, regression tests (`make test-coverage`, `bun test`), pengujian responsivitas UI & status HTTP. | ❌ **DILARANG** melakukan refactoring kode fitur; jika menemukan bug, buat Issue atau laporkan ke Core Dev. |
| **5. `Security` (`pentest`)** | `.../workspaces/streampulse-mvp/Pentest` | • Security audit, fuzzing, token tampering, OWASP Top 10 validation (Broken Access Control, SQLi, IDOR).<br>• Pembuatan Issue keamanan di GitHub dengan PoC detail (seperti Issue #45). | ❌ **DILARANG** mengubah business logic tanpa koordinasi; fokus murni pada offensive testing & reporting. |
| **6. `docs`** | `.../workspaces/streampulse-mvp/docs` | • Menulis dan memperbarui dokumentasi teknis (`README.md`, OpenAPI Swagger, SDK docs, API guides).<br>• Pembaruan CHANGELOG pasca-merge fitur. | ❌ **DILARANG** mengubah logic atau schema migrasi di luar folder dokumentasi. |

---

## 📊 Standar Status Papan [GitHub Project #8](https://github.com/users/agpprastyo/projects/8)

Setiap tiket pekerjaan di GitHub Project diklasifikasikan ke dalam 7 kolom status terstruktur:

1. **`Backlog / Specs` (GRAY)**:
   - Dikelola oleh `project-manager`. Berisi ide fitur, dokumen PRD, atau arsitektur awal yang masih dianalisis.
1a. **`Spec Review` (GRAY-BLUE)** *(Spec Review Gate)*:
   - Spesifikasi wajib direview oleh `Code-Review` / `docs` sebelum masuk Todo.
   - Dokumen PRD/spec harus lulus review sebelum implementasi dimulai.
2. **`Todo` (BLUE)**:
   - Tiket spesifikasi teknis sudah matang dan siap diambil oleh agent pengembang (`Core Dev`).
3. **`In Progress (Coding)` (YELLOW)**:
   - Sedang aktif dikerjakan di worktree `Core Dev` melalui branch terisolasi (`feat/*` atau `fix/*`) dengan siklus TDD.
4. **`QA & Verification` (ORANGE)**:
   - PR telah di-merge ke `master`. Worktree `qa-test` melakukan pull dan memverifikasi integritas fungsi secara menyeluruh.
5. **`Security` (PURPLE)**:
   - Pengujian keamanan intensif oleh worktree `Security` / `pentest` terhadap endpoint, otorisasi, dan validasi input.
6. **`Docs & Release` (PINK)**:
   - Pembaruan dokumentasi Swagger, panduan integrasi SDK, dan rilis catatan versi oleh worktree `docs`.
7. **`Done` (GREEN)**:
   - Seluruh kriteria penerimaan, testing, security, dan dokumentasi telah lengkap dan terverifikasi di branch `master`.

---

## 🔄 Alur Kerja Siklus (End-to-End Pipeline)

```
[1. project-manager]
       │
       ▼ Buat Issue spesifikasi teknis di GitHub (Status: Backlog -> Todo)
[2. Core Dev]
       │
       ▼ Ambil issue -> Branching -> Strict TDD -> Buka Pull Request (PR)
       │ (Status: In Progress (Coding))
       ▼
[3. Code-Review]
       │
       ├── Request Changes (Core Dev memperbaiki kode/test)
       └── Approve & Squash Merge ke master (Checks passed)
       ▼
[4. QA-Test] & [5. Security]
       │
       ▼ git pull origin master -> Jalankan verifikasi fungsional & security audit
       │ (Status: QA & Verification / Security)
       │ (Jika lolos)
       ▼
[6. Docs]
       │
       ▼ Update dokumentasi resmi, Swagger, dan rilis changelog (Status: Docs & Release -> Done)
```

---

## 📋 Protokol Interaksi Antar-Agent

1. **GitHub Issues & PR Sebagai Media Komunikasi Resmi**:
   - Agen **TIDAK PERLU** mengirim pesan teks panjang antar-chat.
   - `project-manager` mendefinisikan kebutuhan dalam bentuk **GitHub Issue**.
   - `Core Dev` menyelesaikan issue dan menautkannya di PR via keyword `Resolves #<issue_number>`.
   - `Security` melaporkan kerentanan menggunakan template issue resmi dengan bukti PoC yang dapat direproduksi.

2. **Sinkronisasi Git Master**:
   - Setelah branch fitur di-merge ke `master`, worktree lainnya (`qa-test`, `pentest`/`security`, `docs`, `project-manager`) wajib menjalankan:
     ```bash
     git checkout master && git pull origin master
     ```

3. **Aturan Runtime & Package Manager (User Rule)**:
   - **SELALU gunakan `bun`** untuk seluruh eksekusi JavaScript/TypeScript (`bun run`, `bun test`, `bun install`, `bun add`, `bunx`).
   - **DILARANG menggunakan `npm`, `pnpm`, atau `yarn`**.
   - API Go: Selalu gunakan `go test` dan jalankan `gofmt` sebelum commit.

---

## ⚡ Strategi Efisiensi Quota & Model Allocation

Untuk mengoptimalkan kuota token:
1. **Peran Berat (Reasoning & Architecture)**:
   - `Core Dev (Coding)` dan `project-manager` menggunakan **Antigravity** (model Pro / Claude) untuk pemikiran arsitektural mendalam.
2. **Peran Pengujian & Dokumentasi Berulang**:
   - `qa-test` dan `docs` dapat dialokasikan ke CLI lokal alternatif (seperti **Codex** di `/home/agprastyo/.local/bin/codex`) atau model yang lebih ringan (`flash` / `flash_lite`).
3. **Pembersihan Context**:
   - Jalankan `/compact` secara berkala jika conversation context sudah mencapai lebih dari 50 turn untuk menghemat token.
