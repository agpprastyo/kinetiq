# 📚 Dokumentasi Teknis & Produk Kinetiq (ex-Kinetiq)

Selamat datang di repositori dokumentasi **Kinetiq**. Folder ini dirancang agar developer, arsitek, dan manajer produk dapat memahami seluruh arsitektur sistem, alur data, status pengerjaan, dan panduan pengujian secara terstruktur dan cepat.

---

## 🗺️ Peta Navigasi Cepat (Quick Navigation Index)

| Topik / Dokumen | Deskripsi Singkat | Audiens Utama |
| :--- | :--- | :--- |
| [**ROADMAP.md**](./ROADMAP.md) | **Master Roadmap & Status Fase 0 s/d 5 (100% Selesai)** | Seluruh Tim / PM |
| [**01-architecture.md**](./01-architecture.md) | Diagram arsitektur sistem, boundary service (Web, Auth, API, Worker, Redis, DB) | Backend & Architect |
| [**00-product-scope.md**](./00-product-scope.md) | Problem statement, target user, dan batasan ruang lingkup produk | PM & Frontend |
| [**02-repository-and-development.md**](./02-repository-and-development.md) | Panduan monorepo, instalasi lokal, dependensi, dan perintah Make | Developer |
| [**03-authentication-and-authorization.md**](./03-authentication-and-authorization.md) | Better-Auth, TOTP 2FA, Multi-Tenant RBAC, dan Introspeksi Sesi Go | Backend & Auth |
| [**04-data-model-and-migrations.md**](./04-data-model-and-migrations.md) | Skema database PostgreSQL, indexing (BRIN/GIN), dan siklus migrasi | Database & Backend |
| [**05-event-ingestion-and-queue.md**](./05-event-ingestion-and-queue.md) | Ingestion pipeline, Redis Streams, Worker consumer groups, dan DLQ replay | Ingestion & Infra |
| [**06-analytics-api.md**](./06-analytics-api.md) | Spesifikasi query analytics, Cache-Aside Redis, dan agregasi data | Backend |
| [**07-dashboard.md**](./07-dashboard.md) | Spesifikasi interaksi dashboard web, SSE real-time stream, dan funnels | Frontend |
| [**DASHBOARD_REDESIGN_SPEC.md**](./DASHBOARD_REDESIGN_SPEC.md) | Desain sistem Quixotic Soft-Emerald Bento UI & panduan komponen SvelteKit | UI/UX & Frontend |
| [**08-testing-and-quality.md**](./08-testing-and-quality.md) | Strategi pengujian unit, integration, edge cases, dan coverage threshold | QA & Dev |
| [**QA_WORKFLOW.md**](./QA_WORKFLOW.md) | SOP alur kerja QA, matriks cakupan tes otomatis, dan *Anti-Redundant QA Rule* | QA & Dev |
| [**09-observability-and-load-test.md**](./09-observability-and-load-test.md) | Metrics Prometheus/OpenTelemetry, logging JSON slog, dan panduan k6 load test | SRE & Infra |
| [**BENCHMARK_REPORT.md**](./BENCHMARK_REPORT.md) | Hasil benchmark baseline k6 (Ingestion, Cache Analytics, Mixed Load) | SRE & Infra |
| [**ARCHITECTURE_DECISIONS.md**](./ARCHITECTURE_DECISIONS.md) | Catatan keputusan teknis penting (ADR: Better-Auth, Redis Streams, dll.) | Tim Engineering |

---

## 🏛️ Arsitektur Sistem Global

```mermaid
flowchart TD
    Client["Client Apps / SDK (@kinetiq/sdk)"] -->|"POST /api/v1/ingest (Bearer API Key)"| API["API Service (Go Fiber :8080)"]
    Web["Web Dashboard (SvelteKit 5 :5173)"] -->|"Session Cookie"| API
    Web -->|"Better-Auth Client"| Auth["Auth Service (Bun/Hono :3001)"]
    API -->|"POST /internal/session/introspect"| Auth

    API -->|"XADD (events:stream)"| Redis[("Redis 7 (Streams, Cache, Quotas)")]
    Worker["Worker Daemon (Go Consumer)"] -->|"XREADGROUP / XACK"| Redis
    Worker -->|"ON CONFLICT DO NOTHING (Batch Insert)"| Postgres[("PostgreSQL 16 (App & Auth Store)")]
    Worker -->|"Dead-Letter Payload"| DLQ[("DLQ: event_dead_letters")]

    API -->|"Cache-Aside (analytics:...)"| Redis
    API -->|"Aggregations (Summary, Volume, Funnels)"| Postgres
    Admin["Backoffice / DLQ UI"] -->|"POST /admin/dlq/replay"| API
    API -.->|"Re-enqueue Payload"| Redis
```

---

## 🚀 Perintah Dasar Pengembang (Quick CLI Reference)

Semua perintah standar menggunakan runtime `bun` dan `make`:

```bash
# Menjalankan seluruh sistem (Infra + Auth + API + Worker + Web)
make run

# Memeriksa status kesehatan servis
make status

# Menjalankan linter & typecheck (Go vet, TypeScript, Svelte check)
make lint

# Menjalankan seluruh suite pengujian otomatis
make test

# Memeriksa ambang batas test coverage (minimal 70.0%)
make test-coverage

# Menghentikan semua proses latar belakang
make stop
```
