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
     -p 15432:5432 postgres:16-alpine

   for f in migrations/app/*.up.sql; do
     docker exec -i kinetiq-pntc-pg psql -v ON_ERROR_STOP=1 -U kinetiq -d kinetiq < "$f"
   done
   ```

3. **Run `kinetiq-server` in Redis-free, Go-native auth, in-process worker mode:**
   ```bash
   mkdir -p /tmp/kinetiq-pntc-wal
   PORT=18080 \
   DATABASE_URL="postgres://kinetiq:kinetiq_pntc_pass@localhost:15432/kinetiq?sslmode=disable" \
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
  - `AUTH` — Setup & Go-Native Auth (`internal/goauth`)
  - `PROJ` — Workspace & Projects RBAC
  - `INGEST` — Zero-Build SDK & Event Ingestion (Native, Neutral Alias, PostHog, Segment)
  - `ANALYTICS` — In-Process Worker & Analytics Queries
  - `GROWTH` — Deploy Annotations & Public Share Dashboards
  - `UI` — Embedded SvelteKit UI
  - `WAL` — Redis-Free Resilience (`DiskWAL`)

## Coverage Matrix

| Area | Positive Cases | Negative Cases | Suite |
| :--- | :---: | :---: | :--- |
| Setup & Go-Native Auth | 5 | 4 | [single-binary-v1.3.0.md](./single-binary-v1.3.0.md#1-setup--go-native-auth-internalgoauth) |
| Workspace & Projects RBAC | 6 | 3 | [single-binary-v1.3.0.md](./single-binary-v1.3.0.md#2-workspace--projects-rbac) |
| Zero-Build SDK & Ingestion | 8 | 3 | [single-binary-v1.3.0.md](./single-binary-v1.3.0.md#3-zero-build-sdk--ingestion) |
| Worker, Analytics & Growth Loops | 6 | 2 | [single-binary-v1.3.0.md](./single-binary-v1.3.0.md#4-in-process-worker-analytics--growth-loops) |
| Embedded SvelteKit UI | 4 | 0 | [single-binary-v1.3.0.md](./single-binary-v1.3.0.md#5-embedded-sveltekit-ui) |
| Redis-Free Resilience (`DiskWAL`) | 1 | 0 | [single-binary-v1.3.0.md](./single-binary-v1.3.0.md#6-redis-free-resilience-diskwal) |
