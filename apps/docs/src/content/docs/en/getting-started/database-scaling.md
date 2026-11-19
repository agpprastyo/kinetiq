---
title: Database Performance & Read Replica Routing
description: Primary/replica connection pool splitting, automatic failover to primary, and slow query detection for high-volume analytics workloads.
---

**Database Query Performance & Read Replica Routing** (Phase 19) enables the API server to split write traffic (event ingestion and mutations) from heavy analytical read queries by routing reads to a dedicated PostgreSQL Read Replica with automatic failover.

---

## `DBRouting` & Pool Split Architecture

`database.Router` (`apps/api/internal/database/router.go`) manages two `pgxpool.Pool` instances:

- **`Writer()`**: Always routes write operations (inserts, updates, deletes, transactional outbox) to the Primary node (`DATABASE_URL`).
- **`Reader()`**: Routes analytical read queries to the Read Replica (`DATABASE_READ_REPLICA_URL`) whenever the replica is healthy (`readerOK == true`).
- **Automatic Failover**: When `Ping()` detects that the Read Replica is unreachable (2-second timeout), `readerOK` is flipped to `false` and `Reader()` transparently falls back to the Primary writer pool with zero downtime.

---

## Configuration Variables

Configure the following environment variables in `apps/api`:

| Variable | Default | Description |
| :--- | :--- | :--- |
| `DATABASE_URL` | `postgres://...` | Primary PostgreSQL connection string (Writer) |
| `DATABASE_READ_REPLICA_URL` | `""` (empty) | Optional Read Replica connection string (when unset, reads use Primary) |
| `DB_MAX_OPEN_CONNS` | `25` | Maximum open connections per pool |
| `DB_MAX_IDLE_CONNS` | `10` | Minimum idle connections retained in pool |
| `DB_SLOW_QUERY_THRESHOLD_MS` | `200` | Slow query warning threshold in milliseconds |

---

## Slow Query Logging

`database.WithSlowQueryLog(logger, threshold, queryName, fn)` instruments query execution times and emits a structured `slog` warning (`slow database query detected`) whenever a query exceeds `DB_SLOW_QUERY_THRESHOLD_MS`.
