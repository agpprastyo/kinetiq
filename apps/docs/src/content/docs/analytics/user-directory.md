---
title: User Directory Explorer & Activity Timeline
description: Eksplorasi profil pengguna berdasarkan distinct_id dan telusuri linimasa aktivitas event secara kronologis.
---

**User Directory Explorer** (Fase 15) memungkinkan tim produk dan engineering menelusuri seluruh pengguna aktif (`distinct_id`) dalam sebuah proyek serta memeriksa urutan aktivitas (*activity timeline*) setiap pengguna secara kronologis.

---

## Fitur Utama

1. **Direktori Pengguna Berpaginasi**: Pencarian cepat berdasarkan `distinct_id` dengan ringkasan total event, waktu pertama kali terlihat (*first seen*), dan aktivitas terakhir (*last seen*).
2. **Linimasa Aktivitas Kronologis**: Menampilkan daftar lengkap event yang dipicu oleh satu `distinct_id` beserta payload JSON `properties` untuk debugging alur pengguna dan konversi.
3. **Optimasi Indeks Database**: Menggunakan indeks khusus `distinct_id` pada tabel `events` (migrasi `000018_add_distinct_id_indexing`) serta caching Redis untuk menjaga latensi query tetap rendah.

---

## Antarmuka Dashboard

Akses direktori pengguna langsung dari navigasi proyek:

```text
/app/projects/[projectId]/users
```

Dari halaman ini, Anda dapat:
- Mencari pengguna tertentu berdasarkan `distinct_id`.
- Memilih baris pengguna untuk membuka panel **Activity Timeline** secara langsung.
- Memeriksa properti mentah (*event properties*) pada setiap peristiwa.

---

## Referensi REST API

### 1. Daftar Pengguna Proyek

```http
GET /api/v1/projects/:projectID/analytics/users?search=&page=1&limit=20
```

Mengembalikan pengguna unik (`distinct_id`) beserta metrik agregat aktivitas sebagai `{ items, pagination }` (paginasi offset, lihat [Paginasi](/api-reference/pagination/)).

### 2. Linimasa Aktivitas Pengguna

```http
GET /api/v1/projects/:projectID/analytics/users/:distinctId/timeline?limit=50&cursor=
```

Mengembalikan event terbaru hingga terlama untuk `distinctId` di dalam proyek `:projectID` sebagai `{ items, pagination }` dengan paginasi cursor (`next_cursor`, `has_more`).
