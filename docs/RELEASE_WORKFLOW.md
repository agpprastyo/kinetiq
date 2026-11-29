# Panduan Alur Kerja Rilis (Release Workflow)

Dokumen ini mendokumentasikan standar operasional rilis di repositori **`agpprastyo/kinetiq-cloud`** berdasarkan konfigurasi aktual di `.github/workflows/`, `AGENTS.md`, `docs/MULTI_AGENT_STANDARDS.md`, `docs/DOCS_WORKFLOW.md`, dan `docs/PM_OPERATIONAL_GUIDE.md`.

---

## 1. Model Upstream-First & Sinkronisasi Repo

Pengembangan Kinetiq menggunakan arsitektur dual-repository:
1. **`agpprastyo/kinetiq` (Public CE / Upstream)**: Fitur Community Edition (CE) dikembangkan terlebih dahulu di sini.
2. **`agpprastyo/kinetiq-cloud` (Private Monorepo / Downstream)**: Mengimpor perubahan CE dari `agpprastyo/kinetiq` menggunakan `scripts/import-from-public.sh` dan menjadi tempat pengembangan fitur Cloud/Enterprise.
3. **Aturan PR & Issue Linking**:
   - Seluruh PR di `kinetiq-cloud` **wajib** menggunakan `Refs #<issue_number>` (bukan `Closes #N` atau `Resolves #N`) agar issue tetap `OPEN` untuk tahap `QA & Verification` serta `Docs & Release` di GitHub Project #8.

---

## 2. Kriteria Siap Rilis (Release Readiness)

Sebelum menyiapkan rilis baru, pastikan seluruh syarat berikut terpenuhi:
1. **Branch `master` Hijau**: Seluruh CI Quality Gates pada `master` lulus tanpa error, termasuk:
   - `lint.yml`
   - `unit-test.yml`
   - `component-test.yml`
   - `e2e-smoke.yml` (E2E)
   - `gitleaks.yml`
2. **Issue P0 Lulus QA**: Semua tiket prioritas `P0` untuk target rilis telah melewati tahap `QA & Verification` dan berada di `Docs & Release` atau `Done`.
3. **Dokumentasi & Changelog Siap**: `CHANGELOG.md` dan dokumentasi terkait (`apps/docs` / `docs/`) telah diperbarui melalui PR ke `master`.

### Performance & Load Test Gate (Pra-Rilis Minor vX.Y.0)

Khusus sebelum membuat tag rilis minor (`vX.Y.0`), wajib menjalankan load test pada `local-dev-runner` dan membandingkan hasilnya dengan baseline di [`docs/BENCHMARK_REPORT.md`](docs/BENCHMARK_REPORT.md):

- [ ] **Ingestion Throughput & Latency**: Jalankan load test ingestion (`POST /api/v1/ingest`) pada `local-dev-runner` dan catat throughput (req/s & events/s), `p95`, serta `p99` latency.
- [ ] **Analytics Query Latency**: Jalankan load test query analytics (warm & cold cache) dan pastikan latensi `p95` masih dalam batas SLO (`< 300ms`) serta tidak mengalami regresi signifikan dibanding baseline.
- [ ] **Memory & Goroutine Check**: Pantau penggunaan memori dan jumlah goroutine selama/setelah load test pada `local-dev-runner` untuk memastikan tidak ada memory leak atau goroutine leak.
- [ ] **Baseline Comparison**: Bandingkan seluruh metrik di atas dengan angka baseline pada [`docs/BENCHMARK_REPORT.md`](docs/BENCHMARK_REPORT.md) sebelum meminta persetujuan Owner dan membuat tag rilis minor `vX.Y.0`.

---

## 3. Aturan SemVer & Otorisasi Tag

### Aturan Semantic Versioning (`vMAJOR.MINOR.PATCH`)
- **`MAJOR` (`vX.0.0`)**: Perubahan breaking changes pada API, skema, atau kontrak SDK.
- **`MINOR` (`vX.Y.0`)**: Penambahan fitur baru yang backward-compatible.
- **`PATCH` (`vX.Y.Z`)**: Bugfix atau hotfix yang backward-compatible.

### Siapa yang Membuat Tag?
- **Release Worker / Docs Agent**: Menyiapkan readiness checklist, memperbarui `CHANGELOG.md`, memverifikasi `master` hijau, dan mengajukan permintaan rilis.
- **Owner (WAJIB Menyetujui)**: Pembuatan tag `v*.*.*` **wajib** mendapat persetujuan eksplisit dari Owner terlebih dahulu, karena push tag `v*.*.*` langsung memicu workflow publikasi Docker image dan npm SDK.

---

## 4. Diagram Alur Rilis

```mermaid
flowchart TD
    A["Upstream CE (agpprastyo/kinetiq)"] -->|"scripts/import-from-public.sh (PR Refs #N)"| B["kinetiq-cloud master"]
    B --> C{"Kriteria Siap Rilis:\nmaster hijau + E2E + P0 lulus QA"}
    C -->|Belum| B
    C -->|Ya| D["Release Worker: Update CHANGELOG.md & siap rilis"]
    D --> E{"Persetujuan Owner\n(WAJIB sebelum tag)"}
    E -->|Disetujui| F["Push Tag v*.*.* ke origin"]
    F --> G["[Otomatis] docker-publish.yml\nBuild & push ghcr.io (amd64/arm64)"]
    F --> H["[Otomatis] publish-sdk.yml\nTest, build & npm publish"]
    G --> I["[Manual] Buat GitHub Release & Release Notes"]
    H --> I
    I --> J["[Manual] Verifikasi Pasca-Release:\npull ghcr.io -> docker compose up -> kinetiq doctor"]
    J --> K["[Manual Trigger] sync-to-public.yml\ndry_run=true -> dry_run=false"]
```

---

## 5. Perilaku Workflow Otomatis & Bagian Manual

Berikut adalah perilaku aktual berdasarkan file di `.github/workflows/`:

### A. `docker-publish.yml` (Otomatis)
- **Trigger**: `push` tag dengan pola `v*.*.*`.
- **Runner**: `[self-hosted, linux]`.
- **Perilaku**: Membangun dan melakukan push multi-arch (`linux/amd64,linux/arm64`) ke `ghcr.io` untuk tiga service:
  - `ghcr.io/agpprastyo/kinetiq-api` (`apps/api/Dockerfile`)
  - `ghcr.io/agpprastyo/kinetiq-auth` (`apps/auth/Dockerfile`)
  - `ghcr.io/agpprastyo/kinetiq-web` (`apps/web/Dockerfile`)
- **Tag Image**: Setiap image di-push dengan dua tag: `:latest` dan `:${{ github.ref_name }}`.

### B. `publish-sdk.yml` (Otomatis / Manual Dispatch)
- **Trigger**: `push` tag dengan pola `v*.*.*`, atau `workflow_dispatch`.
- **Runner**: `ubuntu-latest`.
- **Perilaku**: Pada direktori `packages/sdk`, menjalankan:
  1. `bun install --frozen-lockfile --ignore-scripts`
  2. `bun test`
  3. `bun run build`
  4. `npm publish --access public --provenance` menggunakan `secrets.NPM_TOKEN`.

### C. `sync-to-public.yml` (Manual Trigger via `workflow_dispatch`)
- **Trigger**: `workflow_dispatch` dengan input:
  - `version` (wajib, string, contoh: `v1.1.0`)
  - `dry_run` (opsional, boolean, default: `true`)
- **Runner**: `ubuntu-latest` (timeout 20 menit).
- **Perilaku**: Menjalankan `./scripts/sync-to-public.sh`:
  - Jika `dry_run: true`, menjalankan `--dry-run` (validasi lokal tanpa push/PR).
  - Jika `dry_run: false`, membutuhkan `secrets.PUBLIC_SYNC_TOKEN` dan menjalankan `--push` ke `agpprastyo/kinetiq` branch `master`.

### D. Bagian yang Belum Otomatis (Manual)
> [!NOTE]
> Proses berikut **belum** diotomatisasi oleh GitHub Actions saat ini dan harus dijalankan secara manual:
> 1. **Update `CHANGELOG.md` & version bump**: Dilakukan via PR (`Refs #N`) sebelum tag dibuat.
> 2. **Pembuatan GitHub Release**: Belum ada workflow otomatis untuk `gh release create`; buat GitHub Release secara manual setelah tag `v*.*.*` berhasil di-push.
> 3. **Trigger `sync-to-public.yml`**: Harus dipicu manual melalui GitHub Actions (`workflow_dispatch`).
> 4. **Verifikasi pasca-release**: Pengecekan container dan `kinetiq doctor` dilakukan manual.

---

## 6. Verifikasi Pasca-Release

Setelah `docker-publish.yml` selesai dan image tersedia di `ghcr.io`, lakukan verifikasi berikut:
1. **Pull image terbaru**:
   ```bash
   docker pull ghcr.io/agpprastyo/kinetiq-api:vX.Y.Z
   docker pull ghcr.io/agpprastyo/kinetiq-auth:vX.Y.Z
   docker pull ghcr.io/agpprastyo/kinetiq-web:vX.Y.Z
   ```
2. **Jalankan stack dengan Docker Compose**:
   ```bash
   docker compose up -d
   ```
3. **Jalankan health check CLI**:
   ```bash
   kinetiq doctor
   ```

---

## 7. Alur Hotfix & Sync ke Public

### Hotfix via Tag Patch
1. Buat branch fix dari `master`, selesaikan perbaikan dengan TDD, lalu buka PR ke `master` (`Refs #<issue_id>`).
2. Setelah PR di-merge dan CI `master` hijau, minta persetujuan Owner untuk membuat tag patch berikutnya (`vX.Y.(Z+1)`).
3. Push tag patch untuk memicu `docker-publish.yml` dan `publish-sdk.yml`, lalu lakukan verifikasi pasca-release.

### Sync ke Public (`agpprastyo/kinetiq`)
1. Jalankan workflow `sync-to-public.yml` terlebih dahulu dengan `dry_run: true` dan `version: vX.Y.Z` untuk memastikan tidak ada kebocoran kode/secret enterprise.
2. Jika dry-run bersih, jalankan ulang `sync-to-public.yml` dengan `dry_run: false` dan `version: vX.Y.Z`.
