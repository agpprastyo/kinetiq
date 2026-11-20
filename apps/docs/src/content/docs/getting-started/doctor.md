---
title: Diagnostik Preflight (kinetiq doctor)
description: Periksa environment, resource host, port, PostgreSQL, Redis, Auth, dan TLS instance self-hosted dengan satu perintah.
---

Perintah **`kinetiq doctor`** (Issue #146) menjalankan rangkaian pemeriksaan preflight & kesehatan, lalu menampilkan status `PASS` / `WARN` / `FAIL` beserta saran perbaikan.

```bash
kinetiq doctor          # output tabel berwarna
kinetiq doctor --json   # JSON untuk log / tiket support
```

Exit code `1` bila ada minimal satu `FAIL`, selain itu `0` — cocok untuk CI atau skrip deploy. Set `NO_COLOR=1` untuk menonaktifkan warna. Seluruh pemeriksaan dibatasi timeout 60 detik.

## Daftar Pemeriksaan

| Kategori | Cek | Kriteria |
| :--- | :--- | :--- |
| `env` | `DATABASE_URL`, `REDIS_URL`, `AUTH_BASE_URL`, `AUTH_INTERNAL_SECRET`, `PUBLIC_APP_URL` | Wajib di-set (FAIL bila kosong) |
| `system` | RAM | ≥ 2GB |
| `system` | Disk | ≥ 20GB kosong di direktori kerja |
| `system` | Container engine | Docker atau Podman terpasang |
| `ports` | 80, 443, 3000, 8080 | WARN bila sudah dipakai (abaikan jika itu Kinetiq sendiri) |
| `database` | Connection, Version, TimescaleDB, Migrations | Latensi koneksi, PostgreSQL 15+, ekstensi `timescaledb`, `schema_migrations` tidak `dirty` |
| `redis` | Connection, Stream trimming | `PING` + latensi; panjang `events:stream` ≤ 2× cap (1.000.000) |
| `auth` | Health | `GET $AUTH_BASE_URL/health` = 200 |
| `network` | Public URL, TLS certificate | `PUBLIC_APP_URL` dapat diakses; sertifikat HTTPS valid (WARN < 14 hari, FAIL bila kedaluwarsa) |

## Contoh Output

```text
[PASS] database  Connection         latency 3ms
[FAIL] database  Migrations         dirty at version 22
       fix: Fix the failed migration, then: migrate force <version>
[WARN] ports     Port 80            in use
       fix: Stop the process bound to port 80 (ss -ltnp | grep :80) unless it is Kinetiq itself

18 passed, 1 warnings, 1 failed
```

Format JSON:

```json
{
  "results": [
    { "category": "database", "name": "Connection", "status": "PASS", "detail": "latency 3ms" }
  ],
  "pass": 18, "warn": 1, "fail": 1
}
```

> [!TIP]
> Jalankan `kinetiq doctor` setelah [instalasi](/getting-started/installer-and-airgap/), sebelum [`kinetiq upgrade`](/getting-started/upgrade/), dan lampirkan output `--json` saat membuka tiket support (tidak memuat nilai secret).
