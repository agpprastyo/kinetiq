# AGENTS.md — Kinetiq CE Development Context

This file provides essential context, architecture conventions, commands, and guardrails for AI coding agents working on **Kinetiq CE** (`agpprastyo/kinetiq`).

---

## 1. Project Overview & Current Status
- **What it is:** Self-hosted, privacy-first product & web analytics platform (Community Edition).
- **Architecture:** **Single-Binary Go-Native Architecture** (see `docs/architecture/ADR-001-single-binary-go-native.md`).
  - A single ~56 MB static Go binary (`kinetiq-server`) bundles:
    1. **Go API** (Fiber v2 + `pgx/v5` + `sqlc`)
    2. **In-Process Worker** (`--with-worker` / `KINETIQ_WITH_WORKER=true`)
    3. **Go-Native Auth** (`KINETIQ_AUTH_MODE=native` via `internal/goauth`, preserving `/api/auth/*` and PostgreSQL tables)
    4. **Optional Redis-Free Mode** (`REDIS_URL=""` / `none` / `off` / `disabled` uses `internal/memstore` in-memory cache/pubsub/rate-limiter + durable `DiskWAL` at `KINETIQ_WAL_DIR`)
    5. **Embedded SvelteKit UI** (built with `-tags embed_web`) & first-party SDK (`/kinetiq.js`)
  - Legacy multi-service mode (Bun Better Auth sidecar `apps/auth`, Redis, separate worker & nginx web) remains supported via `docker-compose.yml` and `KINETIQ_AUTH_MODE=sidecar`.
- **Current Focus:** Stabilize, polish, and release Kinetiq CE (`v1.3.0`+) for community adoption before Kinetiq Cloud work.

---

## 2. Repository Layout
```text
apps/
  api/
    cmd/api/           # Main HTTP server (+ embedded UI & --with-worker)
    cmd/worker/        # Standalone worker binary
    cmd/kinetiq/       # CLI tool (`kinetiq tail`)
    cmd/seed/          # Demo user & project seeder
    internal/
      app/             # Fiber router, DI container, webui embed (`webui_embed.go`)
      auth/            # Auth middleware, RBAC, project API key validation
      config/          # Env config loader & validation
      database/        # pgxpool, read/write router, sqlc generated queries
      goauth/          # Go-native auth (/api/auth/*, Argon2id/scrypt, TOTP, OAuth2)
      ingestion/       # Event ingest + PostHog (/capture, /batch) & Segment (/v1/t, /v1/i, /v1/batch) adapters
      memstore/        # In-memory cache/pubsub/ratelimiter + DiskWAL
      worker/          # Event batch consumer & flusher
  web/                 # SvelteKit 5 + Tailwind v4 frontend
  auth/                # Optional Better Auth Bun sidecar
packages/
  sdk/                 # TypeScript & browser SDK (`@kinetiq/sdk`, `kinetiq.min.js`)
migrations/app/        # PostgreSQL / TimescaleDB SQL migrations (0001..0029+)
docs/                  # Architecture ADRs, SDK docs, reverse proxy snippets
Dockerfile.standalone  # Multi-stage single-binary Docker build
docker-compose.standalone.yml  # 2-container Postgres + single-binary Kinetiq
```

---

## 3. Essential Commands

### Build & Run (Single-Binary Mode, No Redis / No Bun)
```bash
# Build single binary (~56 MB with -ldflags="-s -w")
make build-single-binary

# Start only PostgreSQL + migrations
./scripts/generate-secrets.sh
docker compose up -d kinetiq-db && docker compose up kinetiq-migrate

# Run single binary standalone
PORT=8080 \
DATABASE_URL="postgres://kinetiq:kinetiq_secure_password@localhost:5432/kinetiq?sslmode=disable" \
REDIS_URL="" \
KINETIQ_AUTH_MODE=native \
KINETIQ_WITH_WORKER=true \
KINETIQ_WAL_DIR=./data/wal \
./bin/kinetiq-server --with-worker
```

### Build & Run (Full Multi-Service Dev Mode)
```bash
make infra-up          # Postgres + Redis
make migrate-up        # Run SQL migrations
make run               # Starts Auth + API + Worker + Web
```

### Tests & Linters
```bash
make test              # Go unit (-race) + component + SDK + Web tests
make lint              # go vet + gofmt + golangci-lint + tsc + oxlint + svelte-check + web build
make test-coverage     # Enforces Go coverage threshold
make security          # Automated security audit regression suite
```

---

## 4. Coding Conventions & Guardrails
1. **Git & PR Workflow:**
   - Never commit directly to `master`. Always create a feature/fix branch, commit with DCO sign-off (`git commit -s`), and open a PR.
   - Use Conventional Commits (`feat(...)`, `fix(...)`, `docs(...)`, `build(...)`, `refactor(...)`).
   - Run `gofmt -w` on modified Go files and `make lint` / targeted tests before pushing.
2. **CI Checks Required:**
   - `gofmt` & `golangci-lint` (`.golangci.yml`)
   - `oxlint --deny-warnings` & `svelte-check`
   - `go test -race` & coverage threshold
   - `gitleaks` (note: avoid writing patterns like `Credential ...: <token/package>` in docs that trigger `generic-api-key` false positives)
3. **Auth & Security Invariants:**
   - Keep `internal/goauth` 100% compatible with existing Better Auth PostgreSQL tables (`user`, `session`, `account`, `verification`, `organization`, `member`, `invitation`, `twoFactor`) and `/api/auth/*` JSON contracts.
   - Project ingestion endpoints require `Authorization: Bearer <api_key>` (or adapter-specific key fields). Never weaken RBAC, tenant isolation, or `TRUSTED_PROXIES` / CORS validation.
4. **Configuration Pitfalls:**
   - `REDIS_URL` has an `envDefault` for local multi-service dev; `config.Load()` explicitly clears `RedisURL` when `REDIS_URL` is set to `""`, `none`, `off`, or `disabled`. Always pass `REDIS_URL=""` when running in Redis-free mode.
   - `apps/api/internal/app/webui_dist` is a temporary build directory populated during `make build-single-binary` / `Dockerfile.standalone` and should never be committed to git.
