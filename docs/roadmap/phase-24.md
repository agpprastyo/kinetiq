## 📋 Fase 24: OpenTelemetry Instrumentation & Monitoring Stack *(Observability)*



Melengkapi observabilitas yang sudah ada (W3C `traceparent`, `/metrics` Prometheus, `slog` JSON) dengan OTel SDK resmi dan stack monitoring siap pakai untuk **Self-Hosted** maupun **Cloud**:

- [ ] **1. OTel SDK & OTLP Exporter (opt-in)**:
  - Integrasi `go.opentelemetry.io/otel` di API & Worker; aktif hanya jika `OTEL_EXPORTER_OTLP_ENDPOINT` di-set (default: off, zero overhead).
  - Span otomatis untuk HTTP (Fiber), pgx (SQL), dan Redis; propagasi konteks ke service Auth (Bun/Hono).
- [ ] **2. Self-Hosted Monitoring Profile**:
  - `docker-compose.monitoring.yml` opsional (Prometheus + Grafana) dengan dashboard `kinetiq-overview.json` (ingestion EPS, worker lag, DLQ, p99 latency, cache hit ratio).
- [ ] **3. Cloud Observability**:
  - Konfigurasi OTLP ke APM terkelola (Grafana Cloud/Honeycomb/Datadog), alert SLO dasar, dan sampling (head-based).

---

