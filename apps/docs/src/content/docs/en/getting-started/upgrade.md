---
title: In-Place Upgrade (kinetiq upgrade)
description: Run safe self-hosted upgrades with a pre-migration snapshot, dry-run, health verification, and automatic rollback.
---

The **`kinetiq upgrade`** command safely applies pending database migrations (`migrations/app/*.up.sql`) on a running self-hosted installation (Issue #145).

```bash
kinetiq upgrade [--dry-run] [--skip-health]
```

Run it from the **repository root** (the `migrations/app`, `CHANGELOG.md`, and `kinetiq-snapshots/` paths are fixed relative to the working directory).

| Flag / Env | Description |
| :--- | :--- |
| `--dry-run` | Only prints current version, target, release notes, and the migrations that would run. Takes **no** snapshot and changes nothing |
| `--skip-health` | Skip the `/healthz` and `/readyz` verification after migrating |
| `DATABASE_URL` | Required. Database to upgrade |
| `API_BASE_URL` | API URL used for health checks (default `http://localhost:8080`) |

---

## Execution Flow

1. **Read** the current schema version from `schema_migrations`. If `dirty`, it aborts and asks for manual repair (`migrate force <version>`). If the database version is newer than the target, the upgrade is refused (no downgrades).
2. **Print** current vs target version (pending migration count) and the latest release notes excerpt from `CHANGELOG.md`. With nothing pending: `Already up to date.`
3. **Dry-run** stops here, listing the migrations that would be applied.
4. **Pre-migration snapshot**: `pg_dump -Fc` to `kinetiq-snapshots/pre-upgrade-<YYYYMMDD-HHMMSS>/db.dump` plus a copy of `.env` (file mode `0600`, directory `0700`). If the snapshot fails, the upgrade aborts before any change. `pg_dump` is resolved from fixed system paths (`/usr/bin`, `/usr/local/bin`, `/opt/homebrew/bin`, `/usr/lib/postgresql/15|16/bin`), not `PATH`.
5. **Apply migrations** in order; each one marks the schema `dirty` and clears it on success.
6. **Health verification**: polls `/healthz` and `/readyz` until HTTP `200` (10 attempts, 3 s apart).
7. On success: `Upgrade complete: schema <old> -> <new>.`

## Rollback

If a migration or the health check fails, the runner automatically executes the `*.down.sql` files of the already-applied migrations (reverse order) and resets the schema version. If a migration has no down file, automatic rollback stops and you must restore from the snapshot. The full restore command is always printed:

```bash
pg_restore --clean --if-exists -d "$DATABASE_URL" kinetiq-snapshots/pre-upgrade-<timestamp>/db.dump
```

> [!CAUTION]
> `pg_restore --clean` drops existing objects before restoring. Verify the target and stop the API/worker first.

> [!TIP]
> Always run `kinetiq upgrade --dry-run` first. Keep `kinetiq-snapshots/` out of git (it contains a database dump and `.env`).
