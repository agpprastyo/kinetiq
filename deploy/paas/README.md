# PaaS & One-Click Deployment Templates

Deploy **Kinetiq** on managed or self-hosted PaaS panels (**Coolify**, **Dokploy**, **Railway**, **Fly.io**) using the templates in this directory.

## Required Secrets & Environment Variables

Generate cryptographically random values (`openssl rand -hex 32`) for:

| Variable | Used By | Description |
| --- | --- | --- |
| `POSTGRES_PASSWORD` | `db`, `migrate`, `auth`, `api`, `worker` | Database password |
| `AUTH_INTERNAL_SECRET` | `auth`, `api`, `worker` | Shared internal HMAC/service secret |
| `BETTER_AUTH_SECRET` | `auth` | Better Auth session signing key |
| `PUBLIC_APP_URL` | `api` | Public API URL (e.g. `https://api.yourdomain.com`) |
| `AUTH_BASE_URL` | `auth` | Public Auth URL (e.g. `https://auth.yourdomain.com`) |
| `WEB_ORIGIN` | `auth`, `api` | Comma-separated dashboard origin(s) (e.g. `https://analytics.yourdomain.com`) |
| `KINETIQ_INGEST_ALIAS` | `api` | Optional neutral ingest path (e.g. `/e`) to bypass ad-blockers |

---

## 1. Coolify & Dokploy (Docker Compose)

Both **Coolify** and **Dokploy** support deploying directly from a Docker Compose file in your Git repository.

1. Create a new **Docker Compose** resource pointing to `agpprastyo/kinetiq` (or your fork) and set the compose file path to:
   ```text
   deploy/paas/docker-compose.paas.yml
   ```
2. Set the environment variables listed above in the Coolify / Dokploy UI.
3. Attach your domain(s):
   - `kinetiq-web` → port `3000` (Dashboard UI)
   - `kinetiq-api` → port `8080` (Ingestion & Analytics API, healthcheck `/readyz`)
   - `kinetiq-auth` → port `3001` (Auth service, healthcheck `/healthz`)
4. Deploy! `kinetiq-migrate` will automatically apply SQL migrations before `auth`, `api`, and `worker` start.

---

## 2. Railway

1. Create a Railway project and add **PostgreSQL** (with TimescaleDB or standard PG16) and **Redis**.
2. Add 4 services from this Git repository:
   - **Auth** (`apps/auth/Dockerfile`, port `3001`, healthcheck `/healthz`)
   - **API** (`apps/api/Dockerfile`, `target = "api"`, port `8080`, healthcheck `/readyz`)
   - **Worker** (`apps/api/Dockerfile`, `target = "worker"`)
   - **Web** (`apps/web/Dockerfile`, port `3000`, build args `VITE_API_URL` & `VITE_AUTH_URL`)
3. Copy [`railway.toml`](./railway.toml) or configure `dockerfilePath` per service and link `DATABASE_URL` + `REDIS_URL` via Railway reference variables (`${{Postgres.DATABASE_URL}}`, `${{Redis.REDIS_URL}}`).
4. Run migrations once via `kinetiq-migrate` or `migrate -path migrations/app -database "$DATABASE_URL" up`.

---

## 3. Fly.io

Use [`fly.toml`](./fly.toml) to deploy `kinetiq-api` on Fly.io:

```bash
# 1. Launch app without deploying immediately
fly launch --config deploy/paas/fly.toml --no-deploy

# 2. Attach Postgres & Redis, then set secrets
fly secrets set \
  APP_ENV=production \
  DATABASE_URL="postgres://..." \
  REDIS_URL="redis://..." \
  AUTH_BASE_URL="https://your-auth-app.fly.dev" \
  AUTH_INTERNAL_SECRET="$(openssl rand -hex 32)" \
  PUBLIC_APP_URL="https://your-api-app.fly.dev" \
  WEB_ORIGIN="https://your-web-app.fly.dev"

# 3. Deploy
fly deploy --config deploy/paas/fly.toml
```

Repeat with `apps/api/Dockerfile` (`--build-target worker`), `apps/auth/Dockerfile`, and `apps/web/Dockerfile` for the full stack.
