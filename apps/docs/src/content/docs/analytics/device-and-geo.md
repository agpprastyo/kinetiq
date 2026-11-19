---
title: Client Fingerprinting & Geo-IP / Device Breakdown
description: Pengayaan otomatis metadata perangkat, sistem operasi, browser, dan lokasi geografis saat ingestion tanpa menyimpan IP mentah.
---

**Ingestion Intelligence** (Fase 16) memperkaya setiap event yang masuk di jalur `POST /api/v1/ingest` dengan informasi perangkat, browser, sistem operasi, serta kode negara secara otomatis dan berorientasi privasi (*privacy-first*).

---

## Cara Kerja `FastEnricher`

Pada layer ingestion (`apps/api/internal/ingestion/enricher.go`), `FastEnricher` memproses header HTTP masuk secara cepat (*zero-dependency*) dan menghasilkan struktur `ClientMetadata`:

| Field | Nilai Contoh | Sumber Resolusi |
| :--- | :--- | :--- |
| `country` | `ID`, `US`, `LOCAL`, `unknown` | Header negara dari reverse proxy / CDN (mis. `CF-IPCountry`), atau `LOCAL` untuk IP loopback/privat |
| `city` | `""` (opsional) | Metadata kota jika tersedia |
| `device_type` | `desktop`, `mobile`, `tablet`, `bot`, `unknown` | Parsing `User-Agent` (termasuk deteksi bot/crawler) |
| `os` | `iOS`, `Android`, `macOS`, `Windows`, `Linux`, `unknown` | Parsing `User-Agent` |
| `browser` | `Chrome`, `Edge`, `Firefox`, `Safari`, `other` | Parsing `User-Agent` terurut |

### Privasi & Deteksi Bot
- **Tanpa Penyimpanan IP Mentah**: Alamat IP klien hanya digunakan sementara di memori untuk menentukan status jaringan lokal/privat dan tidak disimpan sebagai PII mentah pada properti analitik.
- **Bot Filtering**: User-Agent yang mengandung pola crawler (`bot`, `spider`, `crawl`, `slurp`, `mediapartners`) otomatis ditandai sebagai `device_type: "bot"`.

---

## Dashboard & REST API

Komponen visual **`DeviceAndGeoBreakdown`** terintegrasi langsung pada halaman ringkasan proyek (`/app/projects/[projectId]`) dengan dukungan caching Redis.

### 1. Breakdown Perangkat, OS & Browser

```http
GET /api/v1/projects/:projectID/analytics/breakdown/devices
```

Mengembalikan distribusi jumlah event berdasarkan `device_type`, `os`, dan `browser` dalam rentang waktu yang dipilih.

### 2. Breakdown Geografis (Negara)

```http
GET /api/v1/projects/:projectID/analytics/breakdown/geo
```

Mengembalikan distribusi event berdasarkan kode negara (`country`).
