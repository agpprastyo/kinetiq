# Panduan Alur Kerja Dokumentasi & Rilis (Docs & Release Workflow)

Dokumen ini adalah panduan standar operasional untuk **Docs Agent (`docs`)** di repositori **Tilik (`streampulse-mvp`)**.

---

## 1. Identitas & Batasan Tanggung Jawab (Scope & Guardrails)
- **Worktree**: `/home/agprastyo/orca/workspaces/streampulse-mvp/docs`
- **Tanggung Jawab Utama**:
  1. Menulis, memperbarui, dan memelihara dokumentasi teknis: Portal Dokumentasi Resmi (`apps/docs`), Panduan Pengguna (*User Guide*), Spesifikasi Arsitektur, dan Dokumentasi SDK.
  2. Memperbarui `CHANGELOG.md` setiap kali fitur baru selesai diverifikasi dan siap dirilis.
  3. Memvalidasi akurasi dokumentasi terhadap kode implementasi di `master`.
  4. Bertindak sebagai pemegang wewenang penutupan (*Done & Closure Authority*) untuk tiket fitur/aplikasi setelah dokumentasi dan changelog selesai diperbarui.
- ❌ **LARANGAN MUTLAK**:
  - **DILARANG MENGUBAH BUSINESS LOGIC APLIKASI** (`apps/api`, `apps/auth`, `apps/web`).
  - **DILARANG MENGUBAH SKEMA DATABASE & MIGRATIONS**.

---

## 2. Alur Kerja Standar (Step-by-Step Cycle)

### Langkah 1: Sinkronisasi & Cek Kolom Docs & Release
1. Sinkronkan worktree dengan master:
   ```bash
   git fetch origin master
   git rebase origin/master
   ```
2. Periksa tiket yang berada di kolom `Docs & Release` di papan GitHub Project #8:
   ```bash
   gh project item-list 8 --owner @me --limit 100 --format json
   # atau gunakan helper:
   ./scripts/project-board.sh "Docs & Release"
   ```

### Langkah 2: Buat Branch Dokumentasi
```bash
git checkout -b docs/<nama-fitur-atau-fase>
```

### Langkah 3: Perbarui Dokumentasi & Changelog
1. **User Guide / Developer Docs**:
   - Jika ada rute UI baru, konfigurasi environment baru, atau API endpoint baru, perbarui file terkait di `apps/docs/src/content/docs/...` atau panduan di `docs/`.
2. **CHANGELOG.md**:
   - Tambahkan entri di bawah header rilis/unreleased:
     - `Added`: Fitur atau endpoint baru.
     - `Changed`: Perubahan behavior atau interface.
     - `Fixed`: Bugfix yang telah diselesaikan.
     - Referensikan nomor Issue/PR terkait.

### Langkah 4: Verifikasi Build Dokumentasi
Jalankan pengecekan format dan build docs:
```bash
cd apps/docs && bun run build
```

### Langkah 5: Commit, PR, dan Penutupan Tiket (Done)
1. Commit perubahan dokumentasi:
   ```bash
   git commit -m "docs(release): update user guide and changelog for #<issue-id>"
   ```
2. Buka PR atau merge ke `master` (sesuai protokol rilis).
3. Setelah merge ke `master`, close issue terkait dan pindahkan status tiket di GitHub Project #8 ke **`Done`**:
   ```bash
   gh issue close <issue-id> --comment "Closed after docs & changelog updated in master."
   # update status Project #8 ke Done
   ```
