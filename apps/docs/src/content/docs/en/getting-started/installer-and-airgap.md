---
title: 1-Click Installer, Air-Gapped & Backup CLI
description: Self-hosted install via install.sh, offline (air-gapped) deployment, Caddy TLS, container healthchecks, and kinetiq backup/restore.
---

**Phase 27** (Issue #99) simplifies deployment and day-2 operations for self-hosted Kinetiq.

## 1-Click Installer (`scripts/install.sh`)

```bash
./scripts/install.sh
```

What it does:

1. Detects the runtime: Docker, falling back to Podman (fails if neither exists).
2. Preflight: ≥ 20GB free disk, ≥ 2GB RAM (`/proc/meminfo`), ports `80`, `443`, `8080` must be free.
3. `compose pull` (online) or `load -i <bundle>` (offline).
4. Creates `.env` from `.env.example` if missing.
5. `compose up -d`, then open `http://localhost` to finish the [Setup Wizard](/en/getting-started/setup-wizard/).

> [!TIP]
> For deeper diagnostics before/after install, run [`kinetiq doctor`](/en/getting-started/doctor/).

## Air-Gapped (Offline) Deployment

On an internet-connected machine:

```bash
./scripts/export-offline-bundle.sh v1.0.0
# -> kinetiq-offline-bundle-v1.0.0.tar + kinetiq-offline-bundle-v1.0.0.tar.sha256
```

The bundle contains the `api`, `auth`, `web`, and `worker` images from `ghcr.io/agpprastyo/streampulse-mvp`. Copy both files to the target host, then:

```bash
sha256sum -c kinetiq-offline-bundle-v1.0.0.tar.sha256
./scripts/install.sh --offline kinetiq-offline-bundle-v1.0.0.tar
```

For an internal registry, `docker load` the bundle, then `docker tag`/`docker push` to your mirror.

## TLS with Caddy (Optional)

`deploy/tls/docker-compose.tls.yml` runs Caddy 2.8 on ports 80/443 with automatic Let's Encrypt certificates and an HSTS header. Set `PUBLIC_URL` (domain), then:

```bash
docker compose -f docker-compose.yml -f deploy/tls/docker-compose.tls.yml up -d
```

For an internal CA / air-gapped setup, edit `deploy/tls/Caddyfile` to use `tls /path/cert.pem /path/key.pem` and mount the certificates into the container.

## Container Healthchecks

`docker-compose.healthcheck.yml` adds healthchecks: `api` calls `/healthz`, `worker` checks the process is running. The API also exposes `/readyz` (DB & Redis checks) for Kubernetes probes.

```bash
docker compose -f docker-compose.yml -f docker-compose.healthcheck.yml up -d
```

## `kinetiq backup` / `kinetiq restore`

```bash
kinetiq backup            # -> kinetiq-backup-<YYYYMMDD-HHMMSS>.tar.gz + SHA256
kinetiq restore <file>    # checksum validation (dry-run)
```

> [!CAUTION]
> In the current build `kinetiq backup` only archives `.env`, and `kinetiq restore` only prints the checksum (`--apply` mode is not implemented yet). For database backup/restore use `scripts/backup-postgres.sh` / `scripts/restore-postgres.sh` — see [Monitoring, Backup & DR](/en/getting-started/observability-and-dr/). Archives contain secrets; store them with restricted permissions.
