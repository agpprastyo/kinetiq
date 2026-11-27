# Standar Operasional & Tata Kelola Multi-Agent Swarm (Orca Worktrees)

Dokumen ini adalah **kontrak standar (Source of Truth)** untuk koordinasi seluruh autonomous agent yang bekerja di worktree Orca pada repositori **Kinetiq (`kinetiq-cloud`)**.

Setiap agent **WAJIB** membaca dan mematuhi batasan tanggung jawab, alur kerja (workflow), serta protokol sinkronisasi di bawah ini sebelum mengeksekusi tugas apa pun.

---

## 🎯 Arsitektur Orkestrasi Kinetiq & Peta Peran (Task / Dispatch-First)

Repositori **Kinetiq (`agpprastyo/kinetiq-cloud`)** menggunakan arsitektur:
- **Orca Kinetiq Coordinator**: Mengelola antrean tugas via **Orca items**, memantau PR & status CI via **`watch-pr`**, dan men-dispatch worker terisolasi (`new-child`).
- **Dynamic Workers (`new-child`)**: Menggunakan kombinasi agent **`antigravity`** (Gemini) dan **`opencode` / `opencode2`**. Peran ditentukan oleh brief tugas (task/dispatch-first), bukan `pwd` worktree statis.
- **Dual Repository (Upstream-First)**:
  - `agpprastyo/kinetiq` (public CE / upstream): Tempat pengembangan utama fitur inti / Community Edition.
  - `agpprastyo/kinetiq-cloud` (private monorepo / downstream): Mengimpor perubahan dari `kinetiq` via `scripts/import-from-public.sh`, serta tempat pengembangan fitur Cloud/Enterprise.
  - `scripts/sync-to-public.sh` & `.github/workflows/sync-to-public.yml` hanya digunakan untuk backport atau sinkronisasi darurat dari private ke public.
  - **Aturan Anti-Bocor**: Dilarang memasukkan kode atau secret enterprise ke `agpprastyo/kinetiq` (diawasi oleh `gitleaks.yml`).
- **Tracking**: GitHub Issues & [GitHub Project #8](https://github.com/users/agpprastyo/projects/8) menjadi catatan status milestone terpusat (`Refs #N`) untuk kedua repositori; Orca items menjadi pelacak eksekusi harian Kinetiq.

| Peran | Konteks Eksekusi | Tanggung Jawab Utama | Larangan / Batasan |
| :--- | :--- | :--- | :--- |
| **1. `project-manager`** | PM / Spec dispatch | • Analisis produk, user story & arsitektur teknis.<br>• Pembaruan `docs/ROADMAP.md` & pembuatan GitHub Issues (`gh issue create`).<br>• Manajemen papan [GitHub Project #8](https://github.com/users/agpprastyo/projects/8). | ❌ **DILARANG** mengubah kode aplikasi (`apps/api`, `apps/auth`, `apps/web`). |
| **2. `Core Dev (Coding)`** | `new-child` (`antigravity` / `opencode`) | • Mengonsumsi spesifikasi/analisis dari `Todo` / brief Kinetiq.<br>• Implementasi kode via **Strict TDD** (Red $\rightarrow$ Green $\rightarrow$ Refactor).<br>• Lolos local quality gates, buka PR (`Refs #N`) ke `master`, dan lapor `worker_done` ke Kinetiq. | ❌ **DILARANG** direct push ke `master`. CI & merge dipantau Kinetiq (`watch-pr`). |
| **3. `qa-test`** | QA dispatch / `new-child` | • Verifikasi hasil merge di branch `master`.<br>• E2E smoke tests, regression tests (`make test-coverage`, `bun test`), pengujian responsivitas UI & status HTTP. | ❌ **DILARANG** melakukan refactoring kode fitur; jika menemukan bug, buat Issue atau laporkan ke Core Dev. |
| **4. `Security` (`pentest`)** | Security dispatch (`new-child`) | • **On-demand / Conditional**: Diaktifkan untuk issue berlabel `security`, auth (`apps/auth`), billing, atau eksposur data publik.<br>• Security audit, fuzzing, token tampering, OWASP Top 10 validation (Broken Access Control, SQLi, IDOR).<br>• Pembuatan Issue keamanan di GitHub dengan PoC detail (seperti Issue #45). | ❌ **DILARANG** mengubah business logic tanpa koordinasi; fokus murni pada offensive testing & reporting. |
| **5. `docs`** | Docs dispatch / `new-child` | • Menulis dan memperbarui dokumentasi teknis (`README.md`, OpenAPI Swagger, SDK docs, API guides).<br>• Pembaruan CHANGELOG pasca-merge fitur & penutupan issue (`Done`). | ❌ **DILARANG** mengubah logic atau schema migrasi di luar folder dokumentasi. |

---

## 📊 Standar Status Papan [GitHub Project #8](https://github.com/users/agpprastyo/projects/8)

Setiap tiket pekerjaan di GitHub Project diklasifikasikan ke dalam 7 kolom status terstruktur:

1. **`Backlog / Specs` (GRAY)**:
   - Dikelola oleh `project-manager`. Berisi ide fitur, dokumen PRD, atau arsitektur awal yang masih dianalisis.
1a. **`Spec Review` (GRAY-BLUE)** *(Spec Review Gate)*:
   - Spesifikasi divalidasi oleh `project-manager` / `docs` sebelum masuk Todo.
   - Dokumen PRD/spec harus lulus kriteria kelayakan sebelum implementasi dimulai.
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
[Automated CI & Merge Gating]
       │
       ├── GitHub Actions CI Gates (Unit, Component, Lint, Coverage) WAJIB PASS
       └── Squash-Merge PR ke master (oleh Maintainer / Dev setelah checks hijau)
       ▼
[3. QA-Test]
       │
       ▼ git pull origin master -> Jalankan verifikasi fungsional & regression test
       │ (Status: QA & Verification)
       │ (Jika fitur menyentuh Auth/Security/Billing -> [4. Security/Pentest])
       ▼
[5. Docs]
       │
       ▼ Update dokumentasi resmi, Swagger, dan rilis changelog (Status: Docs & Release -> Done)
```

---

## 📋 Protokol Interaksi Antar-Agent

1. **GitHub Issues & PR Sebagai Media Komunikasi Resmi**:
   - Agen **TIDAK PERLU** mengirim pesan teks panjang antar-chat.
   - `project-manager` mendefinisikan kebutuhan dalam bentuk **GitHub Issue**.
   - `Core Dev` menyelesaikan issue dan menautkannya di PR via keyword `Refs #<issue_number>` (agar issue tetap `OPEN` untuk QA & Docs).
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

---

## 🚀 Update: Core Dev Parallel Sessions (Effective 2026-10-24)

Karena bottleneck pada peran `Core Dev`, repositori kini menjalankan **dua sesi Core Dev secara paralel** di worktree/lingkungan terpisah:

- **Core Dev Session 1**: Fokus pada implementasi fitur utama sesuai prioritas tertinggi dari `project-manager`.
- **Core Dev Session 2**: Fokus pada perbaikan, optimasi, atau fitur paralel dengan batasan ruang lingkup yang terpisah.

### Aturan Partisi Kerja
1. **Pembagian Issue**: `project-manager` wajib menetapkan `Core Dev Session` (1 atau 2) pada setiap issue yang dipindahkan ke `Todo`.
2. **Branching Terpisah**: Setiap sesi/worker wajib menggunakan branch terpisah (`feat/<issue-num>-<slug>`, `fix/<issue-num>-<slug>`, `docs/<issue-num>-<slug>`, `ci/<issue-num>-<slug>`) dan tidak menumpang branch yang sama.
3. **File Ownership**: Hindari mengerjakan file yang sama secara bersamaan; jika terpaksa, koordinasi melalui GitHub Issue/PR dengan strategi rebase/merge agresif.
4. **PR Terpisah**: Setiap sesi membuka PR sendiri untuk issue yang diambil, dengan judul & deskripsi sesuai template.
5. **Merge Gating**: PR wajib lulus seluruh GitHub Actions CI checks (Unit, Component, Lint, Coverage). Setelah checks hijau, PR di-squash-merge ke `master`. **Dilarang merge jika CI merah**.

### Dampak pada Alur Kerja
- Papan Project #8 tetap menjadi Source of Truth untuk pembagian tugas.
- Status `In Progress (Coding)` menunjukkan issue sedang dikerjakan oleh salah satu sesi Core Dev.
- Jika terjadi konflik merge antar-PR Core Dev, koordinasi dilakukan via rebase/sync terhadap `origin/master`.

---

## 📋 Status Rules & Workflow Clarification (Anti-Bingung)

### Definisi Status yang Tegas

| Status | Arti | Siapa yang Mengatur |
|---|---|---|
| **`Backlog / Specs`** | Masih dalam tahap analisa, riset, atau pematangan spesifikasi. Belum cukup matang buat diambil `Core Dev`. | `project-manager` |
| **`Todo`** | **SPEC SUDAH MATANG & SIAP DIAMBIL.** Acceptance Criteria jelas, ruang lingkup jelas, target file teridentifikasi. Hanya boleh ada disini kalo issue ini *butuh* diimplementasi oleh `Core Dev`. | `project-manager` |
| **`In Progress (Coding)`** | `Core Dev` udah ambil issue ini, bikin branch, mulai coding dengan TDD. | `Core Dev` |
| **`QA & Verification`** | PR udah di-`squash-merge` ke `master`. `qa-test` verifikasi fungsional/regresi. | `qa-test` / `project-manager` |
| **`Security`** | **Conditional**: Di-audit oleh `Security/Pentest` bila issue menyentuh auth, billing, crypto, data leakage, atau bertiket `security`. Fitur biasa bisa langsung ke `Docs & Release`. | `Security/Pentest` |
| **`Docs & Release`** | Perlu update docs, OpenAPI, SDK docs, atau CHANGELOG. | `docs` |
| **`Done`** | Semua gate lulus (coding + review + QA/Security + Docs kalo dibutuhkan). Issue bisa di-close. | Sesuai gate yang relevan |

### Aturan "Close vs Move ke Todo"

- **Butuh implementasi kode/infra/config (Go/TS/SQL/Migration/CI config yang dijalankan agent lain)** → Pindahin `Backlog / Specs` -> `Todo`. Biar `Core Dev` bisa langsung ambil.
- **Kerjaan murni dokumentasi/proses yang dikerjakan LANGSUNG oleh `project-manager` (mis. update `MULTI_AGENT_STANDARDS.md`, rapihin governance)** → **CLOSE** issue nya. Jangan masuk `Todo`.
- **Spesifikasi udah jadi issue (#99–#103, #96, #98, dll)** → Karena spesifikasinya udah ada & jelas, kalo ini rencana buat di-implementasi nanti ya tetep harus di `Todo`. Kalo spek doang & udah final, **TIDAK** auto-close.
- **"Udah dianalisis" != "Siap dikerjakan"**. Yang jadi patokan adalah: *"Apakah ada yang wajib coding buat nutup issue ini?"* kalo **ya** -> `Todo`. Kalo **nggak, kita yang selesaiin sekarang** -> `Close`.

### Siapa yang Boleh Pindahin Status

| Transisi | Yang Boleh |
|---|---|
| `Backlog / Specs` -> `Todo` | **Hanya `project-manager`** (harus pastiin spec udah cukup buat diambil) |
| `Todo` -> `In Progress (Coding)` | **Hanya `Core Dev`** (saat beneran mulai kerja, bikin branch) |
| `In Progress` -> `QA & Verification` / lewat PR + merge | **Otomatis via Project Automation / Maintainer / PM** saat PR di-squash-merge ke `master` (CI hijau) |
| `QA/Security/Docs` -> `Done` / Close | Sesuai peran masing-masing kalo semua checklist terpenuhi |
| Close Issue | `project-manager` / yang menyelesaikan langsung. **Jangan** asal close kalo masih harus lewat pipeline coding |

---

## ⚡ Protokol Sinkronisasi Sesi Baru (All Agents)

Setiap agent saat memulai sesi kerja atau berganti tiket **WAJIB** menjalankan skrip sinkronisasi resmi:
```bash
./scripts/swarm-sync.sh
```
Skrip ini secara otomatis:
1. Menjaga perubahan lokal (`git stash` aman jika ada modifikasi file).
2. Mengambil commit terbaru dari `origin/master` (`git fetch origin master`).
3. Melakukan rebase aman ke `origin/master` (`git pull --rebase origin master`).
4. Mengembalikan stash kerja bila ada.

### Catatan CI Environment
- GitHub Actions CI menjalankan service container PostgreSQL (`postgres:16-alpine`) dan Redis (`redis:7-alpine`) secara dinamis per job.
- Workflow CI memiliki safe cleanup otomatis pasca-run untuk mencegah penumpukan volume dangling docker.

### Checklist "Ready for Todo"

Sebelum mindahin ke `Todo`, `project-manager` wajib pastiin ini terpenuhi:

- [ ] **Problem statement** jelas
- [ ] **Scope & Non-Goals** ditulis
- [ ] **Acceptance Criteria** bisa diuji (bisa dicek lulus/tidak)
- [ ] **Target files/modules** kebayang (minimal area yang kena)
- [ ] **Butuh coding?** kalo ya -> wajib ada di `Todo`. Kalo nggak -> pertimbangkan `Close`.
- [ ] **Sudah cukup detail** buat `Core Dev` langsung mulai tanpa harus balik tanya clarifikasi panjang
---

## 🏁 Done & Closure Authority (Anti-Bingung)

### Siapa Yang Berhak Memindahkan ke Done & Menutup (Close) Issue

| Tipe Issue | Jalur | Siapa yang Close |
|---|---|---|
| **Fitur aplikasi** (Core Dev PR, merge ke master) | QA -> Security (opsional) -> Docs -> Done | **Docs Agent** (setelah update docs/changelog) |
| **Perubahan CI/infra/config** (#105-112) | QA verify lint/build -> Done | **QA-Test Agent** (setelah verifikasi lulus) |
| **Dokumentasi/proses murni** (#113) | Langsung close setelah commit | **Project Manager** (yang mengerjakan langsung) |
| **Security finding** (pentest) | Security audit -> fix oleh Core Dev -> QA -> Done | **Security/Pentest** (setelah remediasi terverifikasi) |
| **Bug report dari QA** | QA buat issue -> Core Dev fix -> QA re-verify -> Done | **QA-Test Agent** (setelah re-verifikasi lulus) |

### Aturan Mutlak
1. **`Done` hanya boleh dipindahkan oleh agen yang memegang gate terakhir** sesuai tabel di atas. Tidak boleh asal geser.
2. **Close Issue = Done.** Jangan close issue yang belum lulus gate terakhirnya.
3. **QA-Test Agent**: Boleh sign-off & handoff, **BOLEH close** untuk issue CI/infra/docs (karena gate terakhirnya QA). Tidak boleh close fitur aplikasi (itu wewenang Docs Agent).
4. **Docs Agent**: Wewenang close untuk fitur aplikasi (setelah docs/changelog update).
5. **Project Manager**: Wewenang close untuk issue yang dikerjakan langsung (docs/process, governance, roadmap).
6. **Security/Pentest**: Wewenang close untuk issue security yang sudah diremediasi & terverifikasi.
7. **Core Dev**: **TIDAK PERNAH** close issue. Hanya buat PR yang mereferensikan issue (`Refs #N`).

### Untuk Issue Non-Fitur (CI, Infra, Docs, Process)
- Tidak perlu lewat `Docs & Release` (karena nggak ada docs/changelog yang perlu diupdate).
- QA verify (lint/build/test) -> langsung pindah ke **`Done`** dan **close issue** oleh **QA-Test Agent**.
- Tidak perlu audit security mendalam kecuali issue secara eksplisit menyentuh security (gitleaks, SSRF, dll).

---

## 📌 Branch Naming & PR Conventions

- Standarisasi branch: `feat/<issue-num>-<slug>`, `fix/<issue-num>-<slug>`, `docs/<issue-num>-<slug>`, `ci/<issue-num>-<slug>`.
- Satu PR = satu issue. Hindari PR yang menyentuh banyak issue sekaligus.
- PR title mengikuti semantic commit: `feat(scope): ...`, `fix(scope): ...`, `docs(scope): ...`, `ci(scope): ...`.
- PR body wajib mereferensikan issue via `Refs #<issue_number>` (bukan `Closes`/`Resolves`).

---

## ⚠️ LESSONS LEARNED & MISTAKES TO AVOID (DO NOT REPEAT)

### Kesalahan yang Sering Terjadi
1. **Membuat PR baru dari branch yang udah merged** - Selalu cek `git branch --merged origin/master` atau pastiin commit yang mau di-PR belum ada di master. Jangan cherry-pick dari branch yang udah merged.
2. **Membuat PR bertumpuk (stacked PR)** - Kalau branch berdasarkan branch lain yang belum merged/baru di-merge, PR jadi rancu. Buat branch baru langsung dari `origin/master` kalau mau PR bersih.
3. **Tidak cek history sebelum bikin PR** - Selalu cek `git log --oneline origin/master..HEAD` sebelum `gh pr create`. Kalau kosong atau duplikat → STOP.
4. **Asumsi salah soal status** - Jangan bilang "perlu PR" kalau perubahan udah ada di master. Cek dulu dengan `git log origin/master --oneline -5` dan `grep` di file target.
5. **Mengabaikan ruleset/UI blocking** - Kalau branch protection ruleset block merge, jangan terus bikin PR baru. Jelasin ke user dan minta mereka merge manual atau adjust ruleset.
6. **Bikin PR gagal dengan file yang merusak CI** - Hati-hati nambah file baru (`.github/workflows/*.yml`) yang bisa conflict dengan workflow existing. Cek dulu apakah workflow serupa udah ada.
7. **Tidak baca workflow sebelum bertindak** - **WAJIB** baca `docs/MULTI_AGENT_STANDARDS.md` + `AGENTS.md` di awal sesi. Jangan langsung action tanpa cek aturan closure/PR/conventions.
8. **Terlalu banyak aksi tanpa konfirmasi** - Untuk aksi berdampak besar (merge, close PR, edit branch protection), lebih baik jelasin dulu dan minta konfirmasi. Tapi untuk task yang jelas diinstruksikan, langsung kerjakan.

### Aturan Anti-Tolol
- **SEBELUM bikin PR**: `git fetch origin master && git log --oneline origin/master..HEAD` → kalau 0 commit ATAU semua commit udah ada di master → **JANGAN BUAT PR**
- **SEBELUM merge/close**: Cek status PR (`gh pr view`) dulu, pastiin state bener
- **SEBELUM edit workflow**: Baca existing workflows, pastiin nggak duplikasi/nabrak
- **SELALU baca AGENTS.md + MULTI_AGENT_STANDARDS.md** di awal setiap sesi (sudah ada di session checklist, PATUHI)
- **Jangan asumsi** — VERIFIKASI dengan `git log`, `grep`, `gh pr view` dulu
- **Fokus ke yang diminta** — jangan bikin PR baru kalau user cuma minta klarifikasi

**BELAJAR DARI KEGAGALAN INI. JANGAN ULANGI.**
