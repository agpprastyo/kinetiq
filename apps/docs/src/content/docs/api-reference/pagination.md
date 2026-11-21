---
title: Paginasi
description: Format paginasi offset dan cursor standar untuk seluruh endpoint list.
---

Semua endpoint list mengembalikan payload di dalam field `data` sebagai `{ items, pagination }`.

## Paginasi offset (list CRUD)

`GET /projects`, `/projects/:id/keys`, `/projects/:id/alerts` (aturan alert dan channel webhook), `/projects/:id/insights`, `/billing/transactions`, `/projects/:id/analytics/users`, `/workspace/audit-logs`, `/ops/tenants`, `/ops/audit-logs`.

| Query | Default | Catatan |
|---|---|---|
| `page` | `1` | Dimulai dari 1. Nilai `< 1` atau non-numerik menjadi `1`. |
| `limit` | `20` | Maks `100`; nilai lebih besar dipotong, nilai tidak valid menjadi `20`. |

```json
{ "items": [], "pagination": { "page": 1, "limit": 20, "total": 137, "total_pages": 7 } }
```

`total` dibatasi pada tenant/proyek pemanggil. Parameter lama `?offset=` masih diterima pada `analytics/users`, `/ops/tenants` dan `/ops/audit-logs` selama satu rilis (deprecated, dicatat di log).

## Paginasi cursor (stream event dan DLQ)

`GET /projects/:id/analytics/users/:distinctId/timeline` dan `GET /ops/dlq`.

| Query | Default | Catatan |
|---|---|---|
| `cursor` | kosong | Nilai opak dari `next_cursor` sebelumnya. Tidak valid -> `400 INVALID_CURSOR`. |
| `limit` | `50` | Maks `200`. |

```json
{ "items": [], "pagination": { "limit": 50, "next_cursor": "eyJ0Ijoi...", "has_more": true } }
```

`next_cursor` bernilai `null` pada halaman terakhir. Urutan memakai keyset `(timestamp, id)` menurun sehingga baris dengan timestamp sama tidak terlewat/duplikat, dan replay/purge DLQ di antara request tidak menggeser halaman berikutnya. `/ops/dlq` tetap mengembalikan `summary` di samping `items`. Fallback deprecated: timeline `?before=<RFC3339>` (tanpa `cursor`), DLQ `?offset=` (tanpa `cursor`).

## Perubahan breaking

Endpoint yang sebelumnya mengembalikan array langsung kini mengembalikan `{ items, pagination }`.
