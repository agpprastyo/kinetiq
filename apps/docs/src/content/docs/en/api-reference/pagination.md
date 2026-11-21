---
title: Pagination
description: Standard offset and cursor pagination envelopes used by every list endpoint.
---

All list endpoints return their payload inside the usual `data` field as `{ items, pagination }`.

## Offset pagination (CRUD lists)

`GET /projects`, `/projects/:id/keys`, `/projects/:id/alerts` (alert rules and webhook channels), `/projects/:id/insights`, `/billing/transactions`, `/projects/:id/analytics/users`, `/workspace/audit-logs`, `/ops/tenants`, `/ops/audit-logs`.

| Query | Default | Notes |
|---|---|---|
| `page` | `1` | 1-based. `< 1` or non-numeric falls back to `1`. |
| `limit` | `20` | Max `100`; larger values are clamped, invalid values fall back to `20`. |

```json
{ "items": [], "pagination": { "page": 1, "limit": 20, "total": 137, "total_pages": 7 } }
```

`total` is scoped to the caller's tenant/project. Legacy `?offset=` is still accepted on `analytics/users`, `/ops/tenants` and `/ops/audit-logs` for one release (deprecated, logged).

## Cursor pagination (event and DLQ streams)

`GET /projects/:id/analytics/users/:distinctId/timeline` and `GET /ops/dlq`.

| Query | Default | Notes |
|---|---|---|
| `cursor` | none | Opaque value from the previous `next_cursor`. Malformed -> `400 INVALID_CURSOR`. |
| `limit` | `50` | Max `200`. |

```json
{ "items": [], "pagination": { "limit": 50, "next_cursor": "eyJ0Ijoi...", "has_more": true } }
```

`next_cursor` is `null` on the last page. Ordering is keyset on `(timestamp, id)` descending, so rows sharing a timestamp are never skipped or duplicated, and replaying/purging DLQ rows between fetches does not shift later pages. `/ops/dlq` also returns `summary` next to `items`. Deprecated fallbacks: timeline `?before=<RFC3339>` (when no `cursor`), DLQ `?offset=` (when no `cursor`).

## Breaking change

Endpoints that previously returned a bare array now return `{ items, pagination }`.
