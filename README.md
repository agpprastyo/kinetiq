# StreamPulse — Real-Time Product Analytics Platform (MVP)

StreamPulse is a lightweight, real-time product analytics engine built for developers. Applications push product events (e.g., `page_view`, `sign_up`, `checkout`) via HTTP, StreamPulse enqueues them into Redis Streams, an asynchronous worker pool persists them idempotently into PostgreSQL, and users inspect real-time volume, top events, and conversion funnels via a responsive web dashboard.

---

## Architecture Overview

```mermaid
flowchart TD
    Client["Client Apps / cURL / SDKs"] -->|"POST /api/v1/ingest (Bearer API Key)"| API["API Service (Go Fiber :8080)"]
    Web["Web Dashboard (SvelteKit 5 :5173)"] -->|"Session Cookie"| API
    Web -->|"Better Auth Client"| Auth["Auth Service (Bun/Hono :3001)"]
    API -->|"POST /internal/session/introspect"| Auth

    API -->|"XADD (events:stream)"| Redis[("Redis 7 (Streams + Cache :6379)")]
    Worker["Worker Daemon (Go Consumer)"] -->|"XREADGROUP / XACK"| Redis
    Worker -->|"ON CONFLICT DO NOTHING"| Postgres[("PostgreSQL 16 (:5432)")]

    API -->|"Cache-Aside (analytics:project:...)"| Redis
    API -->|"Aggregations (Summary, Volume, Funnel)"| Postgres
```

### Component Roles & Seams
- **`apps/web` (SvelteKit 5 + TypeScript)**: Developer dashboard running on `:5173`. Features user authentication via Better Auth, project management with one-time API key display, real-time KPI cards, volume time-series charts, top events table, and step-by-step conversion funnel analyzer.
- **`apps/auth` (Bun + Hono + Better Auth)**: Authentication service running on `:3001`. Manages credentials, sessions, and provides secure private session introspection (`POST /internal/session/introspect`) protected by constant-time secret matching (`X-Internal-Auth`).
- **`apps/api` (Go + Fiber + sqlc)**: High-performance API backend running on `:8080`. Authenticates incoming events using fast cached SHA-256 API key lookup, enqueues raw events directly into Redis Streams (`events:stream`), and serves cached analytics queries.
- **`apps/api/cmd/worker` (Go Stream Consumer)**: Asynchronous daemon that reads from `events:stream` via Redis consumer groups, validates payload schemas, batches inserts idempotently into PostgreSQL, re-delivers stalled pending messages on crash/restart, and dead-letters malformed or permanently failing messages.
- **`PostgreSQL 16`**: Relational store for users, accounts, sessions, projects, hashed API keys, and partitioned/indexed events.
- **`Redis 7`**: In-memory message broker (Redis Streams) for backpressure buffering, API key verification cache, and analytics Cache-Aside query caching.

---

## Quickstart & Local Setup

### Prerequisites
- [Docker](https://docs.docker.com/get-docker/) & Docker Compose
- [Go 1.23+](https://golang.org/dl/)
- [Bun 1.1+](https://bun.sh/)
- `migrate` CLI (`go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest`)

### 1. Clone & Setup Environment
```bash
git clone https://github.com/agpprastyo/streampulse-mvp.git
cd streampulse-mvp

# Copy root environment configuration
cp .env.example .env
```

### 2. Start Infrastructure & Run Migrations
```bash
# Launch PostgreSQL (5432) and Redis (6379)
make infra-up

# Execute database schema migrations
make migrate-up
```

### 3. Launch Services

In separate terminal tabs:

**Terminal 1 — Auth Service**:
```bash
cd apps/auth
bun install
bun run src/index.ts
# Running on http://localhost:3001
```

**Terminal 2 — API Server**:
```bash
cd apps/api
go run cmd/api/main.go
# Running on http://localhost:8080
```

**Terminal 3 — Background Worker**:
```bash
cd apps/api
go run cmd/worker/main.go
# Consuming from events:stream
```

**Terminal 4 — Web Dashboard**:
```bash
cd apps/web
bun install
bun run dev
# Running on http://localhost:5173
```

---

## Demo Credentials & Seed Data

For local testing and evaluation, a pre-configured demo account or seed script can be used:

### Option A: Create Account via Web UI
1. Navigate to `http://localhost:5173/signup`.
2. Register with:
   - **Name**: `Demo Developer`
   - **Email**: `demo@streampulse.dev`
   - **Password**: `Streampulse123!`
3. Create your first project to obtain a live Project API Key (e.g., `sp_live_...`).

### Option B: Programmatic Test Seed
Run the automated seed tool to instantly generate a project and test credentials:
```bash
make loadtest-seed
# Outputs: PROJECT_ID, API_KEY, and session COOKIE in loadtest/.env.loadtest
```

---

## API Examples & Ingestion Guide

### Ingest Single Event
```bash
curl -X POST http://localhost:8080/api/v1/ingest \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <YOUR_API_KEY>" \
  -d '{
    "event_id": "evt_01J7K3X19AB4Z",
    "event_name": "button_click",
    "distinct_id": "user_42",
    "properties": {
      "page": "/pricing",
      "button": "start_trial",
      "plan": "pro"
    }
  }'
```
**Response (202 Accepted)**:
```json
{
  "success": true,
  "data": {
    "status": "accepted",
    "accepted": 1,
    "rejected": 0
  }
}
```

### Ingest Batch Events (up to 100 events)
```bash
curl -X POST http://localhost:8080/api/v1/ingest \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <YOUR_API_KEY>" \
  -d '{
    "events": [
      {
        "event_id": "evt_batch_01",
        "event_name": "pageview",
        "distinct_id": "user_101",
        "properties": { "path": "/home" }
      },
      {
        "event_id": "evt_batch_02",
        "event_name": "checkout_completed",
        "distinct_id": "user_101",
        "properties": { "amount": 250000, "currency": "IDR" }
      }
    ]
  }'
```

### Inspect Analytics Queries (Protected by Session Cookie)
```bash
# Analytics Summary
curl -s "http://localhost:8080/api/v1/projects/<PROJECT_ID>/analytics/summary?from=2026-10-01T00:00:00Z&to=2026-10-15T23:59:59Z" \
  -H "Cookie: <YOUR_SESSION_COOKIE>"

# Analytics Volume
curl -s "http://localhost:8080/api/v1/projects/<PROJECT_ID>/analytics/volume?from=2026-10-01T00:00:00Z&to=2026-10-15T23:59:59Z&interval=hour" \
  -H "Cookie: <YOUR_SESSION_COOKIE>"

# Conversion Funnel
curl -s "http://localhost:8080/api/v1/projects/<PROJECT_ID>/analytics/funnel?steps=pageview,checkout_completed&from=2026-10-01T00:00:00Z&to=2026-10-15T23:59:59Z" \
  -H "Cookie: <YOUR_SESSION_COOKIE>"
```

---

## Observability & Health Probes

- **Metrics Registry**: `GET http://localhost:8080/metrics` (Prometheus-formatted counters and histograms for ingestion rate, rejections, worker latency, and queue depths).
- **API Health & Readiness**:
  - `GET http://localhost:8080/healthz` -> `{"status":"alive"}`
  - `GET http://localhost:8080/readyz` -> `{"status":"ready","services":{"postgres":"connected","redis":"connected"}}`
- **Auth Service Health & Readiness**:
  - `GET http://localhost:3001/healthz` -> `{"status":"alive"}`
  - `GET http://localhost:3001/readyz` -> `{"status":"ready","database":"connected"}`
- **Interactive OpenAPI Documentation**:
  - API Swagger UI: `http://localhost:8080/swagger/index.html`
  - Auth Swagger UI: `http://localhost:3001/docs`

---

## Load Testing & Benchmark Results

StreamPulse includes automated load test scenarios using **k6** in Docker. To execute the benchmark:
```bash
make benchmark
```

Actual measured results on Linux (`AMD Ryzen 5 5500`, 10 Virtual Users, 30-second duration per scenario):

| Scenario | Throughput | Latency p50 | Latency p95 | Error Rate | Note |
|---|---|---|---|---|---|
| **Event Ingestion** | 180.01 req/s | 1.29 ms | **4.61 ms** | **0.00%** | Decoupled by Redis Streams |
| **Warm Analytics** | 322.51 req/s | 1.25 ms | **7.36 ms** | **0.00%** | Redis Cache-Aside hit |
| **Cold Analytics** | 301.71 req/s | 1.61 ms | **13.98 ms** | **0.00%** | Direct PostgreSQL aggregation |
| **Mixed Traffic** | 154.79 ops/s | 1.31 ms | **5.45 ms** | **0.00%** | 80% Ingestion / 20% Dashboard |

Full reproducible report available at [docs/BENCHMARK_REPORT.md](docs/BENCHMARK_REPORT.md).

---

## Known Limitations & Production Hardening (Non-Goals for MVP)

1. **Single-Node Queue**: Redis Streams is deployed as a single standalone node in local Docker Compose. In high-availability environments, Redis Sentinel or Redis Cluster is recommended.
2. **PostgreSQL Event Retention**: For massive scales (> millions events/day), consider database partitioning by time (`PARTITION BY RANGE (occurred_at)`) or migrating long-term historical event archives to columnar stores (e.g. ClickHouse).
3. **Queue Compaction**: The event stream uses `XADD` with consumer group acknowledgments. Periodic stream trimming (`XTRIM MINID`) should be scheduled in production to bound Redis memory consumption.
4. **Session Cookie Security**: In production, ensure `Secure=true` and HTTPS termination is configured on the reverse proxy.

---

## Repository Testing Commands

```bash
# Run unit & component tests
make test

# Enforce statement coverage threshold (>= 70.0%)
make test-coverage

# Verify clean installation & migration rollback
make test-clean-install

# Run all linters (Go vet, fmt, TypeScript typecheck, SvelteKit check)
make lint
```

---

## Documentation

Detailed technical architecture, data models, API specs, and QA matrices are available in the [**docs/ directory**](docs/README.md):
- [**Full Documentation Index**](docs/README.md)
- [**Master Product Roadmap (Phases 0 - 5)**](docs/ROADMAP.md)
- [**Architecture & Service Boundaries**](docs/01-architecture.md)
- [**QA Workflow & Anti-Redundant Rule**](docs/QA_WORKFLOW.md)
- [**Load Test Benchmark Report**](docs/BENCHMARK_REPORT.md)

---

## License

StreamPulse MVP is open-source software licensed under the [MIT License](LICENSE).

