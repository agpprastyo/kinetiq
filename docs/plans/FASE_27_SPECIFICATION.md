# Technical Specification & PRD: Fase 27 — Self-Hosted Deployment & Operations (1-Click + Air-Gapped)

**Status**: DRAFT / APPROVED FOR ROADMAP
**Author**: Project Manager Agent
**Target Delivery**: Kinetiq Self-Hosted v1.1.0 (Community Edition)
**Related Epics**: Fase 22 (Sanitization), Fase 25 (Dual-Repo Governance), Fase 24 (Observability)

---

## 1. Executive Summary & Objective

Mempermudah adopsi Kinetiq Community Edition di lingkungan self-hosted (on-premise, air-gapped, edge) dengan pengalaman deployment 1-click dan operasi hari-ke-2 (backup/restore/upgrade) yang andal. Fase ini fokus murni pada **Deployment & Operasi** tanpa menambah kapabilitas fitur analitik baru.

## 2. Core Pillars

### 2.1 1-Click Installer & Bootstrap Wizard
- Script `install.sh` (Linux/macOS) yang mendeteksi Docker/Podman, generate `.env`, dan menjalankan `docker compose up -d`.
- Web Bootstrap Wizard pada first-run (`/setup`): buat admin pertama, konfigurasi timezone, domain, SMTP opsional.
- Validasi preflight: cek port 80/443, disk space >= 20GB, RAM >= 2GB.

### 2.2 Reverse Proxy & TLS Terintegrasi
- Profil compose opsional `docker-compose.tls.yml` dengan Caddy (auto Let's Encrypt) atau Nginx + certbot.
- Dukungan custom certificate mount (air-gapped / internal CA).
- HSTS, secure cookies, CSRF trusted origins otomatis dari `PUBLIC_URL`.

### 2.3 Backup & Restore Terstandarisasi
- `kinetiq backup` CLI (dump Postgres/TimescaleDB + Redis snapshot + volume uploads) ke tar.gz.
- `kinetiq restore <file>` dengan validasi checksum & dry-run.
- Scheduled backup via cron sidecar (opsional) ke lokal/S3-compatible.

### 2.4 Air-Gapped / Offline Deployment
- Bundle image tarball (`kinetiq-offline-bundle-vX.Y.Z.tar`) + manifest digest.
- `install.sh --offline <bundle>` tanpa internet.
- Dokumentasi mirror registry internal.

### 2.5 Health Check & Auto-Update
- `/healthz`, `/readyz` (DB, Redis, stream lag) untuk k8s/docker healthcheck.
- Opt-in auto-update notifier (cek GitHub Releases, tampilkan banner di /ops-style admin) — tidak auto-apply.

## 3. Non-Goals
- Helm chart production-grade (Fase 28).
- High-availability multi-node (Fase 28).

## 4. Acceptance Criteria
- [ ] `install.sh` sukses dari nol di Ubuntu 22.04/24.04 & macOS dalam < 5 menit.
- [ ] Bootstrap wizard membuat admin & instance berjalan tanpa edit manual `.env`.
- [ ] Backup+restore roundtrip terverifikasi (data integritas 100%).
- [ ] Offline bundle install sukses tanpa network.
- [ ] Health endpoints lulus docker healthcheck.
- [ ] Zero regression test suite.