---
title: Konfigurasi Environment
description: Referensi variabel lingkungan untuk seluruh layanan Kinetiq.
---

Berikut adalah daftar variabel lingkungan (*environment variables*) yang digunakan oleh setiap komponen:

## 1. API Server (`apps/api`)

| Variabel | Tipe | Default | Keterangan |
| :--- | :--- | :--- | :--- |
| `PORT` | `number` | `8080` | Port listen server Go Fiber |
| `DATABASE_URL` | `string` | `postgres://...` | Connection string PostgreSQL Primary (Writer) |
| `DATABASE_READ_REPLICA_URL` | `string` | `""` | Connection string PostgreSQL Read Replica (opsional; fallback ke Primary jika kosong/down) |
| `DB_MAX_OPEN_CONNS` | `number` | `25` | Batas maksimum koneksi terbuka per pool database |
| `DB_MAX_IDLE_CONNS` | `number` | `10` | Jumlah koneksi idle minimum per pool database |
| `DB_SLOW_QUERY_THRESHOLD_MS` | `number` | `200` | Ambang batas durasi query (ms) untuk peringatan slow query |
| `REDIS_URL` | `string` | `redis://localhost:6379` | URL koneksi broker Redis |
| `INTERNAL_AUTH_SECRET` | `string` | `secret` | Kunci simetris untuk introspeksi auth |

---

## 2. Auth Service (`apps/auth`)

| Variabel | Tipe | Default | Keterangan |
| :--- | :--- | :--- | :--- |
| `PORT` | `number` | `3001` | Port listen server Hono |
| `BETTER_AUTH_SECRET` | `string` | `...` | Secret key enkripsi session |
| `BETTER_AUTH_URL` | `string` | `http://localhost:3001` | Base URL auth service |
| `SSO_ENABLED` | `boolean` | `false` | Mengaktifkan autentikasi enterprise SSO (Fase 29) |
| `SSO_PROVIDER` | `string` | `null` | Protokol SSO aktif (`saml`, `oidc`, atau `ldap`) |
| `SSO_ONLY` | `boolean` | `false` | Menegakkan mode SSO-only dan menonaktifkan login kata sandi lokal |
