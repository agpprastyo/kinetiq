---
title: Ingestion REST API Reference
description: Spesifikasi teknis endpoint ingestion HTTP berkecepatan tinggi.
---

import { Tabs, TabItem } from '@astrojs/starlight/components';

Endpoint Ingestion dirancang untuk menerima payload tunggal atau batch berkecepatan tinggi dengan overhead pemrosesan minimal.

## `POST /api/v1/ingest`

Menerima satu atau banyak event dan menyimpannya ke buffer Redis Stream.

### Headers

| Header | Tipe | Wajib | Keterangan |
| :--- | :--- | :--- | :--- |
| `Content-Type` | `string` | **Ya** | Harus bernilai `application/json` |
| `X-API-Key` | `string` | **Ya** | Kunci API proyek (`sp_live_...`) |

---

### Request Body Schema

```json
{
  "events": [
    {
      "event_name": "string (wajib, max 128 karakter)",
      "user_id": "string (opsional, max 256 karakter)",
      "properties": "object (opsional, JSON valid)",
      "timestamp": "string RFC3339 (opsional, default ke waktu server)"
    }
  ]
}
```

---

### Responses

#### `202 Accepted`
Event berhasil divalidasi dan masuk ke antrean pemrosesan.
```json
{
  "status": "accepted",
  "queued_count": 1,
  "ingested_at": "2026-10-23T12:00:00Z"
}
```

#### `401 Unauthorized`
Kunci API tidak ditemukan atau format tidak valid.
```json
{
  "error": "invalid_api_key",
  "message": "The provided API key does not exist or has been revoked."
}
```

#### `403 Forbidden`
Proyek dalam status suspended atau limit kuota bulanan terlampaui.
```json
{
  "error": "project_inactive",
  "message": "This project is currently paused or inactive."
}
```
