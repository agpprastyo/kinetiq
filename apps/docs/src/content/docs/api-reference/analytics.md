---
title: Analytics Query API
description: Dokumentasi endpoint REST API untuk mengambil metrik analitik teragregasi.
---

API Server menyediakan endpoint kueri analitik berbasis JSON dengan dukungan parameter rentang waktu (`from`, `to`), filter event, dan pengelompokan breakdown.

## 1. Summary Metrics
`GET /api/v1/projects/:projectId/summary`
Mengembalikan total event, unique users, dan rata-rata event per sesi.

## 2. Event Volume Timeline
`GET /api/v1/projects/:projectId/volume?interval=hourly`
Mengembalikan seri data waktu event untuk perenderan grafik.

## 3. Top Events Breakdown
`GET /api/v1/projects/:projectId/top-events?limit=10`
Mengembalikan peringkat nama event paling sering muncul beserta persentase kontribusinya.

## Catalog

Project-scoped, computed on read (property/value catalogs sample the latest 10k events or persons).

| Endpoint | Query | Returns |
|---|---|---|
| `GET /projects/{id}/catalog/events` | `search`, `limit` | `[{event_name, count, last_seen}]` |
| `GET /projects/{id}/catalog/properties` | `scope` (`event`\|`person`), `event_name`, `search`, `limit` | `[{name, scope, type, count}]`; `type` is `string`, `number`, `boolean`, `object`, `array`, `mixed` or `unknown` |
| `GET /projects/{id}/catalog/property-values` | `property`, `scope`, `event_name`, `search`, `limit` | `[{value, count}]` |

## Filters and breakdowns

`summary`, `top-events`, `volume`, `funnel`, `breakdown` and `retention` accept:

- `filter`: JSON. Leaf `{"property","op","value","scope"}` with `op` in `eq`, `neq`, `contains`, `gt`, `lt`, `in`, `is_set`, `is_not_set` (`scope` is `event` by default, or `person`). Combine with `{"group":"and"|"or","filters":[...]}` (max depth 3, 20 conditions).
- `breakdown_by`, `breakdown_scope`, `breakdown_limit` (1-50, default 10): `summary` returns `breakdown`, `volume` returns `series`; each is top N plus an `other` bucket.

Property names and values are always bound parameters; invalid filters return `400 VALIDATION_ERROR`.
