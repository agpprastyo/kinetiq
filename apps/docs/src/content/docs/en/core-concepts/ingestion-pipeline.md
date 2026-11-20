---
title: Ingestion Pipeline & Redis Streams
description: High-throughput in-memory buffering using Redis Streams.
---

Kinetiq decouples ingestion traffic from relational database storage using Redis Streams.

## Ingestion Architecture

1. Client sends telemetry payload to `POST /api/v1/ingest`.
2. Go Fiber validates the API key via Redis cache in sub-millisecond time.
3. Raw events are appended to `events:stream` via `XADD`.
4. The client instantly receives `202 Accepted`.

This ensures ingestion availability even during database intensive analytics queries.
