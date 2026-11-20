---
title: Installer 1-Klik, Air-Gapped & Backup CLI
description: Instalasi self-hosted via install.sh, deployment offline (air-gapped), TLS Caddy, healthcheck container, dan kinetiq backup/restore.
---

**Fase 27** (Issue #99) menyederhanakan deployment dan operasi hari-ke-2 Kinetiq self-hosted.

## Installer 1-Klik (`scripts/install.sh`)

```bash
./scripts/install.sh
```

Langkah yang dijalankan:

1. Deteksi runtime: Docker, fallback ke Podman (gagal bila keduanya tidak ada).
2. Preflight: disk kosong ≥ 20GB, RAM ≥ 2GB (`/proc/meminfo`), port `80`, `443`, `8080` harus bebas.
3. `compose pull` (online) atau `load -i <bundle>` (offline).
4. Membuat `.env` dari `.env.example` bila belum ada.
5. `compose up -d`, lalu buka `http://localhost` untuk menyelesaikan [Setup Wizard](/getting-started/setup-wizard/).

> [!TIP]
> Untuk diagnostik lebih lengkap sebelum/sesudah instalasi, jalankan [`kinetiq doctor`](/getting-started/doctor/).

## Deployment Air-Gapped (Offline)

Di mesin yang terhubung internet:

```bash
./scripts/export-offline-bundle.sh v1.0.0
# -> kinetiq-offline-bundle-v1.0.0.tar + kinetiq-offline-bundle-v1.0.0.tar.sha256
```

Bundle berisi image `api`, `auth`, `web`, dan `worker` dari `ghcr.io/agpprastyo/streampulse-mvp`. Pindahkan kedua file ke host target, lalu:

```bash
sha256sum -c kinetiq-offline-bundle-v1.0.0.tar.sha256
./scripts/install.sh --offline kinetiq-offline-bundle-v1.0.0.tar
```

Untuk registry internal, `docker load` bundle lalu `docker tag`/`docker push` ke mirror Anda.

## TLS dengan Caddy (Opsional)

`deploy/tls/docker-compose.tls.yml` menjalankan Caddy 2.8 di port 80/443 dengan sertifikat Let's Encrypt otomatis dan header HSTS. Set `PUBLIC_URL` (domain) lalu:

```bash
docker compose -f docker-compose.yml -f deploy/tls/docker-compose.tls.yml up -d
```

Untuk CA internal/air-gapped, ubah `deploy/tls/Caddyfile` agar memakai `tls /path/cert.pem /path/key.pem` dan mount sertifikat ke container.

## Healthcheck Container

`docker-compose.healthcheck.yml` menambahkan healthcheck: `api` memanggil `/healthz`, `worker` memeriksa proses berjalan. API juga menyediakan `/readyz` (cek DB & Redis) untuk probe Kubernetes.

```bash
docker compose -f docker-compose.yml -f docker-compose.healthcheck.yml up -d
```

## `kinetiq backup` / `kinetiq restore`

```bash
kinetiq backup            # -> kinetiq-backup-<YYYYMMDD-HHMMSS>.tar.gz + SHA256
kinetiq restore <file>    # validasi checksum (dry-run)
```

> [!CAUTION]
> Pada build saat ini `kinetiq backup` hanya mengarsipkan `.env`, dan `kinetiq restore` hanya menampilkan checksum (mode `--apply` belum diimplementasikan). Untuk backup/restore database gunakan `scripts/backup-postgres.sh` / `scripts/restore-postgres.sh` — lihat [Monitoring, Backup & DR](/getting-started/observability-and-dr/). Arsip berisi rahasia; simpan dengan izin terbatas.
