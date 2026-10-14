# 09 --- Observability and Load Test

## 1. Logging

Use structured logs (JSON in deployed environment) with: - timestamp,
level, service, message - request ID/correlation ID - route/template
rather than full sensitive URL - project ID where appropriate - event
count/batch size - queue operation outcome - error category

Never log: - Better Auth session cookie/token - passwords - raw project
API keys - `AUTH_INTERNAL_SECRET` - complete event properties by default

Sanitize user-controlled strings to avoid log injection.

## 2. Health endpoints

Each service should expose an appropriate health endpoint: - `/healthz`:
process is alive. - `/readyz`: required dependencies are available
enough to serve traffic.

For Go API, readiness may check PostgreSQL and Redis with short
timeouts. Worker readiness should reflect its ability to connect to
Redis and PostgreSQL. Do not make liveness depend on a slow database
query.

## 3. Metrics

Expose Prometheus-format `/metrics` from API and worker if practical.

Minimum metrics: - `http_requests_total` by method/route/status. -
`http_request_duration_seconds` histogram. -
`ingest_events_received_total`. - `ingest_events_accepted_total`. -
`ingest_requests_rejected_total` by safe reason category. -
`queue_messages_pending` or equivalent pending count. -
`queue_oldest_pending_age_seconds` if available. -
`worker_events_persisted_total`. - `worker_retries_total`. -
`worker_dead_letter_total`. - `analytics_cache_hits_total` and
`analytics_cache_misses_total`. - DB operation duration for important
query classes if instrumentation remains lightweight.

Avoid unbounded metric labels such as raw event names, user IDs, API
keys, or arbitrary project IDs.

## 4. Load-test objective

Use k6 to make the performance story reproducible, not to invent
impressive numbers.

Test scenarios: 1. Ingestion with realistic valid event payloads. 2.
Analytics summary/volume queries with warm cache. 3. Analytics queries
with cold cache if feasible. 4. Mixed ingestion and analytics traffic.
5. Optional failure scenario while worker is restarted.

Keep test data, command, environment, machine specs, concurrency,
duration, and result files documented.

## 5. Suggested initial test profile

Start conservatively: - 10 virtual users for 1 minute as smoke test. -
Then 25--50 virtual users for 3--5 minutes, subject to local hardware. -
Use a unique event ID per logical event and reuse it on retries. - Do
not run against production data. - Separate API acceptance latency from
time-to-dashboard persistence.

Record: - requests/sec - accepted events/sec - p50/p95/p99 ingestion
latency - error rate by status - time from accepted to persisted -
worker throughput - queue depth over time - analytics p95 latency - DB
CPU/memory and container resource limits if available

These are test targets/measurements, not promised performance
guarantees. Never state a numeric result until the test has actually
run.

## 6. Benchmark report template

``` text
Date:
Git commit:
Machine/OS:
Docker resource limits:
PostgreSQL/Redis versions:
Scenario:
VUs and duration:
Payload size:
Requests/sec:
Accepted events/sec:
p50/p95/p99:
Error rate:
Queue depth at start/end:
Time-to-persist p50/p95:
Analytics p95:
Bottleneck observed:
Change made:
Result after change:
```
