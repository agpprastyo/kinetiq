# PRD & Technical Specification: Fase 24 — OpenTelemetry Instrumentation & Monitoring Stack

> **Template Reference**: `docs/templates/PRD_PERFORMANCE_TEMPLATE.md` / Feature PRD
> **Owner (PM)**: `project-manager` · **Target Worktree**: `Core Dev` (+ `docs` untuk panduan)
> **Status**: `Backlog / Specs` ➔ `Todo` · **Priority**: `P1-High`

---

## 1. Overview & Context

### Kondisi Saat Ini (Audit)
| Kapabilitas | Status | Lokasi |
| :--- | :--- | :--- |
| W3C `traceparent` + `X-Request-ID` propagation | ✅ Ada (manual, tanpa span) | `apps/api/internal/observability/trace.go`, `apps/auth/src/index.ts` |
| Prometheus `/metrics` (HTTP, ingest, worker, cache) | ✅ Ada (hand-rolled, summary tanpa histogram) | `observability/metrics.go` |
| Structured JSON logging (`slog`, trace_id) | ✅ Ada | `observability/logger.go` |
| OTel SDK / OTLP exporter | ❌ Belum | — |
| Span SQL (pgx) & Redis | ❌ Belum | — |
| Grafana dashboard & monitoring compose | ❌ Belum | — |
| Latency histogram (p95/p99 akurat) | ❌ Belum (hanya sum/count) | `metrics.go` |

### Masalah
- Tidak ada waktu per-span untuk mendiagnosis bottleneck (kueri analitik lambat, Redis, worker).
- `/metrics` hanya `summary` sum/count, sehingga p99 tidak bisa dihitung.
- Self-hoster harus merakit dashboard sendiri; Cloud belum punya APM.
- `/metrics` saat ini publik tanpa proteksi (risiko kebocoran informasi operasional).

---

## 2. Goals & Non-Goals

### Goals
1. OTel SDK **opt-in**: aktif hanya bila `OTEL_EXPORTER_OTLP_ENDPOINT` di-set; tanpa itu overhead ≈ nol.
2. Span otomatis: Fiber HTTP, pgx, Redis, dan worker consume loop; trace bersambung ke Auth service lewat `traceparent`.
3. Ganti metrik durasi HTTP menjadi **histogram** (bucket) agar p95/p99 dapat dihitung.
4. Profil monitoring self-hosted opsional + dashboard Grafana siap impor.
5. Amankan `/metrics` (token/bind internal) dan pastikan atribut span tidak membocorkan PII/secret.

### Non-Goals
- Menjalankan/menyediakan backend APM (Jaeger/Tempo) di compose utama.
- Instrumentasi frontend SvelteKit (RUM) — ditunda.
- Migrasi total metrik ke OTel Metrics SDK (tetap Prometheus native pada fase ini).

---

## 3. Technical Design

### A. Konfigurasi (env)
| Variabel | Default | Fungsi |
| :--- | :--- | :--- |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | kosong (off) | Aktifkan tracing OTLP |
| `OTEL_SERVICE_NAME` | `kinetiq-api` / `kinetiq-worker` | Nama service |
| `OTEL_TRACES_SAMPLER_ARG` | `0.1` | Rasio head-based sampling |
| `METRICS_AUTH_TOKEN` | kosong | Jika di-set, `/metrics` wajib `Authorization: Bearer` |

### B. Instrumentasi
- Inisialisasi di `observability/otel.go` (TracerProvider + shutdown graceful); `TraceMiddleware` existing dipertahankan dan di-bridge ke span context agar `trace_id` log = trace OTel.
- pgx: `otelpgx` tracer; Redis: `redisotel`; Fiber: middleware `otelfiber`.
- Atribut dilarang: API key, body event, email, IP mentah (selaras guardrail GDPR Fase 16).

### C. Monitoring Profile
- `deploy/monitoring/docker-compose.monitoring.yml`: Prometheus (scrape `/metrics`) + Grafana provisioned.
- `deploy/monitoring/grafana/kinetiq-overview.json`: panel EPS, accepted vs rejected, worker retries/DLQ, p95/p99 latency, cache hit ratio, Redis stream lag.
- Dokumen di `apps/docs` bagian **Self-Hosted** (tidak memuat detail Cloud/ops).

### D. Cloud
- Panduan internal (bukan docs publik): OTLP ke APM terkelola, SLO awal (availability ingest ≥ 99.9%, p99 ingest < 300 ms), alert burn-rate.

---

## 4. Implementation Steps (Strict TDD)
1. Unit test histogram bucket & format Prometheus; test `/metrics` auth token (401 tanpa token bila diaktifkan).
2. Test OTel init: tanpa endpoint → no-op provider; dengan endpoint → provider aktif (in-memory exporter).
3. Test `trace_id` log == trace id span; propagasi `traceparent` ke Auth.
4. Implementasi + compose monitoring + dashboard JSON; validasi `docker compose config`.

---

## 5. Acceptance Criteria
- [ ] Tanpa `OTEL_EXPORTER_OTLP_ENDPOINT`, perilaku & performa identik dengan sebelumnya (benchmark ingest tidak regresi > 2%).
- [ ] Dengan endpoint, trace memuat span HTTP → Redis enqueue → worker → SQL, satu `trace_id`.
- [ ] `http_request_duration_seconds` berupa histogram; p99 dapat dihitung di Prometheus.
- [ ] `/metrics` terlindungi bila `METRICS_AUTH_TOKEN` di-set; terdokumentasi.
- [ ] `docker-compose.monitoring.yml` + dashboard berjalan dari nol dan menampilkan data.
- [ ] Tidak ada PII/secret pada atribut span (diverifikasi test).
- [ ] Kode sanitized export (Fase 22) tetap ter-compile; tidak ada referensi ke komponen cloud.
- [ ] `make lint && make test-unit && make test-component` hijau.
