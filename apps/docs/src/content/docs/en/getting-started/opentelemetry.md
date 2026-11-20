---
title: OpenTelemetry & Prometheus Metrics
description: Opt-in OTel configuration, p95/p99 latency histograms, token-protected /metrics, and the bundled Grafana dashboard for self-hosted Kinetiq.
---

**Phase 24** (Issue #93) adds the OpenTelemetry instrumentation foundation, HTTP latency histograms, `/metrics` protection, and a Prometheus + Grafana monitoring profile.

## Environment Configuration

| Variable | Default | Purpose |
| :--- | :--- | :--- |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | empty (off) | OTLP collector endpoint. Empty = tracing disabled, zero overhead |
| `OTEL_SERVICE_NAME` | `kinetiq-api` | Service name on traces |
| `OTEL_TRACES_SAMPLER_ARG` | `0.1` | Head-based sampling ratio (0.0–1.0) |
| `METRICS_AUTH_TOKEN` | empty | When set, `/metrics` requires `Authorization: Bearer <token>` |

On boot the API logs `otel_enabled` and `metrics_auth_enabled` in its config summary (secret values are never printed).

> [!NOTE]
> Cross-service request correlation (API ↔ Auth) uses the W3C `traceparent` and `X-Request-ID` headers; `trace_id` is included in structured JSON logs. Span/log attributes must never contain API keys, event bodies, emails, or raw IPs.

## Latency Histogram (p95/p99)

`http_request_duration_seconds` is now a **histogram** (buckets `0.005`–`10` seconds) labelled by `method`, `route`, `status`. Example p99 query:

```text
histogram_quantile(0.99, sum by (le, route) (rate(http_request_duration_seconds_bucket[5m])))
```

## Protecting `/metrics`

```bash
# .env
METRICS_AUTH_TOKEN=$(openssl rand -hex 32)

curl -H "Authorization: Bearer $METRICS_AUTH_TOKEN" http://localhost:8080/metrics
```

Without a matching header the endpoint returns `401 {"error":"unauthorized"}`. Add the same token to your Prometheus scrape config (`authorization.credentials`).

## Monitoring Stack

```bash
docker compose -f deploy/monitoring/docker-compose.monitoring.yml up -d
```

- Prometheus: `http://localhost:9090` (scrape config `deploy/monitoring/prometheus/prometheus.yml`).
- Grafana: datasource and dashboard are auto-provisioned — `deploy/monitoring/grafana/kinetiq-overview.json` (EPS, accepted vs rejected, worker retries/DLQ, p95/p99 latency, cache hit ratio, Redis stream lag).

Alert rules, Alertmanager, and exporters are covered in [Monitoring, Backup & DR](/en/getting-started/observability-and-dr/).
