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
| **Security & Access Control** | IDOR, Cross-Tenant data leak, Privilege escalation, Ops role boundaries | `bash scripts/run-e2e-pntc.sh` (Domain RBAC, SEC & OPS) | Setiap commit & PR / E2E Gate |
| **Client SDK** | Event queuing, batch flushing, network retry, max capacity | `cd packages/sdk && bun test` | Setiap rilis package SDK |
| **Browser E2E & UI Flow** | Interactive tab navigation, zero console/network 403 errors, snapshot flow | Orca CLI Browser workflow (`orca goto`, `orca snapshot`, `orca click`) | Setiap perubahan UI, routes, dan refactor |
| **Docker & Packaging** | Multi-container composition, database migration volume, healthchecks | `docker compose -f docker-compose.selfhost.yml config` | Setiap perubahan Dockerfile / compose |

---

## 3. Tahapan Alur Kerja QA (Step-by-Step QA Workflow)

```mermaid
flowchart TD
    A["Trigger: Merge / Pull ke origin/master"] --> B["1. Cek Git Diff (git log -n 1 --stat & git diff HEAD~1)"]
    B --> C["2. Rancang PNTC Baru (Positive & Negative Test Cases)"]
    C --> D["3. Update docs/PNTC_E2E_MATRIX.md"]
    D --> E["4. Jalankan Regression Gate (make lint && make test)"]
    E --> F{Regression Lolos?}
    F -- Gagal --> G["Buat Issue / Report Bug Regresi"]
    F -- Lolos --> H["5. Spin Up E2E Stack (make e2e-up)"]
    H --> I["6. API & Security Regression Suite (BAC & Cross-Tenant checks)"]
    I --> J["7. Browser E2E Suite via Orca CLI Browser (Interaction & Zero Network Error)"]
    J --> K["8. Cleanup Stack (make e2e-down)"]
    K --> L["9. Catat Laporan & Status QA"]
```

---

## 4. SOP Verifikasi Keamanan & Browser E2E

### A. Security & Broken Access Control (BAC) Anti-Leak Protocol
Setiap endpoint API dan handler **WAJIB** diuji terhadap skenario kebocoran:
1. **Vertical Privilege Escalation**: Pengguna biasa tidak boleh memiliki akses terhadap rute platform internal (seperti `/api/v1/ops/*`, `/api/workspace/admin/users`, platform staff assignment).
2. **Horizontal Data Leakage (IDOR & Cross-Tenant)**:
   - Data user dari organisasi lain (nama, email, hash/salt, status 2FA, ban status) **TIDAK BOLEH** terekspos di API endpoint milik tenant.
   - Email outbox (`auth_email_outbox`) hanya boleh mengembalikan rekaman email yang ditujukan kepada user/organisasi yang sedang terautentikasi.
3. **Refactor Hygiene**: Jika fitur dipindahkan antar modul (misal dari `/app` ke `/ops`), seluruh pemicu pemanggilan API lama di SvelteKit view lama **WAJIB dibersihkan total**.

### B. Interactive Browser E2E via Orca CLI Browser
Pengujian frontend tidak boleh hanya melakukan `curl` ke URL HTML statis. Pengujian wajib mensimulasikan sesi pengguna sesungguhnya menggunakan **Orca CLI Browser**:
1. **Navigasi & Sesi Otentikasi**:
   ```bash
   orca tab create --url "http://localhost:5173/login"
   orca snapshot
   orca fill --element @<email_ref> --value "tester@example.com"
   orca fill --element @<password_ref> --value "Password123!"
   orca click --element @<submit_ref>
   ```
2. **Interactive Tab & Page Traversal**:
   Kunjungi rute kritis (seperti `http://localhost:5173/app/settings`), lalu klik setiap tab navigasi:
   ```bash
   orca goto --url "http://localhost:5173/app/settings"
   orca snapshot
   orca click --element @<tab_ref>
   ```
3. **Zero Console / Network 4xx/5xx Errors Assertion**:
   Verifikasi bahwa tidak ada network call yang menghasilkan HTTP 401/403/500 akibat endpoint yang salah/terlarang:
   ```bash
   orca eval --expression "window.__networkErrors || []"
   ```

---

## 5. SOP Verifikasi & Penutupan Issue (*Definition of Done*)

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
