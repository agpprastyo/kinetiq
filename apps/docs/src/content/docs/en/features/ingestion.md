---
title: Ingestion & Streaming Pipeline
description: Deep architectural dive into the ingestion pipeline, Redis Stream buffering, and worker consumers.
---

The Ingestion Pipeline is the core backbone of Tilik, optimized for **ultra-low latency**, **burst resilience**, and **zero-loss idempotency**.

## 1. High-Speed API Key Verification

Every request to `POST /api/v1/ingest` is authenticated via the `X-API-Key` header:
- **Redis In-Memory Cache**: Active keys are cached at `apikey:<hash>`.
- Verification completes in **sub-millisecond (< 0.5ms)** time without hitting the Postgres database directly.
- Suspended or deleted projects are rejected immediately with `401 Unauthorized` or `403 Forbidden`.

---

## 2. In-Memory Redis Streams Buffer

Incoming event batches are pushed directly to Redis Streams via `XADD`:
```redis
XADD events:stream * project_id <uuid> event_name "button_click" payload <json>
```
Benefits:
- Ingestion endpoints return `202 Accepted` to clients in 1–2 milliseconds.
- Protects the database against sudden traffic spikes during marketing campaigns.

---

## 3. Background Worker Daemon

A dedicated Go daemon runs continuously using a Redis **Consumer Group** (`streampulse_workers`):
1. **Batch Fetch**: Consumes up to 1,000 messages per cycle via `XREADGROUP`.
2. **Idempotent Storage**: Inserts events into PostgreSQL with `ON CONFLICT (id) DO NOTHING`.
3. **Dead-Letter Queue (DLQ)**: Corrupted or unprocessable events are routed to DLQ with full error traces.
4. **Live Feed Broadcasting**: Relays processed events to Redis Pub/Sub for SSE live dashboard updates.
