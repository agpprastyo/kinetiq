# Panduan Alur Kerja Pengembang Inti (Core Dev Workflow)

Dokumen ini adalah panduan standar operasional untuk **Core Dev Agent (`Core Dev`)** di repositori **Kinetiq (`kinetiq-cloud`)**.

---

## 1. Identitas & Batasan Tanggung Jawab (Scope & Guardrails)
- **Worktree**: `/home/agprastyo/streampulse-mvp` (atau worktree dedicated `Core-Dev-2`)
- **Tanggung Jawab Utama**:
  1. Mengonsumsi tiket spesifikasi teknis dari status `Todo` di GitHub Project #8.
  2. Mengimplementasikan fitur atau bugfix menggunakan siklus **Strict TDD** (Test-Driven Development: Red $\rightarrow$ Green $\rightarrow$ Refactor).
  3. Memastikan semua quality gates lokal (Unit test, Component test, Linting, Type check) lolos sebelum membuka Pull Request (PR).
  4. Membuka PR ke branch `master`.
  5. **CI-Gated Merge**: Memantau automated GitHub Actions CI checks (`gh pr checks <PR> --watch`). Begitu seluruh checks **HIJAU**, Core Dev **BERWENANG dan WAJIB** melakukan squash-merge (`gh pr merge <PR> --squash --delete-branch`) ke `master`.
  6. Menggeser tiket terkait di GitHub Project #8 ke status **`QA & Verification`** (jangan ditutup/Done karena issue tetap OPEN untuk diverifikasi QA).
- ❌ **LARANGAN MUTLAK**:
  - **DILARANG DIRECT PUSH KE `master`** (wajib melalui PR branch `feat/*` atau `fix/*`).
  - **DILARANG MERGE JIKA CI ACTIONS MASIH MERAH / FAILING**.
  - **DILARANG MENUTUP (CLOSE) ISSUE SETELAH MERGE** (penutupan issue hanya dilakukan oleh Docs Agent di tahap `Done`).
  - **DILARANG MENGUBAH ROADMAP ATAU SPECS SECARA SEPIHAK** (domain PM).

---

## 2. Alur Kerja Standar (Step-by-Step Cycle)

### Langkah 1: Sinkronisasi & Ambil Tiket
1. Pastikan worktree bersih dan tersinkronisasi:
   ```bash
   git fetch origin master
   git rebase origin/master
   ```
2. Ambil issue dari kolom `Todo` di papan GitHub Project #8:
   ```bash
   ./scripts/project-board.sh "Todo"
   ```
3. Update status tiket menjadi `In Progress (Coding)` di GitHub Project #8.

### Langkah 2: Buat Feature / Fix Branch
Buat branch baru dari `master`:
```bash
git checkout -b feat/phase-<nomor>-<nama-fitur>
# atau untuk bugfix:
git checkout -b fix/<deskripsi-singkat>
```

### Langkah 3: Siklus Strict TDD (Red -> Green -> Refactor)
1. **Red**: Tulis unit/integration test terlebih dahulu yang merepresentasikan acceptance criteria dari spesifikasi issue. Jalankan test dan pastikan test *FAIL*.
2. **Green**: Tulis kode implementasi minimal yang diperlukan sampai test *PASS*.
3. **Refactor**: Rapikan kode, optimalkan struktur tanpa merusak tes yang sudah hijau.

### Langkah 4: Quality Gate Lokal
Jalankan verifikasi lokal wajib:
- **Go API**:
  ```bash
  cd apps/api && go test ./...
  gofmt -w .
  ```
- **Auth & Web (Bun Runtime Only)**:
  ```bash
  bun test
  bun run check
  make lint
  ```
- **E2E / Component (bila relevan)**:
  ```bash
  make test-component
  ```

### Langkah 5: Commit & Buka PR
1. Buat commit terstruktur:
   ```bash
   git commit -m "feat(scope): ringkasan perubahan (#issue-id)"
   ```
2. Push branch ke remote:
   ```bash
   git push -u origin <branch-name>
   ```
3. Buka PR ke `master` menggunakan `gh pr create`:
   ```bash
   gh pr create --base master --title "feat(scope): ringkasan fitur" --body "Closes #<issue-id>..."
   ```

### Langkah 6: CI-Gated Merge & Pindah ke QA & Verification
1. Pantau automated CI checks:
   ```bash
   gh pr checks <PR_NUMBER> --watch
   ```
2. Setelah seluruh checks CI hijau (PASS), eksekusi squash-merge:
   ```bash
   gh pr merge <PR_NUMBER> --squash --delete-branch
   ```
3. Pindahkan status tiket terkait di GitHub Project #8 ke **`QA & Verification`** (ingat: **JANGAN** close issue-nya):
   ```bash
   # Update status Project #8 ke "QA & Verification"
   ```
