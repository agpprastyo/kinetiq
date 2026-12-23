# ADR-001: Single-Binary Go-Native Architecture for Kinetiq CE

- **Status:** Proposed
- **Epic:** [#174](https://github.com/agpprastyo/kinetiq/issues/174)
- **Date:** 2026-12-23

---

## 1. Context & Problem

Kinetiq CE currently runs **4 application processes + 2 infrastructure services**:
- `kinetiq-api` (Go Fiber)
- `kinetiq-worker` (Go background consumer & schedulers)
- `kinetiq-auth` (Bun + TypeScript + `better-auth` sidecar)
- `kinetiq-web` (SvelteKit frontend)
- `PostgreSQL / TimescaleDB`
- `Redis` (Streams queue, DLQ, Pub/Sub for SSE, cache, rate limiting)

For self-hosted indie hackers and small teams, this multi-container footprint consumes ~400–600 MB of idle RAM (outside Postgres) and complicates deployment. Consolidating Kinetiq CE into a **single Go binary + PostgreSQL** dramatically lowers RAM usage, removes runtime dependencies (Bun, Redis), and enables `docker run` or single-binary systemd deployments — while keeping clean Go interfaces so multi-replica **Cloud** deployments can still plug in Redis and separate workers.

---

## 2. Architectural Decisions

### 2.1 Replace `apps/auth` (Better Auth / Bun) with Go-Native Auth (#178)

**Current usage in `apps/auth/src/auth.ts`:**
- `better-auth` with `organization`, `twoFactor` (TOTP + backup codes), and `admin` plugins
- `socialProviders` (Google & GitHub OAuth, enabled conditionally when credentials exist)
- `/api/setup` first-run setup wizard (`setup-store.ts`)
- Internal session verification via `AUTH_BASE_URL` + `AUTH_INTERNAL_SECRET`

**Decision:**
- Migrate authentication to a Go-native package (`internal/goauth` / `internal/auth`) using battle-tested libraries:
  - Hashing: `alexedwards/argon2id` / `golang.org/x/crypto/scrypt`
  - TOTP 2FA: `pquerna/otp`
  - OAuth2: `golang.org/x/oauth2`
- **Preserve existing PostgreSQL tables** (`user`, `session`, `account`, `verification`, `organization`, `member`, `invitation`, `twoFactor`) so existing CE instances upgrade with zero data loss.
- **Preserve `/api/auth/*` and `/api/setup` JSON contracts** expected by `apps/web` (`better-auth/svelte` client) to avoid rewriting frontend forms.
- Eliminate the internal HTTP hop between `kinetiq-api` and `kinetiq-auth` by validating sessions directly against `pgxpool`.

---

### 2.2 Replace Required Redis with Go-Native Goroutines + Durable Disk WAL (#177)

**Current Redis touchpoints in `apps/api/internal/`:**

| Component | Current Redis Usage | Go-Native Replacement (`REDIS_URL == ""`) |
| --- | --- | --- |
| **Analytics / Share / API Key Cache** | `GET`/`SET` with TTL | In-memory map + `sync.RWMutex` + TTL sweep |
| **Rate Limiter** | Redis INCR/Lua | `golang.org/x/time/rate` per-project & per-IP token buckets |
| **Live SSE Pub/Sub** | `SUBSCRIBE events:pubsub:<id>` | In-memory Go channel fan-out broker |
| **Ingestion Queue & DLQ** | Redis Streams (`XADD` / `XREADGROUP`) | **Durable disk WAL** (`bbolt` or append-only segment log) + goroutine batch worker |

**Why not a plain Go `chan` in RAM for Ingestion?**
A pure in-memory `chan` loses accepted `202 Accepted` events if the process restarts, crashes, or receives `SIGTERM` before flushing to PostgreSQL. Writing incoming batches to a lightweight **disk WAL** before returning `202` preserves durability without requiring an external Redis server.

**Dual-Mode Interface Abstraction:**
All four subsystems stay behind Go interfaces:
- `REDIS_URL == ""` → **Go-native single-node backend** (zero external queue/cache dependencies)
- `REDIS_URL != ""` → **Redis backend** (multi-replica horizontal scaling for Cloud / HA)

---

### 2.3 Single-Binary Packaging (#175, #176)

- **In-Process Worker (#175):** `cmd/api` accepts `--with-worker` / `KINETIQ_WITH_WORKER=true` to run `worker.NewConsumerWorker`, `StartRetentionSweeper`, and `StartIntelligenceSchedulers` as managed goroutines with coordinated `SIGTERM` draining.
- **Embedded Web UI (#176):** `apps/web` builds with `@sveltejs/adapter-static` and is embedded into the Go binary via `//go:embed`, served by Fiber for all non-`/api/*` routes with SPA fallback.

---

## 3. Phased Execution Plan

1. **Phase 1 — [#175](https://github.com/agpprastyo/kinetiq/issues/175):** In-process worker goroutine in `kinetiq-api` (`--with-worker`).
2. **Phase 2 — [#176](https://github.com/agpprastyo/kinetiq/issues/176):** Embed static SvelteKit UI into Go binary (`//go:embed`).
3. **Phase 3 — [#177](https://github.com/agpprastyo/kinetiq/issues/177):** Make Redis optional (in-memory cache/pubsub/rate-limiter + durable disk WAL queue).
4. **Phase 4 — [#178](https://github.com/agpprastyo/kinetiq/issues/178):** Replace `apps/auth` (Better Auth / Bun) with Go-native auth.

---

## 4. Expected Outcome

| Metric | Current (4 Containers + Redis) | Target (Single Binary + Postgres) |
| --- | --- | --- |
| App Processes | `api`, `worker`, `auth` (Bun), `web`, `redis` | `kinetiq` (1 Go binary) |
| Idle App RAM (excl. Postgres) | ~400–600 MB | ~50–100 MB |
| External Dependencies | PostgreSQL + Redis | PostgreSQL only |
