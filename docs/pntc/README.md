# Kinetiq CE — Positive & Negative Test Cases (PNTC)

This directory contains structured **Positive & Negative Test Cases (PNTC)** and execution run reports for **Kinetiq CE** in **Single-Binary Go-Native Mode** (`kinetiq-server --with-worker`).

## How to Run PNTC on Single-Binary Mode

1. **Build the single binary with embedded SvelteKit UI:**
   ```bash
   make build-single-binary
   ```

2. **Start an isolated PostgreSQL 16 instance and apply migrations:**
   ```bash
   docker run -d --rm --name kinetiq-pntc-pg \
     -e POSTGRES_USER=kinetiq \
     -e POSTGRES_PASSWORD=kinetiq_pntc_pass \
     -e POSTGRES_DB=kinetiq \
     -p 15433:5432 postgres:16-alpine

   for f in migrations/app/*.up.sql; do
     docker exec -i kinetiq-pntc-pg psql -v ON_ERROR_STOP=1 -U kinetiq -d kinetiq < "$f"
   done
   ```

3. **Run `kinetiq-server` in Redis-free, Go-native auth, in-process worker mode:**
   ```bash
   mkdir -p /tmp/kinetiq-pntc-wal
   PORT=18081 \
   DATABASE_URL="postgres://kinetiq:kinetiq_pntc_pass@localhost:15433/kinetiq?sslmode=disable" \
   REDIS_URL="" \
   KINETIQ_AUTH_MODE=native \
   KINETIQ_WITH_WORKER=true \
   KINETIQ_WAL_DIR=/tmp/kinetiq-pntc-wal \
   KINETIQ_INGEST_ALIAS=/e \
   BETTER_AUTH_SECRET="$(openssl rand -hex 32)" \
   ./bin/kinetiq-server --with-worker
   ```

## ID Convention

Test case IDs follow `PNTC-<AREA>-<P|N><NN>`:
- `P` = Positive test case (expected success / `2xx`)
- `N` = Negative test case (expected rejection / `4xx`)
- Areas:
  - `AUTH` / `RBAC` — Setup, Go-Native Auth (`internal/goauth`), 2FA/TOTP, OAuth Gating & Multi-Tenant RBAC
  - `INGEST` — Zero-Build SDK & Event Ingestion (Native, Neutral Alias, PostHog, Segment)
  - `ANALYTICS` / `PROJ` / `GROWTH` — Analytics Queries, Project Pagination, Funnels/Retention & Growth Loops
  - `UI` / `WAL` / `OPS` / `CLI` / `SEC` — Embedded UI, Redis-Free `DiskWAL`, Health/DLQ, CLI & Security

## Coverage Matrix

| Module | Positive Cases | Negative Cases | Total | Suite |
| :--- | :---: | :---: | :---: | :--- |
| Auth, 2FA, OAuth & RBAC | 27 | 26 | 53 | [auth-rbac.md](./auth-rbac.md) |
| SDK, Ingestion & Adapters | 21 | 23 | 44 | [ingestion-adapters.md](./ingestion-adapters.md) |
| Analytics, Pagination & Growth | 28 | 18 | 46 | [analytics-growth.md](./analytics-growth.md) |
| Ops, Resilience, CLI & Security | 20 | 14 | 34 | [ops-resilience.md](./ops-resilience.md) |
| Web UI & Playwright E2E | 23 | 11 | 34 | [web-ui-e2e.md](./web-ui-e2e.md) |
| **Total** | **119** | **92** | **211** | — |

## How to Run Playwright E2E

```bash
cd apps/web
E2E_BASE_URL="http://localhost:18082" E2E_API_URL="http://localhost:18082" bunx playwright test
```

## How to Run High-Risk PNTC Automation

```bash
E2E_BASE_URL="http://localhost:18085" \
DATABASE_URL="postgres://kinetiq:kinetiq_pntc_pass@localhost:15435/kinetiq?sslmode=disable" \
bun run scripts/pntc-high-risk.ts
```

## Execution Runs
- [2026-12-25-high-risk-v1.3.0.md](./runs/2026-12-25-high-risk-v1.3.0.md) — Automated 4 high-risk areas (2FA/TOTP, RBAC/IDOR, adapters/ingestion, DiskWAL/DLQ) against single-binary `v1.3.0` (24/25 passed)
- [2026-12-25-full-v1.3.0.md](./runs/2026-12-25-full-v1.3.0.md) — Full 211-case PNTC + Playwright E2E run against single-binary `v1.3.0`
- [2026-12-24-full-v1.3.0.md](./runs/2026-12-24-full-v1.3.0.md) — Full 108-case modular PNTC run against single-binary `v1.3.0`
- [2026-12-24-single-binary.md](./runs/2026-12-24-single-binary.md) — Initial 35-case smoke run against single-binary `v1.3.0`
