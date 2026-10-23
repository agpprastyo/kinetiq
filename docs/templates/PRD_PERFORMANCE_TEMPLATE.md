# PRD Template: Performance & Reliability

> **Gunakan template ini untuk:** Optimasi latensi query database, peningkatan throughput antrean / worker pipeline, pemisahan read-replica routing, indexing, mitigasi memory leak, dan pemenuhan Target SLO.

---

## 1. Overview & Context
- **Initiative Name**: [Nama Inisiatif, contoh: Database Query Performance & Read Replica Routing]
- **Target Release / Fase**: [Contoh: Fase 19]
- **Owner (PM)**: `project-manager`
- **Target Worktree**: `Core Dev`
- **Priority**: `P1-High` / `P2-Medium`

### Background & Bottleneck Context
[Penjelasan alur/query yang lambat, gejala high load, atau degradasi performa yang terjadi.]

### Affected Workflow
[Alur kerja atau endpoint yang terkena dampak, misal: `/api/v1/projects/:id/insights/query`, consumer worker batch ingestion, dll.]

---

## 2. Baselines, SLO Targets & Performance Budget
| Metrik | Current Baseline | Target SLO | Performance Budget (Max Tolerable) |
|---|---|---|---|
| **P50 Latency** | [Contoh: 120ms] | [Contoh: < 30ms] | [Contoh: 50ms] |
| **P95 / P99 Latency** | [Contoh: 850ms] | [Contoh: < 150ms] | [Contoh: 250ms] |
| **Throughput / QPS** | [Contoh: 500 req/s] | [Contoh: > 2,500 req/s] | [Min: 2,000 req/s] |
| **Database Load / CPU** | [Contoh: 85% peak] | [Contoh: < 40% peak] | [Max: 60%] |

---

## 3. Load Profile & Known Bottlenecks
- **Query / Execution Profile**: [Jelaskan query SQL berat, sequential scan, missing composite index, atau lock contention]
- **Concurrency Pattern**: [Pola traffic: burst write vs read-heavy analytical dashboards]
- **Resource Constraints**: [Batas connection pool, memory footprint, buffer pool size]

---

## 4. Technical Scope & Strategy
### In Scope
- [Optimasi 1: Penambahan composite index / hypertables chunk interval tuning]
- [Optimasi 2: Dual connection pool (Primary Writer vs Secondary Read Replica)]
- [Optimasi 3: In-memory LRU / Redis cache layer untuk query analytics agregat]

### Non-Goals (Out of Scope)
- [Non-Goal 1: Sharding database multi-node]
- [Non-Goal 2: Mengubah struktur schema events utama secara breaking]

---

## 5. Engineering Requirements & Implementation Details
- **REQ-PERF-001**: [Detail koneksi database pool read vs write]
- **REQ-PERF-002**: [Fallback mechanism jika Read Replica mengalami replication lag atau offline]
- **REQ-PERF-003**: [Automated query timeout & slow-query logging (> 200ms)]
- **REQ-PERF-004**: [Connection pool lifecycle & idle connection reaping]

---

## 6. Acceptance Criteria (Checklist)
- [ ] **Benchmark Test**: Benchmark Go (`go test -bench=.`) membuktikan peningkatan throughput minimal 2x lipat.
- [ ] **Replica Routing**: Query `SELECT` murni otomatis dialihkan ke replica pool; transaksi `INSERT/UPDATE/DELETE` tetap ke primary.
- [ ] **Graceful Degrade**: Jika connection ke replica terputus, sistem secara transparan fallback ke primary tanpa error 500 ke pengguna.
- [ ] **Zero Regression**: Semua test fungsional yang sudah ada (`bun test`, `go test ./...`) tetap 100% PASS.

---

## 7. Monitoring & Regression Guardrails
- **Telemetry & Metrics**: [Prometheus metrics yang diekspos: query_duration_seconds, db_pool_active_conns]
- **Alert Trigger**: [Alert jika replication lag > 5 detik atau connection pool exhaustion > 90%]

---

## 8. Target Files
- `apps/api/internal/config/config.go`
- `apps/api/internal/app/db.go` / repository layer
- `docker-compose.yml` (konfigurasi replica container untuk dev/test)
