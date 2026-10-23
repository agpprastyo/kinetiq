# Technical Specification: Fase 19 — Database Query Performance & Read Replica Routing

> **Template Reference**: Performance & Reliability PRD (`docs/templates/PRD_PERFORMANCE_TEMPLATE.md`)
> **Target Worktree**: `Core Dev`
> **Owner (PM)**: `project-manager`
> **Status**: `Backlog / Specs` -> `Todo`
> **Priority**: `P2-Medium`

---

## 1. Overview & Context

- **Initiative Name**: Database Query Performance & Read Replica Routing
- **Target Release / Fase**: Fase 19
- **Owner**: `project-manager`
- **Target Worktree**: `Core Dev`
- **Priority**: `P2-Medium`

### Background & Bottleneck Context
Saat ini, aplikasi Tilik (`apps/api`) menggunakan koneksi tunggal (`*pgxpool.Pool`) yang melayani seluruh operasi tulis (*writes/mutations*) dan operasi baca analitik (*analytical reads, aggregations, live counts, cohort queries*).
Ketika volume ingest event meningkat atau saat user membuka dashboard analitik dengan filter rentang waktu panjang (30-90 hari):
1. **Connection Contention**: Kueri analitik agregasi yang membutuhkan waktu 200–800ms mengunci pool koneksi, berpotensi membuat worker batch inserter atau endpoint ingest API menunggu ketersediaan koneksi (*connection exhaustion*).
2. **Missing Replica Splitting**: Infrastruktur belum memiliki mekanisme pemisahan kueri mutasi (`INSERT`, `UPDATE`, `DELETE`) ke Primary Writer DB vs kueri pembacaan (`SELECT`) ke Read Replica Pool.
3. **Slow Query Visibility**: Belum ada pencatatan metrik otomatis dan logging terstruktur untuk kueri yang berjalan melebihi ambang batas toleransi (Slow Query Threshold > 200ms).

### Affected Workflow
- `POST /api/v1/projects/:projectId/events` (Ingestion batch consumer insertion)
- `GET /api/v1/projects/:projectId/analytics/...` (Aggregations, Funnel, Top Events)
- `POST /api/v1/projects/:projectId/insights/query` (Custom dynamic aggregations & saved charts)
- `GET /api/v1/projects/:projectId/analytics/users/...` (User explorer & activity timeline)

---

## 2. Baselines, SLO Targets & Performance Budget

| Metrik | Current Baseline (Single Node) | Target SLO (Fase 19) | Performance Budget (Max Tolerable) |
|---|---|---|---|
| **Analytical Query P50** | ~120 ms | **< 35 ms** | 60 ms |
| **Analytical Query P95** | ~750 ms | **< 150 ms** | 250 ms |
| **Ingestion Worker Batch Inserter Latency** | ~45 ms / batch (100 evts) | **< 15 ms / batch** | 25 ms / batch |
| **Max Concurrent Analytical QPS** | ~80 req/s (Pool saturates) | **> 400 req/s** | Min: 300 req/s |
| **Primary Writer DB CPU Load** | 70% peak under analytical load | **< 25% peak** | Max: 40% |

---

## 3. Load Profile & Known Bottlenecks

1. **Analytical Read vs Transactional Write Contention**:
   - Write pattern: High-frequency append-only streaming (`INSERT INTO events (...) VALUES (...)`).
   - Read pattern: Heavy aggregations with `FILTER`, `DATE_TRUNC`, and `jsonb` property lookups.
2. **PostgreSQL / TimescaleDB Execution Profile**:
   - Kueri agregasi rentang waktu panjang memicu sequential scans jika index komposit tidak mencakup `(project_id, occurred_at)`.
   - Mengalihkan kueri `SELECT` ke Read Replica membebaskan CPU Primary node untuk ingestion writes murni.

---

## 4. Technical Scope & Strategy

### In Scope
1. **Dual Pool Database Architecture (`apps/api/internal/config` & `apps/api/internal/app`)**:
   - `DATABASE_URL`: Primary Writer connection string.
   - `DATABASE_READ_REPLICA_URL`: Opsional. Jika disetel, inisialisasi pool kedua (`ReadPool`). Jika kosong, fallback otomatis ke `PrimaryPool`.
2. **Transparent DB Selector / Router (`apps/api/internal/database`)**:
   - Interface `DBEngine` yang mengekspos method:
     - `Writer() *pgxpool.Pool` (untuk mutasi, batch insert, dan transaksi)
     - `Reader() *pgxpool.Pool` (untuk analytics, insights, dan query `SELECT`)
3. **Automated Read-Replica Fallback & Health Degrade**:
   - Jika Read Replica mengalami kegagalan jaringan (*timeout* / *circuit broken*), kueri otomatis dialihkan ke Primary Writer tanpa melempar HTTP 500 ke klien.
4. **Slow Query Interceptor & Logging**:
   - Middleware/wrapper query yang mencatat log peringatan `WARN: slow query detected` jika eksekusi kueri > 200ms beserta durasi, SQL template, dan context trace ID.
5. **Database Indexing Enhancements (`migrations/app/`)**:
   - Verifikasi composite indexes pada tabel `events` dan `insights` untuk filter berbasis waktu.

### Non-Goals (Out of Scope)
- Mengimplementasikan database sharding multi-node (Citus / distributed hypertable multi-cluster).
- Mengubah database engine utama menjadi ClickHouse pada fase ini.
- Automatic write-after-read consistency leasing (kueri analitik mentolerir *eventual consistency / replication lag* < 1 detik).

---

## 5. Engineering Requirements & Implementation Details

### A. Environment Configuration (`apps/api/internal/config/config.go`)
```go
type Config struct {
    // ...
    DatabaseURL            string `env:"DATABASE_URL" envDefault:"postgres://streampulse:streampulse@localhost:5432/streampulse?sslmode=disable"`
    DatabaseReadReplicaURL string `env:"DATABASE_READ_REPLICA_URL" envDefault:""` // Opsional: Read replica pool
    DBMaxOpenConns         int    `env:"DB_MAX_OPEN_CONNS" envDefault:"25"`
    DBMaxIdleConns         int    `env:"DB_MAX_IDLE_CONNS" envDefault:"10"`
    DBSlowQueryThresholdMs int64  `env:"DB_SLOW_QUERY_THRESHOLD_MS" envDefault:"200"`
    // ...
}
```

### B. Router Engine (`apps/api/internal/database/router.go`)
```go
type DBRouting interface {
    Writer() *pgxpool.Pool
    Reader() *pgxpool.Pool
    Close()
    Ping(ctx context.Context) error
}

type Router struct {
    writerPool *pgxpool.Pool
    readerPool *pgxpool.Pool // nil jika tidak ada replica, fallback ke writer
    logger     *slog.Logger
}
```
- Method `Reader()`:
  - Mengembalikan `readerPool` jika aktif dan sehat.
  - Fallback ke `writerPool` jika `readerPool == nil`.

### C. Slow Query Context Logger (`apps/api/internal/database/tracer.go`)
- Wrapper eksekusi query dengan context timeout dan log latency:
  ```go
  start := time.Now()
  // execute query...
  duration := time.Since(start)
  if duration > time.Duration(thresholdMs)*time.Millisecond {
      logger.Warn("slow database query detected",
          slog.Duration("duration", duration),
          slog.String("query", queryName),
      )
  }
  ```

### D. Docker Compose Dev Environment (`docker-compose.yml`)
- Sediakan profil opsional atau konfigurasi environment untuk simulasi database replication / replica container dalam pengujian lokal.

---

## 6. Acceptance Criteria (Checklist)

### Architecture & Routing:
- [ ] Konfigurasi `DATABASE_READ_REPLICA_URL` didukung di `internal/config`.
- [ ] Ketika `DATABASE_READ_REPLICA_URL` tidak disetel, aplikasi berfungsi 100% normal dengan menggunakan Primary pool sebagai fallback Reader.
- [ ] Ketika `DATABASE_READ_REPLICA_URL` disetel, seluruh kueri service analitik (`analytics`, `insight`) otomatis dialihkan ke `Reader()`.
- [ ] Kueri mutasi (`project`, `ingestion worker`, `alerting state`, `auth`) dipastikan 100% tetap menggunakan `Writer()`.

### Reliability & Resilience:
- [ ] Unit & Seam test `TestDBRouter_ReplicaFailover`:
  - Jika Read Replica ditutup / offline, pemanggilan `Reader()` melakukan failover transparan ke Primary tanpa melempar error koneksi ke aplikasi.
- [ ] Slow query tracer terverifikasi: Kueri yang disimulasikan > 200ms mencatat log terstruktur `slow database query detected`.

### Quality & Regression Gates:
- [ ] Benchmark Go `BenchmarkAnalyticsQueries` membuktikan throughput kueri baca meningkat dan tidak membebani pool write.
- [ ] Seluruh unit test Golang lulus: `go test ./...`.
- [ ] Linting dan build frontend web lulus: `bun run check && bun run build`.

---

## 7. Edge Cases & Guardrails

- **Edge Case 1 (Replication Lag)**: Event yang baru saja di-ingest 10ms lalu mungkin belum langsung terlihat di Read Replica. Untuk dashboard analitik, ini dapat ditoleransi (*eventually consistent*). Jika kueri membutuhkan konsistensi instan (*strong consistency*), kueri dapat secara eksplisit memanggil `Writer()`.
- **Edge Case 2 (Pool Starvation)**: Konfigurasi `MaxConns` terpisah antara Primary (misal 25) dan Replica (misal 50) menjamin heavy reporting tidak memakan koneksi pipeline ingestion.
- **Guardrail**: Dilarang menjalankan query `INSERT / UPDATE / DELETE` pada pool `Reader()`.

---

## 8. Target Files
- `apps/api/internal/config/config.go`
- `apps/api/internal/database/router.go` (new)
- `apps/api/internal/database/router_test.go` (new)
- `apps/api/internal/app/container.go` (update injection)
- `apps/api/internal/app/app.go` (`/readyz` check untuk replica)
- `apps/api/internal/analytics/repository.go` (gunakan `Reader()`)
- `apps/api/internal/insight/repository.go` (gunakan `Reader()`)
- `migrations/app/` (jika dibutuhkan index tambahan)
