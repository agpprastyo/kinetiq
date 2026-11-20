---
title: OpenTelemetry & Metrik Prometheus
description: Konfigurasi OTel opt-in, histogram latensi p95/p99, proteksi /metrics dengan token, dan dashboard Grafana bawaan untuk Kinetiq self-hosted.
---

**Fase 24** (Issue #93) menambahkan fondasi instrumentasi OpenTelemetry, histogram latensi HTTP, proteksi endpoint `/metrics`, dan profil monitoring Prometheus + Grafana.

## Konfigurasi Environment

| Variabel | Default | Fungsi |
| :--- | :--- | :--- |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | kosong (off) | Endpoint OTLP collector. Kosong = tracing nonaktif, tanpa overhead |
| `OTEL_SERVICE_NAME` | `kinetiq-api` | Nama service pada trace |
| `OTEL_TRACES_SAMPLER_ARG` | `0.1` | Rasio head-based sampling (0.0–1.0) |
| `METRICS_AUTH_TOKEN` | kosong | Jika di-set, `/metrics` wajib header `Authorization: Bearer <token>` |

Saat boot, API mencatat `otel_enabled` dan `metrics_auth_enabled` di log konfigurasi (nilai rahasia tidak pernah dicetak).

> [!NOTE]
> Korelasi request lintas service (API ↔ Auth) memakai header W3C `traceparent` dan `X-Request-ID`; `trace_id` ikut tercatat di log JSON terstruktur. Atribut span/log tidak boleh memuat API key, body event, email, atau IP mentah.

## Histogram Latensi (p95/p99)

Metrik `http_request_duration_seconds` kini bertipe **histogram** (bucket `0.005`–`10` detik) dengan label `method`, `route`, `status`. Contoh kueri p99:

```text
histogram_quantile(0.99, sum by (le, route) (rate(http_request_duration_seconds_bucket[5m])))
```

## Proteksi `/metrics`

```bash
# .env
METRICS_AUTH_TOKEN=$(openssl rand -hex 32)

curl -H "Authorization: Bearer $METRICS_AUTH_TOKEN" http://localhost:8080/metrics
```

Tanpa header yang cocok, endpoint mengembalikan `401 {"error":"unauthorized"}`. Tambahkan token yang sama ke konfigurasi scrape Prometheus (`authorization.credentials`).

## Stack Monitoring

```bash
docker compose -f deploy/monitoring/docker-compose.monitoring.yml up -d
```

- Prometheus: `http://localhost:9090` (scrape config `deploy/monitoring/prometheus/prometheus.yml`).
- Grafana: datasource & dashboard ter-provision otomatis — `deploy/monitoring/grafana/kinetiq-overview.json` (EPS, accepted vs rejected, retry/DLQ worker, latensi p95/p99, cache hit ratio, lag Redis stream).

Aturan alert, Alertmanager, dan exporter lengkap dijelaskan di [Monitoring, Backup & DR](/getting-started/observability-and-dr/).
