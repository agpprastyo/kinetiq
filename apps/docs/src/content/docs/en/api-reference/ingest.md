---
title: Ingestion REST API Reference
description: High-throughput ingestion HTTP endpoint technical specification.
---

The Ingestion Endpoint accepts single or batched events with minimal latency.

## `POST /api/v1/ingest`

Buffers incoming events into the Redis Stream queue.

### Headers

| Header | Type | Required | Description |
| :--- | :--- | :--- | :--- |
| `Content-Type` | `string` | **Yes** | Must be `application/json` |
| `X-API-Key` | `string` | **Yes** | Project live API key (`sp_live_...`) |

---

### Request Body Schema

```json
{
  "events": [
    {
      "event_name": "string (required, max 128 characters)",
      "user_id": "string (optional, max 256 characters)",
      "properties": "object (optional, valid JSON object)",
      "timestamp": "string RFC3339 (optional, defaults to server time)"
    }
  ]
}
```

---

### Responses

#### `202 Accepted`
Payload accepted and queued.
```json
{
  "status": "accepted",
  "queued_count": 1,
  "ingested_at": "2026-10-23T12:00:00Z"
}
```

#### `401 Unauthorized`
Missing or revoked API key.
```json
{
  "error": "invalid_api_key",
  "message": "The provided API key does not exist or has been revoked."
}
```
