---
title: Pipeline Ingestion & Redis Streams
description: Arsitektur buffer in-memory berkecepatan tinggi dengan Redis Streams.
---

Pipeline Ingestion Kinetiq memproses ribuan event per detik tanpa membebani database PostgreSQL secara sinkron.

## Alur Data Ingestion

1. Klien mengirim batch event ke `POST /api/v1/ingest`.
2. Gateway Go Fiber memvalidasi `X-API-Key` melalui cache Redis (<1ms).
3. Payload event langsung di-`XADD` ke stream `events:stream`.
4. Klien langsung menerima respon `202 Accepted`.

Mekanisme ini memastikan waktu respons klien selalu konstan meskipun database relasional sedang sibuk menjalankan kueri agregasi berat.
