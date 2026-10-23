---
title: Konfigurasi Environment
description: Referensi variabel lingkungan untuk seluruh layanan Tilik.
---

Berikut adalah daftar variabel lingkungan (*environment variables*) yang digunakan oleh setiap komponen:

## 1. API Server (`apps/api`)

| Variabel | Tipe | Default | Keterangan |
| :--- | :--- | :--- | :--- |
| `PORT` | `number` | `8080` | Port listen server Go Fiber |
| `DATABASE_URL` | `string` | `postgres://...` | Connection string PostgreSQL |
| `REDIS_URL` | `string` | `redis://localhost:6379` | URL koneksi broker Redis |
| `INTERNAL_AUTH_SECRET` | `string` | `secret` | Kunci simetris untuk introspeksi auth |

---

## 2. Auth Service (`apps/auth`)

| Variabel | Tipe | Default | Keterangan |
| :--- | :--- | :--- | :--- |
| `PORT` | `number` | `3001` | Port listen server Hono |
| `BETTER_AUTH_SECRET` | `string` | `...` | Secret key enkripsi session |
| `BETTER_AUTH_URL` | `string` | `http://localhost:3001` | Base URL auth service |
