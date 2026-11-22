# 06 --- Analytics API

## 1. General conventions

-   Base path: `/api/v1`.
-   JSON responses.
-   Authenticated endpoints use Better Auth session through Go
    middleware.
-   Every endpoint that accepts `project_id` verifies ownership.
-   Date range semantics are `[from, to)` in UTC.
-   Optional `tz` (IANA name, e.g. `Asia/Jakarta`; default `UTC`, invalid = 400) sets the zone for volume bucketing and retention cohorts. Day buckets start at local midnight; the bucket timestamp is that instant in UTC.
-   Enforce maximum range (default 90 days).
-   Use parameterized SQL via sqlc.
-   Return stable response schemas and deterministic sorting.

## 2. Project endpoints

-   `GET /api/v1/projects` --- list projects owned by current user.
-   `POST /api/v1/projects` --- create project and first API key; show
    raw key only in this response.
-   `GET /api/v1/projects/:projectID` --- project details, never return
    stored key hash.
-   `POST /api/v1/projects/:projectID/rotate-key` --- revoke old key and
    create a new key; return raw key once.
-   `DELETE /api/v1/projects/:projectID` --- optional; if omitted, do
    not implement soft-delete UI in MVP.

Create request:

``` json
{ "name": "My Web App" }
```

Response includes:

``` json
{
  "id": "uuid",
  "name": "My Web App",
  "created_at": "2026-10-14T12:00:00Z",
  "api_key": "sp_live_prefix_secret"
}
```

The raw API key is returned only on create/rotate. Later detail
responses must not return it.

## 3. Analytics endpoints

### `GET /api/v1/projects/:projectID/analytics/summary?from=...&to=...`

Response:

``` json
{
  "from": "2026-10-13T00:00:00Z",
  "to": "2026-10-14T00:00:00Z",
  "total_events": 1200,
  "unique_distinct_ids": 230
}
```

Unique IDs exclude null `distinct_id`.

### `GET /api/v1/projects/:projectID/analytics/volume?from=...&to=...&interval=hour`

Allowed intervals: `hour`, `day`. Do not accept arbitrary SQL intervals.
Response:

``` json
{
  "interval": "hour",
  "points": [
    { "timestamp": "2026-10-14T10:00:00Z", "count": 100 }
  ]
}
```

Return zero-filled buckets for the requested bounded range if feasible.
Otherwise document sparse buckets and make the frontend handle gaps
consistently.

### `GET /api/v1/projects/:projectID/analytics/top-events?from=...&to=...&limit=10`

Limit defaults to 10 and must be bounded, e.g. 1--50. Response:

``` json
{
  "items": [
    { "event_name": "page_view", "count": 500 }
  ]
}
```

### `GET /api/v1/projects/:projectID/analytics/funnel?from=...&to=...&steps=sign_up,purchase`

MVP supports 2--3 comma-separated event names. Validate each name and
require distinct IDs. Define conversion as distinct IDs performing
events in sequence within the selected range. Document whether same
timestamp ties are resolved by `occurred_at` then deterministic row ID.
Return step counts and conversion rates; denominator is step 1 count.
Funnel query must be bounded and tested.

## 4. Error schema

Use consistent error shape:

``` json
{
  "error": {
    "code": "INVALID_DATE_RANGE",
    "message": "The requested date range is invalid."
  }
}
```

Do not return SQL errors, stack traces, secrets, or internal hostnames.

Suggested codes: - `UNAUTHENTICATED` - `FORBIDDEN` or `NOT_FOUND` -
`VALIDATION_ERROR` - `INVALID_DATE_RANGE` - `RATE_LIMITED` -
`DEPENDENCY_UNAVAILABLE` - `INTERNAL_ERROR`

## 5. Cache strategy

-   Cache only read-only analytics endpoints.
-   Cache key includes project ID, normalized UTC range, interval, and
    endpoint version.
-   Set short TTL (e.g. 30--60 seconds).
-   Ingestion can make dashboard data briefly stale; document this
    behavior.
-   Cache failure must not change correctness; fall back to PostgreSQL
    where reasonable.
-   Do not cache authentication/authorization decisions in the analytics
    cache.
-   Prevent cache key collisions between projects.

## 6. Analytics tests

-   Query filters exact project and `[from, to)` range.
-   User cannot query another user's project.
-   Empty range returns zero/empty result.
-   Invalid range/interval/limit returns 4xx.
-   Top events sorting is deterministic.
-   Funnel semantics match fixtures with repeated and out-of-order
    events.
-   Cache key includes project and query parameters.
