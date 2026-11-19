# PRD & Technical Specification: Automated 1-Click Private-to-Public Sync Pipeline (`sync-to-public.sh` & `deploy/public-overlay/`)

> **Owner (PM)**: `project-manager`  
> **Target Worktree**: `Core Dev`  
> **Priority**: `P1-High`  
> **Target Public Repo**: `agpprastyo/kinetiq` (default branch: `master`)

---

## 1. Overview & Problem Statement

Saat rilis perdana `v1.0.0` ke repository open-source publik `agpprastyo/kinetiq`, ditemukan beberapa celah pada script sinkronisasi existing (`scripts/sync-to-public.sh` dan `scripts/export-self-hosted.sh`) yang memaksa intervensi manual berulang:

1. **Stub Push & Belum Terintegrasi**: `scripts/sync-to-public.sh` berhenti dengan `exit 1` pada mode non-dry-run dan belum memanggil sanitizer Go/Web/CI.
2. **Auth Runtime Regression**: Menghapus migrasi `000012_create_platform_audit_logs` & `000013_add_platform_staff_roles` menyebabkan crash HTTP 500 (`column "isPlatformStaff" does not exist`) di `apps/auth` dan kegagalan test Go (`TestIntelligenceSeam`, `TestRetentionSweeperSeam`).
3. **CI Runner Exposure**: Workflow `.github/workflows/*.yml` yang tersalin dari monorepo masih memakai `runs-on: [self-hosted, linux]` alih-alih `runs-on: ubuntu-latest`, berisiko mengeksekusi PR publik di mesin host lokal.
4. **Go Formatter & Toolchain Drift**: Manipulasi file Go oleh sanitizer meninggalkan unformatted files (`app.go`, `container.go`), dan versi Go hardcoded (`1.23` vs `go.mod` `1.26.0`) memicu `go: no such tool "covdata"` di `Coverage Gate`.
5. **Gitleaks & Public Assets Drift**: Dummy secret E2E di `docker-compose.e2e.yml` memicu false-positive Gitleaks; file khusus publik (`README.md`, `LICENSE` SPDX Apache-2.0, `CODE_OF_CONDUCT.md`, `docker-compose.yml`, `.gitleaks.toml`) belum tersimpan di direktori overlay terpisah.

---

## 2. Goals & Non-Goals

### Goals
1. **Single-Command Deterministic Sync**:
   Menjalankan `./scripts/sync-to-public.sh --version v1.x.y [--push]` menghasilkan staging repo publik yang **100% siap rilis, zero-leak, dan lulus 6/6 CI di `agpprastyo/kinetiq`** tanpa edit manual.
2. **Public Asset Overlay (`deploy/public-overlay/`)**:
   Menyimpan aset khusus distribusi publik secara terpisah dari file internal monorepo agar tidak pernah tertimpa atau bocor:
   - `deploy/public-overlay/README.md` (Portfolio & Open-Source README dengan diagram Mermaid, Quickstart, SDK, dan API Reference)
   - `deploy/public-overlay/LICENSE` (Teks kanonik SPDX Apache License 2.0 agar GitHub Licensee mendeteksi `apache-2.0`)
   - `deploy/public-overlay/CODE_OF_CONDUCT.md` (Contributor Covenant v2.1)
   - `deploy/public-overlay/SECURITY.md` & `deploy/public-overlay/GOVERNANCE.md`
   - `deploy/public-overlay/docker-compose.yml` (Standalone 1-click compose tanpa atribut `version` obsolete)
   - `deploy/public-overlay/.env.example`
   - `deploy/public-overlay/.gitleaks.toml`
3. **Automated Code & CI Sanitization Pipeline**:
   - Menerapkan deny-list dari `scripts/export-manifest.txt` (mempertahankan migrasi `000012` & `000013`, menghapus `000009` billing, `apps/api/internal/billing`, `apps/api/internal/superadmin`, `apps/web/src/routes/ops`, dokumen swarm internal, dan file internal seperti `sonar-project.properties` & `.github/ISSUE_TEMPLATE/qa_finding.md`).
   - Menghapus wiring billing/superadmin pada `apps/api/internal/app/app.go`, `container.go`, `internal/ingestion/handler.go` diikuti `gofmt -w apps/api`.
   - Menghapus section Pricing & Billing/Checkout (Midtrans/Stripe) pada `apps/web/src/routes/+page.svelte` dan `apps/web/src/routes/app/settings/+page.svelte`.
   - Rebranding otomatis sisa penyebutan `Tilik`/`tilik` → `Kinetiq`/`kinetiq` dan URL `agpprastyo/streampulse-mvp` → `agpprastyo/kinetiq`.
   - Transformasi CI workflows di staging:
     - `runs-on: [self-hosted, linux]` → `runs-on: ubuntu-latest`
     - `go-version: '1.23'` → `go-version-file: apps/api/go.mod` + `cache-dependency-path: apps/api/go.sum`
     - `scripts/check-coverage.sh`: mencakup `./internal/... ./tests/...`
     - Menambahkan `# gitleaks:allow` pada dummy secret `docker-compose.e2e.yml`.
4. **Pre-Push Local Verification Gate**:
   Sebelum melakukan push branch PR ke `agpprastyo/kinetiq`, script **wajib** menjalankan & meluluskan:
   - `scripts/leak-scan.sh "$STAGING"` (termasuk pengecekan zero `*.tar.gz`/`*.bak`/`*.pem`, zero `runs-on:.*self-hosted`, zero `tilik`, zero broken markdown links).
   - `gofmt -l apps/api` (harus kosong).
   - `go build ./cmd/api ./cmd/worker && go test -count=1 ./internal/...`.
   - `docker compose -f docker-compose.yml config --quiet`.
5. **Automated PR Creation to Public Repo**:
   - Saat dijalankan dengan `--push`, script mem-push hasil staging ke branch `sync/<version>` pada remote publik (`PUBLIC_REMOTE`, default `git@github.com:agpprastyo/kinetiq.git`) dan membuka Pull Request ke `master` menggunakan `gh pr create -R agpprastyo/kinetiq`.
   - Menyediakan GitHub Action manual `.github/workflows/sync-to-public.yml` (`workflow_dispatch` dengan input `version` dan `dry_run`) di repo private.

### Non-Goals
- Auto-merge ke `master` repo publik (merge tetap dilakukan manual setelah 6/6 CI di `agpprastyo/kinetiq` hijau).
- Merubah nama Go module `streampulse` di repo private (cukup menjaga kompatibilitas build & test; rename module Go bisa dilakukan terpisah bila diperlukan).

---

## 3. Technical Design

### A. Directory Structure
```text
deploy/
└── public-overlay/
    ├── .env.example
    ├── .gitleaks.toml
    ├── CODE_OF_CONDUCT.md
    ├── GOVERNANCE.md
    ├── LICENSE
    ├── README.md
    ├── SECURITY.md
    └── docker-compose.yml
scripts/
├── export-manifest.txt       # Single source of truth deny list
├── leak-scan.sh              # Enhanced leak + self-hosted runner + archive scanner
├── sync-to-public.sh         # Full end-to-end sanitizer, verifier & PR creator
└── test-sync-to-public.sh    # Automated test verifying dry-run staging passes all gates
.github/workflows/
└── sync-to-public.yml        # Manual workflow_dispatch trigger (optional push via PUBLIC_SYNC_TOKEN)
```

### B. CLI Interface (`scripts/sync-to-public.sh`)
```bash
# Dry-run (default): export ke temp dir, sanitize, overlay, jalankan semua local checks
./scripts/sync-to-public.sh --version v1.1.0

# Live sync: buka PR sync/v1.1.0 -> master di agpprastyo/kinetiq
./scripts/sync-to-public.sh --version v1.1.0 --push
```

### C. Enhanced `scripts/leak-scan.sh` Checks
Selain secret pattern existing (`MIDTRANS_SERVER_KEY`, `STRIPE_SECRET`, dll.), tambahkan validasi:
1. **Archive/Backup guard**: Fail jika ditemukan `*.tar.gz`, `*.zip`, `*.bak`, `*.dump`, atau `.env` (non-example).
2. **Self-hosted runner guard**: Fail jika ditemukan `self-hosted` di `.github/workflows/*.yml`.
3. **Internal file guard**: Fail jika ditemukan `AGENTS.md`, `HANDOFF_CONTEXT.md`, `sonar-project.properties`, `docs/MULTI_AGENT_STANDARDS.md`, `apps/api/internal/billing`, `apps/api/internal/superadmin`, atau `apps/web/src/routes/ops`.
4. **Legacy brand guard**: Fail jika ditemukan string `tilik` (case-insensitive) atau `agpprastyo/streampulse-mvp`.

---

## 4. Acceptance Criteria (Checklist)

- [ ] Folder `deploy/public-overlay/` tersedia berisi seluruh aset publik yang sinkron dengan rilis `v1.0.0` di `agpprastyo/kinetiq`.
- [ ] `scripts/export-manifest.txt` akurat (menyertakan `000009` di deny-list, TIDAK menghapus `000012` & `000013`, menghapus dokumen swarm internal & file backup).
- [ ] `./scripts/sync-to-public.sh --version v1.1.0-rc1` (dry-run) berhasil end-to-end dengan exit code `0`, melewati:
  - `scripts/leak-scan.sh` (0 leaks, 0 self-hosted runner, 0 `tilik`, 0 archive files)
  - `gofmt -l apps/api` kosong
  - `go build ./cmd/api ./cmd/worker` & `go test ./internal/...` PASS
  - `bun run build` pada `apps/web` & `bun test` pada `packages/sdk` PASS
  - `docker compose config --quiet` PASS tanpa warning
- [ ] Flag `--push` berhasil membuat branch `sync/<version>` pada repo target dan membuka Pull Request dengan ringkasan commit + source SHA.
- [ ] Workflow `.github/workflows/sync-to-public.yml` (`workflow_dispatch`) tersedia dengan default `dry_run: true`.
- [ ] Script test `scripts/test-sync-to-public.sh` tersedia dan PASS 100%.
