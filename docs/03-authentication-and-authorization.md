# 03 --- Authentication and Authorization

## 1. Goal

Use Better Auth in a Bun + Hono service to minimize authentication
implementation time. Go remains responsible for project, ingestion, and
analytics APIs.

## 2. Authentication service

Responsibilities: - Email/password signup, signin, signout. - Session
cookie creation and validation. - Current session endpoint. - Private
session introspection for Go. - Better Auth database schema setup.

Use Better Auth's official Hono integration and API for the version
installed. Do not implement custom password hashing, JWT signing,
refresh-token rotation, or session persistence in parallel with Better
Auth.

Use secure cookie settings in production (`HttpOnly`, `Secure`,
appropriate `SameSite`, restricted cookie domain/path). Local
development may use HTTP settings required for localhost, but production
settings must be environment-aware. Configure trusted origins
explicitly.

## 3. Public auth routes

Mount Better Auth's handler at `/api/auth/*` or a documented equivalent.
Frontend uses Better Auth's client SDK.

Required UI flows: - Sign up. - Sign in. - Sign out. - Restore current
session on refresh. - Display useful errors without exposing internal
stack traces.

Do not invent custom auth endpoints if Better Auth already provides the
needed API. Confirm exact route mounting and client APIs against the
installed Better Auth version.

## 4. Private session introspection contract

Implement a private endpoint in the Bun auth service for the Go API, for
example:

`POST /internal/session/introspect`

Request:

``` json
{
  "cookie": "raw Cookie header from the incoming browser request"
}
```

Headers: - `X-Internal-Auth: <AUTH_INTERNAL_SECRET>`

Success:

``` json
{
  "authenticated": true,
  "user": {
    "id": "stable-better-auth-user-id"
  },
  "session": {
    "expiresAt": "2026-10-15T00:00:00.000Z"
  }
}
```

Unauthenticated:

``` json
{
  "authenticated": false
}
```

Rules: - Require the internal secret using constant-time comparison
where practical. - Bind endpoint to internal network where possible;
also require the secret. - Never log the request cookie, session token,
or internal secret. - Reject missing/malformed cookie input. - Return
only minimal fields needed by Go. - Apply a short timeout from Go and
map auth-service timeouts/unavailability to `503`. - Do not expose this
endpoint through public reverse-proxy routing. - The auth service must
validate the session through Better Auth's supported session API, not by
trusting cookie contents.

This contract is an internal project contract. Adapt request parsing to
the exact Better Auth API and framework integration; do not change its
security properties.

## 5. Go auth middleware

For browser endpoints requiring a session: 1. Read the incoming `Cookie`
header. 2. Call the private introspection endpoint using
`AUTH_INTERNAL_SECRET`. 3. If authenticated, put `userID` in a typed
request-local context. 4. If unauthenticated, return `401`. 5. If auth
dependency fails, return `503`, not `401`. 6. Never accept `user_id`
from query/body/header as identity. 7. Never log cookies or
authorization secrets.

Use an HTTP client with connection reuse and explicit timeout. Avoid
forwarding unrelated headers. Ensure the internal auth endpoint URL is
configurable and not user-controlled.

## 6. Project authorization

Every project has `owner_user_id` referencing the Better Auth user ID.
For every project-scoped browser endpoint: - Resolve current user from
verified middleware context. - Query by both project ID and owner user
ID. - Return `404` for inaccessible project IDs to avoid leaking
existence. - Apply the same check to list, detail, key regeneration, and
analytics endpoints.

Do not rely on frontend route guards for security.

## 7. Ingestion API key

Project ingestion keys are separate from Better Auth sessions: -
Generate with cryptographically secure randomness. - Show the raw key
only at creation/regeneration time. - Store only a SHA-256 hash or
stronger keyed digest; never store raw keys. - Prefix key with a
non-secret identifier for lookup,
e.g. `sp_live_<public-prefix>_<secret>`. - Compare hashes safely and
avoid logging key material. - Regeneration invalidates the old key. -
Scope each key to exactly one project. - Add rate limiting by
key/project and sensible body-size limits.

For a small MVP, store `key_prefix` and `key_hash` in a project API-key
table. Keep one active key per project unless rotation overlap is
explicitly implemented.

## 8. CSRF, CORS, and cookies

-   Prefer same-origin deployment through a reverse proxy.
-   Configure trusted origins in Better Auth.
-   If cross-origin development is used, configure exact origins and
    credentialed requests; never use wildcard origin with credentials.
-   Follow Better Auth's CSRF protection defaults and do not disable
    them to fix integration problems.
-   Use secure production cookie configuration.
-   Test signup/signin/session across browser refresh and API calls.

## 9. Auth acceptance tests

-   Valid signup/signin creates a usable session.
-   Signout invalidates the session.
-   Missing/expired session returns `401`.
-   Auth service unavailable returns `503` from Go protected routes.
-   Invalid internal secret cannot introspect a session.
-   User A cannot access User B's project or analytics.
-   Session cookie and API key never appear in application logs.
