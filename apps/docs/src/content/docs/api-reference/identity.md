---
title: Identity API (identify / alias)
description: Menautkan anonymous distinct_id ke user teridentifikasi dan menggabungkannya menjadi satu person.
---

Semua endpoint memakai `Authorization: Bearer <project API key>` dan terisolasi per project.

## `POST /api/v1/identify`

```json
{ "distinct_id": "user_42", "anonymous_id": "anon_9", "$set": { "plan": "pro" }, "$set_once": { "src": "ads" } }
```

- `anonymous_id` (opsional) digabung ke person milik `distinct_id`; person ditandai *identified*.
- Idempotent: panggilan identik tidak membuat person/baris baru.
- `$set` menimpa nilai lama, `$set_once` hanya mengisi key yang belum ada.
- Event historis tidak ditulis ulang; analytics me-resolve ke person saat query.

## `POST /api/v1/alias`

```json
{ "distinct_id": "user_42", "alias": "legacy_7" }
```

Menautkan dua ID tanpa menandai identified.

## Error

| Status | Code | Penyebab |
|---|---|---|
| 400 | `INVALID_ID` | ID kosong, >128 karakter, atau reserved (`null`, `undefined`, `anonymous`, ...) |
| 401 | `UNAUTHORIZED` | API key hilang/invalid |
| 409 | `ALREADY_IDENTIFIED` | Menggabungkan dua person yang sama-sama sudah identified |

Event ingest dengan `properties.$set` / `properties.$set_once` juga memperbarui person (diproses worker).
