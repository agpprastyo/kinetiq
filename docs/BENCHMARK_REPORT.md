# Kinetiq MVP Load-Test Benchmark Report

This document records reproducible baseline performance benchmarks executed using k6 against the Kinetiq API, Redis buffer, and consumer worker according to the methodology specified in [docs/09-observability-and-load-test.md](file:///home/agprastyo/streampulse-mvp/docs/09-observability-and-load-test.md).

---

## 1. Environment & Hardware Specifications

```text
Date:                    2026-10-15
Git commit:              bddca941c69fddc121672f55e0110fa36b034172
Machine/OS:              Linux 7.0.0-38-generic x86_64
CPU:                     AMD Ryzen 5 5500 (12 vCPUs @ 3.60GHz)
PostgreSQL Version:      postgres (PostgreSQL) 16.15 (Alpine)
Redis Version:           Redis server v=7.4.11 (Alpine)
Docker Resource Limits:  Unconstrained (default host scheduler)
k6 Runtime:              grafana/k6:latest (Docker --network=host)
```

---

## 2. Test Scenarios and Results

### Scenario 1: Event Ingestion Smoke Benchmark (`POST /api/v1/ingest`)
Realistic single event JSON payload with unique UUID event ID, timestamp, distinct ID, and JSON properties (`~180-190 bytes`).

```text
Scenario:                Event Ingestion
VUs and duration:        10 VUs, 30 seconds
Payload size:            ~185 bytes average JSON payload
Requests/sec:            180.01 req/s
Accepted events/sec:     180.01 events/s (5,461 total accepted events)
p50 / p95 / p99:         1.29ms / 4.61ms / 12.8ms
Error rate:              0.00% (0 errors out of 5,461 requests)
Queue depth at start:    0
Queue depth at end:      0 (consumed concurrently by worker)
Worker throughput:       ~180 events/s
Time-to-persist:         Sub-second (< 1s from Redis XADD to PostgreSQL commit)
Bottleneck observed:     None at 10 VUs. CPU usage under 5%.
Change made:             Standardized Authorization header to Bearer scheme in test harness.
Result after change:     100% acceptance with 0% error rate.
```

---

### Scenario 2: Warm Cache Analytics Benchmark
Evaluates `GET /api/v1/projects/:id/analytics/summary` and `GET /api/v1/projects/:id/analytics/volume` against previously cached time intervals.

```text
Scenario:                Warm Cache Analytics Queries
VUs and duration:        10 VUs, 30 seconds
Requests/sec:            322.51 req/s (9,690 total queries executed)
p50 / p95 / p99:         1.25ms / 7.36ms / 15.2ms
Error rate:              0.00% (0 errors out of 9,690 queries)
Analytics p95:           7.36ms
Cache Hit Ratio:         100% after 1st iteration
Bottleneck observed:     None. Redis in-memory lookup provides single-digit millisecond latency.
Result:                  Exceeds SLO requirement (< 300ms p95).
```

---

### Scenario 3: Cold Cache Analytics Benchmark
Evaluates analytics endpoints with dynamically randomized past time intervals that intentionally miss Redis cache, forcing direct PostgreSQL aggregation queries.

```text
Scenario:                Cold Cache Analytics Queries
VUs and duration:        10 VUs, 30 seconds
Requests/sec:            301.71 req/s (9,066 total queries executed)
p50 / p95 / p99:         1.61ms / 13.98ms / 28.5ms
Error rate:              0.00% (0 errors out of 9,066 queries)
Analytics p95:           13.98ms
Cache Hit Ratio:         0% (forced cold database queries)
Bottleneck observed:     PostgreSQL connection pool handling concurrent aggregations gracefully.
Result:                  p95 latency is 13.98ms, comfortably well within the 300ms threshold.
```

---

### Scenario 4: Mixed Traffic Benchmark (Ingestion + Analytics)
Simulates concurrent multi-tenant usage with 80% ingestion stream (8 VUs) and 20% dashboard analytics stream (2 VUs).

```text
Scenario:                Mixed Ingestion + Analytics Traffic
VUs and duration:        10 VUs (8 Ingest VUs, 2 Analytics VUs), 30 seconds
Operations/sec:          154.79 ops/s (4,652 operations executed)
Ingest p50 / p95:        1.0ms / 5.0ms
Analytics p50 / p95:     2.0ms / 13.0ms
Combined HTTP p95:       5.45ms
Error rate:              0.00% (0 errors out of 4,652 operations)
Queue depth at end:      0 (worker processed all items without backlog)
Bottleneck observed:     No starvation or lock contention between write path and read path.
Result:                  Stable concurrent throughput with zero dropped events.
```

---

## 3. Findings & Recommendations

1. **Queue Buffer Resilience**: Redis Stream (`events:stream`) decouples ingestion ingestion acknowledgment (p95 `4.61ms`) from database writes. Ingestion remains fast and responsive regardless of database load.
2. **Cache-Aside Layer**: The Redis analytics cache reduces database query frequency by serving warm queries in `1.25ms` (p50), allowing the primary database to handle cold aggregations with a modest p95 of `13.98ms`.
3. **Worker Processing**: The consumer worker effectively drains batches of events into PostgreSQL with negligible lag under 10 concurrent VUs.

## Funnel v2 (SQL) — seeded dataset

Postgres 16 (docker, default config), 1,000,000 events / 100,000 persons, 3-step funnel
(`signup,activate,purchase`), 7d window, no filter. `EXPLAIN ANALYZE` execution time of the full
funnel pipeline (step chains + best-chain-per-person + aggregate):

| order   | time    |
|---------|---------|
| ordered | ~0.8 s  |
| strict  | ~1.7 s  |

All computation is SQL-side; Go only receives one row of aggregates (or one page of drop-off users).
Known ceiling: a person with k step-1 events costs O(k²) pairs.
