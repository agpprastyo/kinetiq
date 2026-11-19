---
title: Database Performance & Read Replica Routing
description: Pemisahan pool koneksi Writer/Reader, failover otomatis ke Primary, dan deteksi slow query untuk beban analitik skala besar.
---

**Database Query Performance & Read Replica Routing** (Fase 19) memungkinkan API memisahkan lalu lintas tulis (*ingestion/mutasi*) dan lalu lintas baca berat (*query analitik*) ke PostgreSQL Read Replica terpisah dengan failover otomatis.

---

## Arsitektur `DBRouting` & Pool Split

Komponen `database.Router` (`apps/api/internal/database/router.go`) mengelola dua `pgxpool.Pool`:

- **`Writer()`**: Selalu mengarahkan operasi tulis (*insert, update, delete, transactional outbox*) ke node Primary (`DATABASE_URL`).
- **`Reader()`**: Mengarahkan query baca analitik ke Read Replica (`DATABASE_READ_REPLICA_URL`) selama replika dalam keadaan sehat (`readerOK == true`).
- **Failover Otomatis**: Saat pemeriksaan kesehatan `Ping()` mendeteksi Read Replica gagal merespons (timeout 2 detik), `readerOK` diubah menjadi `false` dan `Reader()` secara transparan melakukan *fallback* ke Primary Writer Pool tanpa menjatuhkan layanan (`/readyz` tetap sehat selama Primary aktif).

---

## Variabel Konfigurasi

Tambahkan variabel berikut pada lingkungan `apps/api`:

| Variabel | Default | Keterangan |
| :--- | :--- | :--- |
| `DATABASE_URL` | `postgres://...` | Connection string PostgreSQL Primary (Writer) |
| `DATABASE_READ_REPLICA_URL` | `""` (kosong) | Connection string Read Replica (opsional; jika kosong, semua baca diarahkan ke Primary) |
| `DB_MAX_OPEN_CONNS` | `25` | Batas maksimum koneksi terbuka per pool |
| `DB_MAX_IDLE_CONNS` | `10` | Jumlah koneksi idle minimum yang dipertahankan |
| `DB_SLOW_QUERY_THRESHOLD_MS` | `200` | Ambang batas durasi query (ms) sebelum dicatat sebagai peringatan slow query |

---

## Deteksi Slow Query

Helper `database.WithSlowQueryLog(logger, threshold, queryName, fn)` mengukur durasi eksekusi setiap query analitik dan mencatat peringatan terstruktur (`slow database query detected`) melalui `slog` apabila durasi melampaui `DB_SLOW_QUERY_THRESHOLD_MS`.
