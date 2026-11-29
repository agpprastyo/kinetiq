# Upgrade Guide

This guide describes how to upgrade a self-hosted **Kinetiq** deployment to a newer release without losing data.

---

## 1. Pre-Upgrade Backup

Always take a PostgreSQL backup before upgrading:

```bash
./scripts/backup-postgres.sh --local-dir /var/backups/kinetiq
```

---

## 2. Pull Latest Changes & Rebuild

```bash
# 1. Pull the latest repository changes (or checkout a specific release tag)
git fetch origin master
git pull origin master

# 2. Generate/refresh the secrets env_file (idempotent, keeps existing secrets)
./scripts/generate-secrets.sh

# 3. Pull updated base images and rebuild service containers
docker compose pull
docker compose up -d --build
```

Persistent data is stored in Docker volumes (`kinetiq_postgres_data`, `kinetiq_redis_data`), so your database and Redis state are preserved across container recreations.

### Migrating from the `kinetiq_secrets` volume

Earlier releases generated auth secrets inside the `kinetiq_secrets` Docker volume via the `kinetiq-init` service. Secrets now live in `docker/secrets/env` and are injected with compose `env_file` (the API and worker images are distroless, so no shell entrypoint can export them). Before upgrading an existing install, copy the current secrets out of the volume so sessions stay valid:

```bash
mkdir -p docker/secrets
docker run --rm -v kinetiq_secrets:/s alpine:3.20 cat /s/env > docker/secrets/env
chmod 600 docker/secrets/env
```

If you never used `kinetiq-init`, just run `./scripts/generate-secrets.sh`. Once migrated, the `kinetiq_secrets` volume is no longer used and can be removed with `docker volume rm kinetiq_secrets`.

---

## 3. Database Migrations

When `docker compose up -d` runs, the `kinetiq-migrate` service automatically applies any new SQL migrations in `migrations/app/` before `kinetiq-auth`, `kinetiq-api`, and `kinetiq-web` start.

To inspect migration logs:

```bash
docker compose logs kinetiq-migrate
```

---

## 4. Post-Upgrade Verification

Verify that all services are healthy:

```bash
kinetiq doctor
docker compose ps
curl -s http://localhost:8080/readyz
```

---

## 5. Rollback Procedure

If an upgrade encounters an issue:

1. Stop the updated containers:
   ```bash
   docker compose down
   ```
2. Checkout the previous git tag or commit:
   ```bash
   git checkout <previous-tag-or-commit>
   ```
3. If a migration changed the schema, restore your pre-upgrade database backup:
   ```bash
   docker compose up -d kinetiq-db
   ./scripts/restore-postgres.sh --file /var/backups/kinetiq/<backup-file>.dump
   ```
4. Start the remaining services:
   ```bash
   docker compose up -d --build
   ```
