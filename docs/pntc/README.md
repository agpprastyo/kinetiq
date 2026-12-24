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
| Auth, 2FA, OAuth & RBAC | 14 | 16 | 30 | [auth-rbac.md](./auth-rbac.md) |
| SDK, Ingestion & Adapters | 12 | 15 | 27 | [ingestion-adapters.md](./ingestion-adapters.md) |
| Analytics, Pagination & Growth | 16 | 12 | 28 | [analytics-growth.md](./analytics-growth.md) |
| Ops, Resilience, CLI & Security | 12 | 11 | 23 | [ops-resilience.md](./ops-resilience.md) |
| **Total** | **54** | **54** | **108** | — |

## Execution Runs
- [2026-12-24-full-v1.3.0.md](./runs/2026-12-24-full-v1.3.0.md) — Full 108-case modular PNTC run against single-binary `v1.3.0`
- [2026-12-24-single-binary.md](./runs/2026-12-24-single-binary.md) — Initial 35-case smoke run against single-binary `v1.3.0`
