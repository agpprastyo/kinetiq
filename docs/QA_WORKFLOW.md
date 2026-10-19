# 🛡️ QA & Test Gate Matrix Workflow (Tilik / StreamPulse)

Dokumen ini mendefinisikan standar alur kerja (*QA Workflow*) agar pengujian dilakukan secara terstruktur, terukur, dan **tidak terjadi pengujian berulang (*redundant QA*)** pada area yang sudah terverifikasi dan terkover oleh automated tests.

---

## 1. Prinsip Utama: Anti-Redundant QA Rule

1. **Automation-First Gate (Shift Left):**
   Setiap bug yang pernah ditemukan dan di-close **WAJIB memiliki regression unit/integration test**. Jika test-nya sudah ada di CI pipeline dan lulus, QA **tidak perlu melakukan manual exploratory test ulang** pada kasus tersebut.
2. **Git Baseline Verification:**
   Sebelum memulai sesi QA, cek riwayat QA dan commit baseline:
   ```bash
   git log -n 5 --oneline
   gh issue list --label qa
   ```
   Hanya lakukan pengujian pada perubahan diff (`git diff <base-branch>...HEAD`) atau fitur baru yang belum memiliki unit/component test.
3. **Single Source of Truth (GitHub Issues Matrix):**
   Setiap temuan harus dicatat menggunakan template issue `[QA]: <Komponen>: <Ringkasan>` dan dilabeli modul (`area/api`, `area/web`, `area/sdk`, `area/docker`).

---

## 2. Peta Matriks Pengujian (QA Coverage Matrix)

| Modul / Domain | Ruang Lingkup Pengujian | Automated Command | Frekuensi Pengujian |
| :--- | :--- | :--- | :--- |
| **Lint & Types** | Static code analysis, TypeScript types, SvelteKit build, Go vet | `make lint` | Setiap commit & PR (Automated CI) |
| **Go Domain** | Event validation, Key hashing, Aggregation logic, Funnel math | `make test-unit` | Setiap commit & PR (Automated CI) |
| **Contract/Seam** | Database constraints, Redis streams, Dead letter, Auth introspection | `make test-component` | Setiap PR & Merge (Automated CI) |
| **Client SDK** | Event queuing, batch flushing, network retry, max capacity | `cd packages/sdk && bun test` | Setiap rilis package SDK |
| **Docker & Packaging** | Multi-container composition, database migration volume, healthchecks | `docker compose -f docker-compose.selfhost.yml config` | Setiap perubahan Dockerfile / compose |
| **Manual / Exploratory** | UX animations, edge-case styling, visual responsiveness | Manual / Browser | Hanya saat ada perubahan UI/UX baru |

---

## 3. Tahapan Alur Kerja QA (Step-by-Step QA Workflow)

```mermaid
flowchart TD
    A[Mulai Sesi QA] --> B[Cek Git Diff & Commit Target]
    B --> C{Apakah area ini sudah<br/>memiliki automated test?}
    C -- Ya --> D[Jalankan 'make test' & 'make lint']
    D --> E{Hasil Test PASS?}
    E -- Gagal --> F[Buat Issue Regresi / Test Failure]
    E -- Lulus --> G[Tandai: Verified by Automation<br/>JANGAN di-QA manual ulang!]
    C -- Belum / Fitur Baru --> H[Lakukan Exploratory QA & Edge-Case Testing]
    H --> I{Ada Bug / Cacat?}
    I -- Ya --> J[Buat Issue Baru di GitHub<br/>Template: QA Finding]
    J --> K[Dev Fix + Tambahkan Automated Test]
    K --> D
    I -- Tidak --> L[Update QA Checklist & Checklist Pass]
```

---

## 4. SOP Verifikasi & Penutupan Issue (*Definition of Done*)

Sebuah bug/issue QA dianggap selesai (*Resolved & Closed*) jika memenuhi 3 kriteria:
1. **Fix Merged:** Pull request perbaikan telah di-merge ke branch target.
2. **Regression Test Added:** Ada minimal 1 automated test baru yang menguji skenario kegagalan tersebut agar tidak muncul kembali di masa depan.
3. **CI Pipeline Green:** GitHub Actions CI (`lint`, `unit-test`, `component-test`, `coverage`) sukses 100%.

---

## 5. Ringkasan Status QA Terkini (Baseline Milestone)

| Issue ID | Komponen | Topik | Status | Automated Test Guard |
| :--- | :--- | :--- | :--- | :--- |
| **#19** | `docker` | Migration volume path di `docker-compose.selfhost.yml` | Open (Reported) | Validasi config / mount test |
| **#20** | `packages/sdk` | Memory leak unshift retry & queue limit | Open (Reported) | `packages/sdk/tests/client.test.ts` |
| **#21** | `apps/api` | Validasi project status `paused` | Open (Reported) | `apps/api/internal/project/service_test.go` |
| **#22** | `apps/api` | CSV export membaca parameter query `from` & `to` | Open (Reported) | `apps/api/tests/export_test.go` |
| **#23** | `apps/web` | EventSource URL live stream mengarah ke API origin | Open (Reported) | `apps/web/tests/live-stream.test.ts` |
