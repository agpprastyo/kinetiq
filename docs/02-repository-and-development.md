# 02 --- Repository and Local Development

## 1. Suggested monorepo

``` text
streampulse/
├── apps/
│   ├── auth/                 # Bun + Hono + Better Auth
│   │   ├── src/
│   │   ├── package.json
│   │   └── tsconfig.json
│   ├── api/                  # Go + Fiber
│   │   ├── cmd/api/
│   │   ├── internal/
│   │   │   ├── auth/
│   │   │   ├── project/
│   │   │   ├── ingestion/
│   │   │   ├── analytics/
│   │   │   ├── middleware/
│   │   │   └── observability/
│   │   ├── db/query/
│   │   ├── db/sqlc/
│   │   ├── go.mod
│   │   └── sqlc.yaml
│   ├── worker/               # Go event worker
│   │   ├── cmd/worker/
│   │   ├── internal/
│   │   └── go.mod            # may share root Go module if simpler
│   └── web/                  # SvelteKit
│       ├── src/routes/
│       ├── src/lib/
│       └── package.json
├── migrations/
│   ├── app/                  # projects/events/etc.
│   └── auth/                 # only if Better Auth migration flow is versioned here
├── deploy/
│   ├── docker/
│   └── compose.yaml
├── docs/
├── scripts/
├── tests/
│   └── load/
├── .env.example
├── Makefile
└── README.md
```

Adjust module layout to avoid unnecessary duplicated `go.mod` files. A
single Go module at repository root is acceptable for a small monorepo.

## 2. Dependencies

Choose stable compatible versions at implementation time and commit
lockfiles. Do not copy version numbers from an old spec without checking
compatibility.

-   Auth: `better-auth`, `hono`, Bun.
-   Go API: Fiber v3, PostgreSQL driver, sqlc-generated code, Redis
    client, structured logger, Prometheus-compatible metrics library if
    needed.
-   Web: SvelteKit, TypeScript, chart library, Better Auth client
    integration.
-   Testing/load: Go `testing`, Testcontainers if local environment
    supports it, k6.
-   Infrastructure: PostgreSQL and Redis via Docker Compose.

## 3. Environment variables

Create `.env.example` with placeholder values only.

``` dotenv
APP_ENV=development
PUBLIC_APP_URL=http://localhost:5173

DATABASE_URL=postgres://streampulse:streampulse@postgres:5432/streampulse?sslmode=disable
REDIS_URL=redis://redis:6379/0

AUTH_BASE_URL=http://localhost:3001
AUTH_PUBLIC_URL=http://localhost:3001
BETTER_AUTH_SECRET=replace-with-long-random-secret
AUTH_INTERNAL_SECRET=replace-with-another-long-random-secret

API_BASE_URL=http://localhost:8080
WEB_ORIGIN=http://localhost:5173

INGESTION_MAX_BODY_BYTES=262144
INGESTION_MAX_BATCH_SIZE=100
INGESTION_MAX_PROPERTY_BYTES=16384
QUEUE_MAX_RETRIES=5

LOG_LEVEL=debug
```

Exact variable names can change only if all code, Compose, docs, and
tests are updated together. Do not commit real secrets. Use separate
secrets for Better Auth and internal service-to-service calls.

## 4. Local development requirements

-   `docker compose up --build` starts PostgreSQL, Redis, auth, API,
    worker, and web.
-   Include health checks for PostgreSQL and Redis.
-   Services must wait/retry for dependencies; do not rely only on
    startup order.
-   Provide commands or Makefile targets:
    -   `make dev`
    -   `make migrate`
    -   `make generate`
    -   `make test`
    -   `make lint`
    -   `make load-test`
-   `make generate` runs sqlc generation and any required API/client
    generation.
-   Document how to reset local development data.

## 5. Migration ownership

-   Application SQL migrations own application tables.
-   Better Auth schema is generated/applied using the supported Better
    Auth tooling for the chosen version.
-   Do not hand-edit Better Auth managed schema without documenting why.
-   Ensure fresh database bootstrap is repeatable and tested.
