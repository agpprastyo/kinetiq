# 04 --- Data Model and Migrations

## 1. Rules

-   Use PostgreSQL.
-   Use `timestamptz` for all timestamps and store/interpret values in
    UTC.
-   Use UUIDs for application-owned IDs unless a library-managed auth
    schema dictates otherwise.
-   Better Auth owns its own user/session/account/verification tables.
-   `projects.owner_user_id` stores the exact stable user ID returned by
    Better Auth.
-   Use foreign keys where ownership is inside the same database.
-   Use versioned migrations and test fresh database bootstrap.

## 2. Application tables

### `projects`

-   `id uuid primary key`
-   `owner_user_id text not null`
-   `name text not null`
-   `created_at timestamptz not null default now()`
-   `updated_at timestamptz not null default now()`
-   `status text not null default 'active'` --- constrain to known
    values.

Index: `(owner_user_id, created_at desc)`.

### `project_api_keys`

-   `id uuid primary key`
-   `project_id uuid not null references projects(id)`
-   `key_prefix text not null unique`
-   `key_hash text not null`
-   `created_at timestamptz not null default now()`
-   `revoked_at timestamptz null`
-   `last_used_at timestamptz null`

Rules: store hash only; enforce one active key per project for MVP using
an appropriate partial unique index or transactional application logic.
Raw secret must never be persisted.

### `events`

-   `id uuid primary key` --- server-generated row ID.
-   `project_id uuid not null references projects(id)`
-   `event_id text not null` --- client-supplied idempotency identifier,
    bounded length.
-   `event_name text not null`
-   `occurred_at timestamptz not null`
-   `received_at timestamptz not null default now()`
-   `distinct_id text null` --- pseudonymous user/device identifier,
    bounded length.
-   `properties jsonb not null default '{}'::jsonb`

Unique constraint: `(project_id, event_id)`. Indexes: -
`(project_id, occurred_at desc)` -
`(project_id, event_name, occurred_at desc)` - Optional expression/index
on JSON properties only if a demonstrated query needs it.

### `event_dead_letters` (or Redis dead-letter stream plus operational record)

Prefer a database table for inspectable failed-message records: -
`id bigserial primary key` - `project_id uuid null` -
`event_id text null` - `reason text not null` -
`payload jsonb not null` - `attempts integer not null` -
`failed_at timestamptz not null default now()`

Do not put secrets or session tokens in dead-letter payloads. Retain
only event payloads that passed ingestion validation and apply payload
size limits.

## 3. Event contract

Example:

``` json
{
  "event_id": "01J9ABCDEF0123456789ABCDE",
  "event_name": "sign_up",
  "occurred_at": "2026-10-14T12:30:00Z",
  "distinct_id": "visitor_123",
  "properties": {
    "plan": "free",
    "source": "landing_page"
  }
}
```

Rules: - `event_id` is required and stable across retries. -
`event_name` is required and length-limited. - `occurred_at` is
optional; if absent, server sets it to acceptance time. - Reject
timestamps outside a documented reasonable range (e.g. more than 7 days
in the future); old events may be accepted within query retention
limits. - `distinct_id` is optional and must not be treated as verified
identity. - `properties` must be a JSON object, not an
array/string/null. - Do not accept arbitrary nested payloads without
size/depth limits. - Avoid collecting sensitive personal data in
properties; document that integrators are responsible for not sending
secrets or sensitive data.

## 4. Analytics semantics

-   All dashboard queries are scoped by `project_id`.
-   Date ranges are inclusive at start and exclusive at end:
    `[from, to)`.
-   API returns timestamps in ISO-8601 UTC.
-   Event volume buckets use an explicit timezone parameter only if
    implemented; MVP defaults to UTC.
-   Top events are ranked by count descending, then name ascending for
    stable output.
-   Missing data returns empty arrays and zero counts, not `null`.
-   Funnel semantics must be documented and tested: count distinct IDs
    that performed step 1 then step 2 (then step 3 if supplied) within
    the selected window. Users without `distinct_id` are excluded from
    funnel counts.
-   Never run unbounded full-table analytics; enforce max range and use
    indexes.

## 5. sqlc and migrations

-   SQL source of truth lives in `apps/api/db/query/` or a single
    documented `db/query/` directory.
-   Generated sqlc code must not be hand-edited.
-   Commit migration files and generated code if that is the repo
    convention.
-   Add migration rollback only if supported by the chosen migration
    tool; otherwise document forward-only policy.
-   Test constraints, unique idempotency, and query plans for critical
    queries.

## Note: `events` is not partitioned

Migration `000010_phase5_dlq_and_partitioning` is historical naming only: it adds DLQ indexes and a BRIN index on `events(occurred_at)`. The `events` table is a plain table; retention is enforced by the worker's batched delete sweep. Native partitioning is out of scope until volume demands it. Migration `000025` adds `idx_alert_rules_project_id`.
