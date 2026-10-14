# 01 --- Architecture

## 1. Architecture overview

``` text
Browser
  |
  +--> SvelteKit Web --------------------------+
  |                                            |
  +--> Bun + Hono + Better Auth                |
  |       |                                    |
  |       +--> PostgreSQL (Better Auth tables) |
  |                                            |
  +--> Go + Fiber API -------------------------+
          |       |              |
          |       |              +--> Redis (cache)
          |       +--> Redis queue/stream
          +--> PostgreSQL (projects/events/analytics)

Go Worker
  |
  +--> Redis queue/stream
  +--> PostgreSQL (batch persistence)
```

All services can use one PostgreSQL instance for MVP. Keep table
ownership and migration responsibilities clear. Better Auth tables are
managed by Better Auth's schema/migration tooling; application tables
are managed by versioned SQL migrations.

## 2. Components

### `apps/auth`

-   Runtime: Bun.
-   Framework: Hono.
-   Authentication: Better Auth.
-   Responsibilities: signup, signin, signout, session lookup, Better
    Auth schema.
-   Must not implement a second custom password/session system.
-   Exposes a private session introspection endpoint for Go API.

### `apps/api`

-   Runtime: Go.
-   Framework: Fiber.
-   Responsibilities: project CRUD, API key management, event ingestion,
    analytics queries, authorization checks, health/metrics endpoints.
-   SQL access: sqlc-generated queries backed by PostgreSQL.
-   Must not store Better Auth passwords or create an independent
    browser session.

### `apps/worker`

-   Runtime: Go.
-   Responsibilities: consume queued events, validate queued payload
    defensively, deduplicate and batch-persist events, retry transient
    database errors, dead-letter poison messages.
-   Must have bounded concurrency and graceful shutdown.

### `apps/web`

-   Runtime: Bun for package management/dev tooling; SvelteKit app.
-   Responsibilities: auth UI, project management, dashboard and charts.
-   Prefer same-origin deployment through reverse proxy:
    -   `/` -\> web
    -   `/api/auth/*` -\> auth
    -   `/api/*` -\> Go API
-   During local development, configure Vite/reverse-proxy routes or
    explicit trusted origins. Do not solve cookie problems by disabling
    security.

### PostgreSQL

-   Source of truth for users/auth sessions and application
    projects/events.
-   Use UTC timestamps and parameterized queries.
-   Avoid unbounded analytics queries.

### Redis

-   Queue/stream for asynchronous ingestion.
-   Cache for selected analytics endpoints.
-   Cache is disposable; loss of cache must not lose persisted events.
-   Queue durability settings and consumer recovery behavior must be
    documented.

## 3. Request flows

### Browser authentication

1.  Browser calls `/api/auth/*`.
2.  Auth service invokes Better Auth.
3.  Better Auth creates/validates session and returns its cookie.
4.  Browser sends cookie on later requests to same-origin routes.

### Authenticated Go API request

1.  Browser sends session cookie to Go API.
2.  Go middleware forwards the cookie to auth service's private
    introspection endpoint.
3.  Auth service calls Better Auth's session API and returns minimal
    identity: user ID and session expiry.
4.  Go validates the introspection response and attaches user ID to
    request context.
5.  Handler performs resource ownership checks in database.

The introspection endpoint must be protected by a service-to-service
secret and must not be exposed publicly. Forward only the cookie and
necessary request metadata. Never log cookie/session tokens. Set a short
HTTP timeout. Do not trust a user ID supplied by the browser.

For MVP, per-request introspection is acceptable. If later optimized,
document and test any cache or cryptographic verification strategy
before changing the trust model.

### Event ingestion

1.  Client sends project API key and event payload.
2.  Go API hashes/looks up the key and validates project status.
3.  API validates event envelope and batch limits.
4.  API enqueues events.
5.  API returns `202 Accepted` only after queue acknowledgement.
6.  Worker consumes messages and inserts events idempotently.
7.  Dashboard queries persisted data via analytics endpoints.

## 4. Failure semantics

-   Auth service unavailable: authenticated dashboard API returns `503`
    or a clearly defined dependency error; never silently accept
    anonymous requests.
-   Redis unavailable: ingestion returns `503`; do not claim event
    accepted.
-   PostgreSQL unavailable: worker retries transient failures; message
    remains pending until successfully persisted or explicitly
    dead-lettered.
-   Invalid event: reject at ingestion with a 4xx response.
-   Poison message: after retry limit, move to dead-letter
    storage/stream and expose a counter/log.
-   Analytics cache failure: query PostgreSQL directly if safe;
    analytics remains correct but may be slower.

## 5. Architecture rules

-   No direct DB access from frontend.
-   No fire-and-forget in-memory queue.
-   No arbitrary user-controlled SQL.
-   Project authorization must be checked server-side on every
    project-scoped endpoint.
-   Keep interfaces small; avoid generic plugin systems and premature
    abstractions.
