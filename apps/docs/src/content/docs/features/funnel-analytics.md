---
title: Analitik & Sequential Funnels
description: Panduan melacak alur konversi pengguna secara bertahap dan mendeteksi titik drop-off.
---

Fitur **Sequential Funnels** memungkinkan tim produk melacak perjalanan pengguna dari langkah awal (misal *Landing Page*) hingga konversi akhir (*Payment Success*).

## Konsep Dasar Funnel

Funnel dihitung secara berurutan (*strictly sequential*):
- Pengguna hanya dihitung masuk ke **Langkah 2** jika mereka telah menyelesaikan **Langkah 1** sebelum Langkah 2 terjadi.
- Rentang waktu konversi dapat ditentukan (misal: dalam jendela 24 jam atau 7 hari).

### Visualisasi Drop-Off

Dashboard Kinetiq menyajikan:
1. **Conversion Rate (%)**: Persentase pengguna yang berhasil menyelesaikan seluruh tahapan.
2. **Drop-Off Percentage**: Titik di mana pengguna paling banyak meninggalkan alur proses.
3. **Median Completion Time**: Estimasi waktu yang dibutuhkan pengguna normal untuk berpindah dari satu tahap ke tahap berikutnya.

---

## Endpoint API Analitik Funnel

```http
POST /api/v1/analytics/funnel
Content-Type: application/json
Authorization: Bearer <session_or_key>

{
  "steps": [
    { "event_name": "view_product" },
    { "event_name": "add_to_cart" },
    { "event_name": "checkout_started" },
    { "event_name": "payment_completed" }
  ],
  "timeframe_days": 14
}
```
