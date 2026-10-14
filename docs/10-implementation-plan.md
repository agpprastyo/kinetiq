# 10 --- 30-Day Implementation Plan

## Principles

-   Ship a vertical slice early.
-   Build backend correctness before dashboard polish.
-   Keep each milestone runnable.
-   Prefer a simple monolith-like set of deployable processes over many
    services.
-   Do not add optional features until all acceptance criteria for
    current milestone pass.

## Week 1 --- Foundation and auth

### Days 1--2

-   Create monorepo and Docker Compose.
-   Start PostgreSQL and Redis.
-   Add env validation and health checks.
-   Establish formatting/lint/test commands.

### Days 3--4

-   Set up Bun + Hono + Better Auth.
-   Configure database schema/migrations and trusted origins.
-   Implement signup/login/signout/session flow.
-   Add private session introspection contract and tests.

### Days 5--7

-   Create Go Fiber API.
-   Implement Go session middleware with timeout/error mapping.
-   Add projects and project API key schema.
-   Implement project create/list/detail and ownership checks.
-   Test cross-user access denial.

**Exit gate:** local auth and project CRUD work end-to-end.

## Week 2 --- Ingestion and worker

### Days 8--9

-   Implement event contract and validation.
-   Add project API key lookup and hashing.
-   Implement ingestion endpoint.

### Days 10--11

-   Add Redis Stream/queue producer and worker consumer group.
-   Implement batch persistence and unique event constraint.

### Days 12--14

-   Add pending-message recovery, retries, dead-letter handling,
    graceful shutdown.
-   Add integration tests for duplicate events, DB failure, worker
    restart.
-   Document cURL ingestion example.

**Exit gate:** events survive worker restarts according to documented
Redis durability assumptions and are persisted idempotently.

## Week 3 --- Analytics and web

### Days 15--17

-   Implement summary, volume, and top-events SQL queries.
-   Add query bounds, indexes, and tests.

### Days 18--19

-   Implement funnel query with clear semantics and fixture-based tests.
-   Add Redis cache-aside for analytics endpoints.

### Days 20--21

-   Build SvelteKit login/signup and project list.
-   Build project creation and one-time API key display.
-   Build analytics overview with date range, chart, and top events.

**Exit gate:** full user journey works through the browser.

## Week 4 --- Hardening and release

### Days 22--24

-   Add metrics, structured logs, health/readiness endpoints.
-   Review secret handling, auth failure semantics, ownership checks,
    input limits.

### Days 25--26

-   Add end-to-end tests and CI.
-   Test clean installation from an empty database.

### Days 27--28

-   Write k6 scenarios and run baseline benchmark.
-   Investigate one measurable bottleneck; avoid premature optimization.

### Days 29--30

-   Deploy demo if practical.
-   Complete README, architecture diagram, API examples, screenshots.
-   Publish measured benchmark report and known limitations.
-   Tag a release.

**Exit gate:** fresh setup works, tests pass, demo is usable, and
benchmark report is reproducible.

## Cut order if behind schedule

Cut in this order: 1. Funnel analytics. 2. Fancy charts and advanced
dashboard interactions. 3. Project deletion and settings polish. 4.
Extra metrics beyond the minimum.

Do not cut: - Session validation and project ownership. - API key
hashing. - Event idempotency. - Queue acknowledgement/recovery
semantics. - Body/batch limits. - Integration tests for the main
pipeline. - Setup documentation.

## Final deliverables

-   Working source repository.
-   Docker Compose local setup.
-   `.env.example`.
-   API documentation and cURL examples.
-   Tests and CI.
-   Architecture diagram.
-   Load-test script and actual benchmark results.
-   README with demo credentials only if safe and intentionally
    provisioned.
