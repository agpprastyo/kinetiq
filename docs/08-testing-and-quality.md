# 08 --- Testing and Quality

## 1. Testing layers

### Unit tests

-   Event schema validation.
-   API key parsing/hash helpers.
-   Date range and interval validation.
-   Funnel calculation helpers where applicable.
-   Retry classification/backoff helpers.
-   Cache key generation.

### Integration tests

-   PostgreSQL migrations and constraints.
-   sqlc query behavior.
-   Redis enqueue/consume/recovery.
-   Better Auth session introspection contract.
-   Go auth middleware behavior.
-   Ingestion-to-worker-to-PostgreSQL path.
-   Project ownership enforcement.

Use Testcontainers if practical. If Docker is required, document it
clearly and make test failures actionable.

### End-to-end tests

Minimum end-to-end scenario: 1. Start services and migrate DB. 2. Sign
up/login through Better Auth. 3. Create a project. 4. Capture project
API key. 5. Send event through ingestion endpoint. 6. Wait/poll until
worker persists it. 7. Query analytics endpoint. 8. Assert count and
event name. 9. Verify another user cannot access the project.

## 2. Required edge cases

-   Missing session, expired session, auth service timeout.
-   Cross-user project access.
-   Invalid/revoked project API key.
-   Invalid JSON and oversized request.
-   Batch over limit.
-   Duplicate event ID.
-   Queue unavailable.
-   Worker crash with pending messages.
-   DB failure followed by successful retry.
-   Dead-letter behavior.
-   Event timestamps at exact `from` and `to` boundaries.
-   Null `distinct_id` in unique count/funnel.
-   Empty analytics data.
-   Cache outage/stale cache behavior.

## 3. Code quality

Go: - `gofmt` all Go code. - `go vet ./...`. - Run unit/integration
tests. - Add lint if time allows; use strict but achievable rules. -
Avoid global mutable state and unbounded goroutines. - Use context
cancellation/timeouts for network and DB operations.

TypeScript: - Strict TypeScript. - ESLint or equivalent. - Typecheck and
build in CI. - Validate environment variables at startup.

SQL: - Use parameterized queries. - Never interpolate user input into
SQL identifiers or expressions. - Add indexes based on actual query
patterns. - Explain non-obvious query choices in comments/docs.

## 4. CI pipeline

On pull request/push: 1. Format and lint Go. 2. Run Go unit tests. 3.
Typecheck/lint auth and web apps. 4. Build auth and web apps. 5. Run
integration tests where CI supports Docker. 6. Ensure generated sqlc
code is current or verify generation is clean.

CI should fail on test/build errors. Do not suppress failures merely to
get a green pipeline.

## 5. Acceptance gate

Do not mark a milestone complete until: - Code compiles. - Relevant
tests pass. - Migration works on an empty database. - Public API
contract/docs match implementation. - Security-sensitive behavior has
tests.
