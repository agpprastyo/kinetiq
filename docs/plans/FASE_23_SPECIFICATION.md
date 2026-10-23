# PRD & Technical Specification: Fase 23 — Public Repository Provisioning & 1-Click Open-Source Release

> **Template Reference**: Standard Feature & Release PRD (`docs/templates/PRD_FEATURE_TEMPLATE.md`)  
> **Target Release / Fase**: Fase 23 (Public Release Launch)  
> **Owner (PM)**: `project-manager`  
> **Target Worktree**: `project-manager` / `docs` / `Core Dev`  
> **Status**: `Backlog / Specs` ➔ `Todo`  
> **Priority**: `P0-Blocker` (Release Launch)  

---

## 1. Overview & Context

### Summary & Background
Setelah Fase 21 (Rebranding ke **Kinetiq** & Decoupling Dokumentasi) dan Fase 22 (Sanitasi Source Code & Pemisahan Codebase Mandiri) selesai, langkah puncak adalah mempublikasikan **Kinetiq Community Edition** ke panggung open-source global.

Fase ini berfokus pada:
1. **Inisialisasi Repository Publik Baru (`agpprastyo/kinetiq`)** di GitHub dengan *clean git history* (tanpa membawa commit history lama monorepo monolitik yang berpotensi memuat log audit, secret, atau kode enterprise internal).
2. **Interactive World-Class README & OSS Assets**: Logo Kinetiq SVG, interactive badges, GIF quick-tour, arsitektur diagram sistem (Mermaid/SVG), perbandingan fitur vs PostHog/Mixpanel, dan panduan kontribusi (`CONTRIBUTING.md`).
3. **Automated Docker Image Release Workflow (`.github/workflows/release-images.yml`)**: Publikasi Docker image resmi ke GitHub Container Registry (`ghcr.io/agpprastyo/kinetiq-api`, `ghcr.io/agpprastyo/kinetiq-worker`, `ghcr.io/agpprastyo/kinetiq-auth`, `ghcr.io/agpprastyo/kinetiq-web`).
4. **Official GitHub Release v1.0.0**: Tagging rilis publik perdana lengkap dengan Release Notes, 1-Click `docker-compose.yml`, dan panduan instalasi 60 detik.

### Current Experience & Friction
- Saat ini project hanya berada di repo monorepo privat `agpprastyo/streampulse-mvp`.
- Belum ada identitas publik, Docker image ter-publish di container registry, atau repo open-source yang dapat di-`git clone` oleh publik secara langsung.
- Tanpa setup otomatisasi release, proses update ke repo publik di masa mendatang akan rawan error manusiawi (*human error*).

---

## 2. Target Users & Jobs to be Done
- **Global Open-Source Community**: Developer, startup founder, dan data engineer yang membutuhkan engine analitik mandiri cepat, ringan, dan tanpa lock-in cloud.
- **Self-Hosters**: Pengguna yang ingin menjalankan Kinetiq dengan 1 perintah: `curl -fsSL https://get.kinetiq.dev | bash` atau `docker compose up -d`.
- **Maintainers**: Core team Kinetiq yang ingin melakukan rilis versi baru secara aman melalui automated GitHub Actions tag-driven release.
- **User Job**: When I discover Kinetiq on GitHub, I want a stunning, informative README and a dead-simple 1-Click Docker Compose setup with pre-built GHCR images, so that I can spin up my own private event telemetry engine in under 60 seconds.

---

## 3. Goals & Non-Goals

### Goals
1. **Public Repository Initial Commit (`agpprastyo/kinetiq`)**:
   - Provisioning repo publik baru di bawah akun `agpprastyo`.
   - Mengambil artefak hasil sanitasi dari Fase 22 (`dist/kinetiq-self-hosted`).
   - Melakukan `git init` segar dengan initial commit: `feat: initial release of Kinetiq Community Edition v1.0.0`.
   - Setup default branch `main`, branch protection, labels, dan Issue/PR templates (`.github/ISSUE_TEMPLATE/`).
2. **Stunning Open-Source README & Media**:
   - High-contrast visual header dengan logo **Kinetiq** & tagline: *"The Lightweight, Ultra-Fast Open-Source Event Telemetry & Product Analytics Engine"*.
   - Status Badges: License (Apache 2.0 / MIT), Go Version, Bun Version, Docker Pulls, GitHub Stars.
   - Quick Benchmark Matrix: Throughput EPS vs Resource Footprint (Kinetiq vs PostHog / Mixpanel).
   - 60-Second Quickstart Guide:
     ```bash
     curl -O https://raw.githubusercontent.com/agpprastyo/kinetiq/main/docker-compose.yml
     docker compose up -d
     ```
3. **Automated Multi-Arch Container Release Pipeline (`.github/workflows/docker-publish.yml`)**:
   - Trigger otomatis saat tag `v*` di-push ke repository publik.
   - Build multi-arch (`linux/amd64`, `linux/arm64`) menggunakan Docker Buildx.
   - Publish ke GitHub Packages:
     - `ghcr.io/agpprastyo/kinetiq-api:latest` / `:v1.0.0`
     - `ghcr.io/agpprastyo/kinetiq-worker:latest` / `:v1.0.0`
     - `ghcr.io/agpprastyo/kinetiq-auth:latest` / `:v1.0.0`
     - `ghcr.io/agpprastyo/kinetiq-web:latest` / `:v1.0.0`
4. **Formal GitHub Release Tag v1.0.0**:
   - Pembuatan rilis formal di GitHub Releases dengan changelog, asset zip source code, dan file `docker-compose.yml` terlampir.

### Non-Goals (Out of Scope)
- Membuka kode Monorepo SaaS internal `streampulse-mvp` ke publik (repo monorepo tetap privat).
- Setup sinkronisasi dua arah (two-way sync) otomatis dari repo publik kembali ke privat (perubahan upstream akan selalu di-push secara terkendali via sanitization script Fase 22).

---

## 4. Technical Architecture & Workflows

### A. Repository Provisioning Pipeline (`scripts/provision-public-repo.sh`)
```mermaid
flowchart TD
    A[Monorepo Upstream master] -->|scripts/export-self-hosted.sh| B[Sanitized Staging Directory: dist/kinetiq-self-hosted]
    B -->|scripts/test-self-hosted-distribution.sh| C{Verification Gate}
    C -->|FAIL| D[Halt Release & Fix Ingestion/Build Seams]
    C -->|PASS 100%| E[Initialize Clean Git Repo in Staging]
    E -->|Create agpprastyo/kinetiq via gh repo create| F[GitHub Remote: origin main]
    F -->|git push -u origin main --force| G[Live Public Repository]
    G -->|git tag v1.0.0 && git push origin v1.0.0| H[Trigger GHCR Build & GitHub Release]
```

### B. Standard Open-Source Governance Files
Repo publik harus menyertakan kelengkapan open-source profesional:
- `LICENSE`: Apache License 2.0 (atau MIT).
- `README.md`: Panduan lengkap, arsitektur, quickstart, screenshot/GIF dashboard.
- `CONTRIBUTING.md`: Panduan kontribusi kode, cara menjalankan local dev environment (`bun run dev`, `go run ./cmd/api`).
- `SECURITY.md`: Prosedur pelaporan kerentanan keamanan secara bertanggung jawab.
- `docker-compose.yml`: Menggunakan image pre-built dari `ghcr.io/agpprastyo/kinetiq-*` sehingga pengguna tidak perlu build dari Dockerfile lokal jika hanya ingin mencoba.
- `docker-compose.dev.yml`: Konfigurasi compose untuk developer yang ingin build dari source code lokal.

### C. GitHub Actions Workflow Spec (`.github/workflows/docker-publish.yml`)
```yaml
name: Publish Docker Images

on:
  push:
    tags:
      - 'v*.*.*'

permissions:
  contents: read
  packages: write

jobs:
  build-and-push:
    runs-on: ubuntu-latest
    strategy:
      matrix:
        include:
          - service: api
            context: apps/api
            dockerfile: apps/api/Dockerfile
            image: ghcr.io/agpprastyo/kinetiq-api
          - service: auth
            context: apps/auth
            dockerfile: apps/auth/Dockerfile
            image: ghcr.io/agpprastyo/kinetiq-auth
          - service: web
            context: apps/web
            dockerfile: apps/web/Dockerfile
            image: ghcr.io/agpprastyo/kinetiq-web
    steps:
      - uses: actions/checkout@v4
      - uses: docker/setup-buildx-action@v3
      - uses: docker/login-action@v3
        with:
          registry: ghcr.io
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}
      - uses: docker/build-push-action@v5
        with:
          context: ${{ matrix.context }}
          file: ${{ matrix.dockerfile }}
          push: true
          tags: |
            ${{ matrix.image }}:latest
            ${{ matrix.image }}:${{ github.ref_name }}
```

---

## 5. Implementation Roadmap for Phase 23

| Sub-Task | Pelaksana | Output Utama |
| :--- | :--- | :--- |
| **23.1 Template OSS & README** | `docs` / `project-manager` | `README.md`, `CONTRIBUTING.md`, `LICENSE`, `SECURITY.md`. |
| **23.2 Provisioning Script** | `Core Dev` | `scripts/provision-public-repo.sh` untuk automated push ke repo baru. |
| **23.3 CI/CD Actions Workflow** | `Core Dev` | `.github/workflows/docker-publish.yml` & test build multi-image. |
| **23.4 v1.0.0 Public Launch** | `project-manager` | Pembuatan GitHub Release v1.0.0 resmi dan pengumuman komunitas. |

---

## 6. Acceptance Criteria (Checklist)

- [ ] Repository publik `agpprastyo/kinetiq` berhasil dibuat di GitHub dengan visibilitas `Public`.
- [ ] Git commit history pada repo publik bersih (initial commit tunggal tanpa commit history rahasia masa lalu).
- [ ] File `README.md` berstandar tinggi: memuat badges, value proposition, quickstart 60 detik, dan arsitektur visual.
- [ ] File governance lengkap: `LICENSE`, `CONTRIBUTING.md`, `SECURITY.md`, dan Issue/PR templates.
- [ ] File `docker-compose.yml` di repo publik berhasil menjalankan seluruh stack Kinetiq dalam satu perintah (`docker compose up -d`).
- [ ] GitHub Actions workflow terpasang untuk build dan push Docker image ke GHCR saat ada tag rilis baru.
- [ ] GitHub Release `v1.0.0` dibuat secara resmi dengan Release Notes yang informatif.
