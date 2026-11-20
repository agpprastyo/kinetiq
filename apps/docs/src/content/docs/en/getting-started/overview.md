---
title: System Overview & Architecture
description: Kinetiq real-time product analytics architecture and end-to-end data flow.
---

import { Card, CardGrid } from '@astrojs/starlight/components';

**Kinetiq** is a developer-first, real-time product analytics platform built to ingest tens of thousands of telemetry events per second with sub-millisecond latency, while isolating analytical query load from the ingestion gateway.

---

## End-to-End Data Flow

The diagram below details the journey of an event from dispatch to real-time dashboard visualization:

```mermaid
flowchart TD
    subgraph Clients["Client Applications"]
        Web["Web Apps (Browser SDK)"]
        Mobile["Mobile & IoT Apps"]
        Backend["Server / Backend Services"]
    end

    subgraph Gateway["API Ingestion Gateway (Go Fiber)"]
        Verify["Verify API Key (<0.5ms via Redis)"]
        Sanitize["Validate & Sanitize JSON Payload"]
    end

    subgraph Buffer["In-Memory Message Buffer"]
        RedisStream["Redis Streams (events:stream)"]
    end

    subgraph Processing["Background Worker Daemon"]
        Worker["Batch Consumer (1,000 items/batch)"]
        DLQ["Dead-Letter Queue (DLQ) Triage"]
    end

    subgraph Storage["Storage & Real-Time Relay"]
        Postgres[("PostgreSQL 16 (Partitions & Index)")]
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
    Worker -->|Idempotent Batch Insert| Postgres
    Worker -->|Fatal Errors| DLQ
    Worker -->|Publish Event| RedisPubSub

    RedisPubSub -->|Server-Sent Events| LiveFeed
    Postgres -->|Aggregation Queries| AnalyticsUI
```

---

## Decoupled Ingestion & Query Paths

During marketing campaigns or seasonal traffic spikes, applications generate sudden bursts of telemetry.

<CardGrid>
  <Card title="⚡ High-Speed Ingestion Path" icon="rocket">
    The `/api/v1/ingest` gateway verifies API keys in Redis memory and pushes payloads into *Redis Streams*. Clients receive a `202 Accepted` response in **1–2 milliseconds**.
  </Card>
  <Card title="📊 Analytical Query Path" icon="chart">
    Heavy calculations such as *Sequential Funnels* and *Cohort Retention* read indexed PostgreSQL partitions without affecting ingestion throughput.
  </Card>
</CardGrid>

---

## Core Components Overview

| Component | Technology | Primary Function |
| :--- | :--- | :--- |
| **Ingestion Gateway** | Go 1.23 + Fiber | High-speed entrypoint validating telemetry payloads from client SDKs. |
| **Stream Buffer** | Redis 7 Streams | In-memory message buffer absorbing traffic spikes. |
| **Worker Engine** | Go Background Daemon | Reliably processes batches with idempotency and dead-letter routing. |
| **Auth Service** | Bun + Better-Auth | Manages user accounts, 2FA, session tokens, and team RBAC permissions. |
| **Web Dashboard** | SvelteKit 5 + Tailwind | Real-time live tail inspector, conversion funnels, and customizable widgets. |
