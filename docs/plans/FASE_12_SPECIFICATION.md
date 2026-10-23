# Technical Specification: Fase 12 — High-Throughput Pipeline Optimization & Custom Insights Advanced Aggregations

## 1. Overview & Objective
Fase 12 berfokus pada dua area peningkatan performa dan analitik produk:
1. **High-Throughput Ingestion Pipeline**:
   - Optimalisasi pipeline ingestion HTTP API dan Redis Streams batching agar sanggup menangani lonjakan beban tinggi (>2.000 event/detik) dengan $p99 < 20\text{ms}$.
   - Peningkatan efisiensi worker consumer PostgreSQL batch insert.
2. **Custom Insights Advanced Aggregations**:
   - Menambahkan agregasi numerik lanjutan pada custom widget: `avg_property`, `min_property`, dan `max_property`.
   - Menambahkan dukungan filter rentang waktu per-widget (`24h`, `7d`, `30d`, `all`).

---

## 2. Technical Details & Changes

### A. Ingestion Pipeline Optimization
- **Files**:
  - `apps/api/internal/ingestion/service.go`
  - `apps/api/internal/worker/consumer.go`
- **Spesifikasi**:
  - Minimalisasi alokasi heap saat proses serialisasi JSON batch di goroutine HTTP.
  - Chunking optimal pada `pipe.Exec(ctx)` jika batch payload sangat besar (>250 event).
  - Naikkan default `BatchSize` di `DefaultConfig()` consumer worker menjadi 100-200 event dengan batch insert efisien ke database PostgreSQL.

### B. Custom Insights Advanced Aggregations
- **Files**:
  - `apps/api/internal/insight/models.go`
  - `apps/api/internal/insight/repository.go`
  - `apps/api/internal/insight/service.go`
  - `apps/api/internal/insight/handler.go`
  - `apps/web/src/lib/api.ts`
  - `apps/web/src/routes/app/projects/[projectId]/+page.svelte` (atau modal builder widget)
- **Spesifikasi SQL Aggregation**:
  - `avg_property`:
    ```sql
    SELECT COALESCE(AVG((properties->>'%s')::numeric), 0)::float8
    FROM events
    WHERE project_id = $1 AND event_name = $2
      AND (properties->>'%s') ~ '^-?[0-9]+(\.[0-9]+)?$';
    ```
  - `min_property`:
    ```sql
    SELECT COALESCE(MIN((properties->>'%s')::numeric), 0)::float8
    FROM events
    WHERE project_id = $1 AND event_name = $2
      AND (properties->>'%s') ~ '^-?[0-9]+(\.[0-9]+)?$';
    ```
  - `max_property`:
    ```sql
    SELECT COALESCE(MAX((properties->>'%s')::numeric), 0)::float8
    FROM events
    WHERE project_id = $1 AND event_name = $2
      AND (properties->>'%s') ~ '^-?[0-9]+(\.[0-9]+)?$';
    ```
- **Guards & Edge Cases**:
  - Field non-numerik atau string kosong harus diabaikan via regex guard dan mengembalikan `0`, bukan SQL error / panic.
  - Nilai desimal dan bilangan negatif harus didukung dengan benar.

---

## 3. Acceptance Criteria & Quality Gates

- [ ] **Backend Tests**:
  - Unit test `TestComputeValue_AdvancedAggregations` (`avg_property`, `min_property`, `max_property`) lulus dengan cakupan variasi payload numerik dan non-numerik.
  - Jalankan `go test ./internal/insight/... ./internal/ingestion/... ./internal/worker/...`.
- [ ] **Frontend Validation**:
  - Type definition TypeScript mencakup enum agregasi baru.
  - Jalankan `bun run check && bun run build` pada `apps/web` tanpa error tipe data.
