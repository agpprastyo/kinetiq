# Self-Hosted Quickstart Guide

This guide walks you through deploying **Kinetiq** on your own server or local machine using Docker Compose, verifying stack health, and sending your first telemetry event.

> Using **Coolify**, **Dokploy**, **Railway**, or **Fly.io**? See the **[PaaS Deployment Templates](../deploy/paas/README.md)**.

---

## Prerequisites

- **Docker** (24.0+) and **Docker Compose** (`docker compose` v2+)
- **Git**
- *(Optional)* **Bun** (1.2+) or **Node.js** (18+) to run the SDK example

---

## 1. Clone the Repository

```bash
git clone https://github.com/agpprastyo/kinetiq.git
cd kinetiq
```

---

## 2. Configure Environment Variables

Copy the example environment file:

```bash
cp .env.example .env
```

For production deployments, generate strong random secrets for `BETTER_AUTH_SECRET` and `INTERNAL_AUTH_SECRET`:

```bash
openssl rand -hex 32
```

Update `.env` with your public URLs (and your generated secrets if you prefer to manage them yourself):

```ini
# Auth Secrets (minimum 32 characters). Leave the changeme_* placeholders to
# let scripts/generate-secrets.sh create them for you.
BETTER_AUTH_SECRET=<your_generated_secret_1>
INTERNAL_AUTH_SECRET=<your_generated_secret_2>

# Public URLs (update to your domain if behind a reverse proxy)
AUTH_BASE_URL=http://localhost:3001
WEB_ORIGIN=http://localhost:3000
PUBLIC_API_URL=http://localhost:8080
PUBLIC_AUTH_URL=http://localhost:3001
```

Generate the secrets file that the stack injects with `env_file`:

```bash
./scripts/generate-secrets.sh
```

It writes `docker/secrets/env` (mode `600`, git-ignored) with `BETTER_AUTH_SECRET`, `INTERNAL_AUTH_SECRET`, `AUTH_INTERNAL_SECRET`, and `ALERT_ENCRYPTION_KEY`. Strong values already in `docker/secrets/env` or `.env` are kept; empty or `changeme_*` values are replaced with 32 random bytes. Re-running it is safe.

---

## 3. Start the Stack

Launch PostgreSQL (TimescaleDB), Redis, migrations, Auth, API, Worker, and the Web Dashboard:

```bash
docker compose up -d
```

Docker Compose will automatically:
1. Start `kinetiq-postgres` (TimescaleDB PG16) and `kinetiq-redis` (Redis 7).
2. Run `kinetiq-migrate` to apply all SQL migrations in `migrations/app/`.
3. Start `kinetiq-auth` (`:3001`), `kinetiq-api` (`:8080`), `kinetiq-worker`, and `kinetiq-web` (`:3000`).

> **Secrets:** `docker/secrets/env` is injected into `kinetiq-auth`, `kinetiq-api` and `kinetiq-worker` through compose `env_file`, so no container runs a shell entrypoint to export secrets — required because the API and worker images are distroless. The file must exist before `docker compose up`; `./scripts/generate-secrets.sh` (or `scripts/install.sh`) creates it.

---

## 4. Verify Stack Health

Run `kinetiq doctor` to verify that all services, database connections, and Redis streams are healthy:

```bash
kinetiq doctor
```

You can also check container status and HTTP health endpoints directly:

```bash
docker compose ps
curl -s http://localhost:8080/readyz
curl -s http://localhost:3001/healthz
```

---

## 5. Create Your First Project & API Key

1. Open **[http://localhost:3000](http://localhost:3000)** in your browser.
2. Complete the **First-Run Setup Wizard** (`/setup`) to create your administrator account and initial workspace.
3. Create a new project (e.g., `My App`).
4. Navigate to **Project Settings → API Keys** and copy your project key (`tlk_live_...`).

---

## 6. Send Your First Event

Test ingestion immediately using `curl`:

```bash
curl -X POST http://localhost:8080/api/v1/ingest \
  -H "Authorization: Bearer <API_KEY>" \
  -H "Content-Type: application/json" \
  -d '{
    "events": [
      {
        "event_id": "evt_quickstart_001",
        "event_name": "quickstart_test",
        "distinct_id": "user_001",
        "occurred_at": "2026-11-27T09:00:00Z",
        "properties": {
          "source": "curl"
        }
      }
    ]
  }'
```

Return to **[http://localhost:3000](http://localhost:3000)** and open the **Live Stream** or **Overview** tab—your `quickstart_test` event will appear in real time.

---

## Migrating from PostHog or Mixpanel

Import historical event exports directly into any project using the `kinetiq` CLI:

```bash
export DATABASE_URL="postgres://kinetiq:kinetiq_secure_password@localhost:5432/kinetiq?sslmode=disable"

# Validate the export file first without writing to Postgres
kinetiq import posthog ./posthog-export.jsonl --dry-run
kinetiq import mixpanel ./mixpanel-export.json --dry-run

# Import into your target project
kinetiq import posthog ./posthog-export.jsonl --project-id <PROJECT_UUID>
kinetiq import mixpanel ./mixpanel-export.json --project-id <PROJECT_UUID>
```

---

## Next Steps

- Integrate `@agpprastyo/kinetiq-sdk` into your app: [SDK & Ingestion Guide](sdk.md)
- Set up automated database backups: [Backup & Restore Guide](operations/backup-restore.md)
- Learn how to upgrade safely: [Upgrade Guide](operations/upgrade.md)
