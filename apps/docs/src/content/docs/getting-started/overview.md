---
title: Ringkasan & Arsitektur Sistem
description: Arsitektur platform analitik produk real-time Kinetiq dan aliran data end-to-end.
---

import { Card, CardGrid } from '@astrojs/starlight/components';

**Kinetiq** adalah platform *real-time product analytics* berbasis *developer-first*. Sistem ini dirancang untuk menerima puluhan ribu *event telemetry* per detik dengan latensi *ingestion* sub-milidetik, tanpa membebani database utama saat tim mengeksekusi kueri analitik berat.

---

## Aliran Data (*End-to-End Data Flow*)

Diagram di bawah menggambarkan perjalanan data sejak dikirim dari aplikasi klien hingga tersaji secara interaktif di dashboard:

```mermaid
flowchart TD
    subgraph Clients["Aplikasi Klien"]
        Web["Web Apps (Browser SDK)"]
        Mobile["Mobile & IoT Apps"]
        Backend["Server / Backend Services"]
    end

    subgraph Gateway["API Ingestion Gateway (Go Fiber)"]
        Verify["Verifikasi API Key (<0.5ms via Redis)"]
        Sanitize["Validasi & Sanitasi Skema JSON"]
    end

    subgraph Buffer["Message Buffer (In-Memory)"]
        RedisStream["Redis Streams (events:stream)"]
    end

    subgraph Processing["Background Worker Daemon"]
        Worker["Batch Consumer (1.000 items/batch)"]
        DLQ["Dead-Letter Queue (DLQ) Triage"]
    end

    subgraph Storage["Penyimpanan & Real-Time Relay"]
        Postgres[("PostgreSQL 16 (Partisi & Indeks)")]
        RedisPubSub["Redis Pub/Sub"]
    end

    subgraph Dashboard["Kinetiq Web Dashboard (SvelteKit 5)"]
        LiveFeed["Live Stream Tail (SSE)"]
        AnalyticsUI["Funnels & Cohort Heatmaps"]
    end

    Web -->|HTTP POST /api/v1/ingest| Verify
    Mobile -->|HTTP POST /api/v1/ingest| Verify
    Backend -->|HTTP POST /api/v1/ingest| Verify

    Verify --> Sanitize
    Sanitize -->|XADD Stream| RedisStream

    RedisStream -->|XREADGROUP| Worker
    Worker -->|Batch Insert Idempotent| Postgres
    Worker -->|Error Fatal| DLQ
    Worker -->|Publish Event| RedisPubSub

    RedisPubSub -->|Server-Sent Events| LiveFeed
    Postgres -->|Kueri Agregasi| AnalyticsUI
```

---

## Mengapa Memisahkan Jalur Ingestion & Analitik?

Dalam operasional produk digital, lonjakan trafik (*flash sale*, kampanye marketing, atau rilis fitur baru) sering membanjiri server dengan puluhan ribu event dalam hitungan detik.

<CardGrid>
  <Card title="⚡ Jalur Cepat (Ingestion Path)" icon="rocket">
    Endpoint `/api/v1/ingest` hanya bertugas memvalidasi *API Key* di memori RAM dan memasukkan event ke antrean *Redis Streams*. Klien menerima respon `202 Accepted` dalam waktu **1-2 milidetik**.
  </Card>
  <Card title="📊 Jalur Analitik (Query Path)" icon="chart">
    Kueri berat seperti *Sequential Funnels* dan *Retention Cohort* membaca data langsung dari PostgreSQL tanpa pernah mengganggu kestabilan penerimaan data baru.
  </Card>
</CardGrid>

---

## Gambaran Komponen Utama

| Komponen | Teknologi | Fungsi Utama Bagi Pengguna |
| :--- | :--- | :--- |
| **Ingestion Gateway** | Go 1.23 + Fiber | Pintu gerbang berkecepatan tinggi penerima data telemetry dari SDK. |
| **Stream Buffer** | Redis 7 Streams | Menampung lonjakan lalu lintas data agar aplikasi Anda tidak mengalami *timeout*. |
| **Worker Engine** | Go Background Daemon | Memastikan setiap event diproses secara andal dan bebas duplikasi. |
| **Auth Service** | Bun + Better-Auth | Mengelola akun, *Two-Factor Authentication (2FA)*, dan hak akses tim (*RBAC*). |
| **Web Dashboard** | SvelteKit 5 + Tailwind | Visualisasi data real-time, funnel konversi, live tail stream, dan widget analitik. |
