## 📋 Fase 27: Self-Hosted Deployment & Operations — 1-Click Installer, Air-Gapped, Backup/Restore *(Improvement — Self-Hosted)*



Mempermudah adopsi Community Edition di lingkungan self-hosted (on-premise, air-gapped, edge) dengan deployment 1-click dan operasi hari-ke-2 (backup/restore/upgrade) yang andal. Spesifikasi detail: [`docs/plans/FASE_27_SPECIFICATION.md`](file:///home/agprastyo/orca/workspaces/streampulse-mvp/project-manager/docs/plans/FASE_27_SPECIFICATION.md).

- [ ] **1. 1-Click Installer & Bootstrap Wizard**: `install.sh` (Linux/macOS), web `/setup` first-run wizard, preflight checks.
- [ ] **2. Reverse Proxy & TLS Terintegrasi**: Profil `docker-compose.tls.yml` (Caddy auto-LE / Nginx+certbot), custom cert mount, HSTS.
- [ ] **3. Backup & Restore Terstandarisasi**: `kinetiq backup`/`restore` CLI, checksum validation, dry-run, scheduled backup sidecar.
- [ ] **4. Air-Gapped / Offline Deployment**: Bundle image tarball + manifest digest, `install.sh --offline`.
- [ ] **5. Health Check & Auto-Update Notifier**: `/healthz`, `/readyz`, opt-in update banner (no auto-apply).

---

