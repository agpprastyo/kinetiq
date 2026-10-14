# StreamPulse --- Real-Time Product Analytics Platform

Dokumentasi MVP untuk implementasi oleh AI coding agent.

## Tujuan

StreamPulse adalah platform analytics minimal untuk developer. Aplikasi
pelanggan mengirim event seperti `page_view`, `sign_up`, dan `purchase`;
StreamPulse menerima event, memprosesnya secara asynchronous, menyimpan
data di PostgreSQL, dan menampilkan agregasi di dashboard.

Dokumen ini adalah spesifikasi implementasi. Jika detail tidak
didefinisikan, pilih solusi paling sederhana yang memenuhi acceptance
criteria, dokumentasikan keputusan tersebut, dan hindari memperluas
scope.

## Baca dokumen sesuai urutan

1.  [`00-product-scope.md`](./00-product-scope.md) --- tujuan, scope,
    non-goals, definisi selesai.
2.  [`01-architecture.md`](./01-architecture.md) --- komponen, alur
    request, batas tanggung jawab.
3.  [`02-repository-and-development.md`](./02-repository-and-development.md)
    --- struktur repo, environment, local development.
4.  [`03-authentication-and-authorization.md`](./03-authentication-and-authorization.md)
    --- Better Auth di Bun, session validation dari Go, ownership.
5.  [`04-data-model-and-migrations.md`](./04-data-model-and-migrations.md)
    --- schema, indeks, migration rules.
6.  [`05-event-ingestion-and-queue.md`](./05-event-ingestion-and-queue.md)
    --- ingestion contract, Redis queue, worker, retry/idempotency.
7.  [`06-analytics-api.md`](./06-analytics-api.md) --- endpoint
    analytics dan query semantics.
8.  [`07-dashboard.md`](./07-dashboard.md) --- halaman dan interaksi UI.
9.  [`08-testing-and-quality.md`](./08-testing-and-quality.md) --- test
    strategy dan acceptance tests.
10. [`09-observability-and-load-test.md`](./09-observability-and-load-test.md)
    --- metrics, logs, load-test protocol.
11. [`10-implementation-plan.md`](./10-implementation-plan.md) ---
    milestone 30 hari dan urutan kerja agent.
12. [`11-agent-instructions.md`](./11-agent-instructions.md) ---
    instruksi operasional untuk AI coding agent.

## Keputusan teknis utama

-   Monorepo dengan layanan terpisah untuk `auth`, `api`, `worker`, dan
    `web`.
-   Auth: Bun + Hono + Better Auth.
-   Backend analytics: Go + Fiber + sqlc.
-   Database: PostgreSQL; migrations dikelola sebagai file versioned.
-   Queue/cache: Redis. MVP memakai Redis Streams atau mekanisme queue
    Redis yang memiliki pending-message/recovery semantics; jangan
    memakai fire-and-forget goroutine sebagai queue.
-   Frontend: SvelteKit + TypeScript.
-   Local development: Docker Compose.
-   Tidak memakai Kafka, Kubernetes, ClickHouse, atau microservices
    tambahan pada MVP.
-   Tidak mengklaim exactly-once delivery. Targetnya at-least-once
    delivery dengan deduplikasi/idempotent persistence.

## Konvensi

-   Semua timestamp disimpan sebagai `timestamptz` UTC; API menerima
    ISO-8601.
-   Semua endpoint API memiliki request/response JSON yang
    terdokumentasi.
-   Validasi request dilakukan di boundary.
-   Query SQL penting harus memiliki test dan indeks yang relevan.
-   Jangan menaruh secret di repository.
-   Jangan mengklaim benchmark/performance angka yang belum benar-benar
    diukur.
-   Setiap milestone harus menyertakan tests yang relevan dan update
    dokumentasi.

## Definition of Done MVP

Pengguna dapat mendaftar/login, membuat project, memperoleh project API
key, mengirim event dari contoh client/cURL, melihat event masuk ke
dashboard, memeriksa ringkasan volume/top events/funnel sederhana, dan
menjalankan semua layanan dengan Docker Compose.

---

## Event Ingestion & Worker Guide

### 1. Ingestion Endpoint & Format

Endpoint menerima HTTP POST dengan header `Authorization: Bearer <API_KEY>` dan format payload JSON tunggal atau batch (hingga 100 event).

#### Contoh Ingestion Event Tunggal (cURL)
```bash
curl -X POST http://localhost:8080/api/v1/ingest \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer sp_live_your_api_key_here" \
  -d '{
    "event_id": "evt_01J7K3X19AB4Z",
    "event_name": "button_click",
    "distinct_id": "user_42",
    "properties": {
      "page": "/pricing",
      "plan": "pro"
    }
  }'
```

#### Contoh Ingestion Batch Events (cURL)
```bash
curl -X POST http://localhost:8080/api/v1/ingest \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer sp_live_your_api_key_here" \
  -d '{
    "events": [
      {
        "event_id": "evt_batch_01",
        "event_name": "sign_up",
        "distinct_id": "user_99"
      },
      {
        "event_id": "evt_batch_02",
        "event_name": "checkout",
        "distinct_id": "user_99",
        "properties": {
          "amount": 250000
        }
      }
    ]
  }'
```

### 2. Menjalankan Worker Consumer
Worker bertugas mengonsumsi stream `events:stream` dari Redis, menyimpannya secara idempotent ke PostgreSQL (`ON CONFLICT DO NOTHING`), me-recover pending messages saat restart, dan me-route poison message ke dead-letter storage.

```bash
cd apps/api
go run cmd/worker/main.go
```

