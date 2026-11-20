---
title: Custom Insights & Agregasi Lanjutan
description: Panduan membuat widget analitik kustom dengan fungsi matematika SUM, AVG, MIN, MAX pada properti event.
---

import { Tabs, TabItem, Card, CardGrid } from '@astrojs/starlight/components';

Fitur **Custom Insights & Advanced Aggregations** memungkinkan Anda melangkah lebih jauh dari sekadar menghitung jumlah event (*event count*). Anda kini dapat menganalisis nilai numerik di dalam payload properti JSON, seperti total nominal transaksi, rata-rata durasi checkout, atau nilai belanja tertinggi.

---

## 1. Fungsi Agregasi Numerik yang Didukung

Selain metrik standar `COUNT`, Kinetiq mendukung 4 fungsi agregasi tingkat lanjut:

<CardGrid>
  <Card title="SUM (Penjumlahan)" icon="seti:calculator">
    Menjumlahkan seluruh nilai properti numerik (misal: total omzet dari properti `cart_value` atau `amount`).
  </Card>
  <Card title="AVG (Rata-Rata)" icon="chart">
    Menghitung nilai rata-rata dari properti (misal: rata-rata waktu loading `load_time_ms` atau *average order value*).
  </Card>
  <Card title="MIN (Nilai Minimum)" icon="down-caret">
    Mencari nilai terkecil yang terekam pada properti tertentu selama periode waktu yang dipilih.
  </Card>
  <Card title="MAX (Nilai Maksimum)" icon="up-caret">
    Mencari nilai puncak/terbesar (misal: transaksi terbesar `max_transaction_value`).
  </Card>
</CardGrid>

---

## 2. Cara Menggunakan di Dashboard

```mermaid
flowchart LR
    A["Buka Project Overview"] --> B["Klik 'Create Custom Insight'"]
    B --> C["Pilih Target Event (misal: checkout_completed)"]
    C --> D["Pilih Tipe Agregasi (SUM / AVG / MIN / MAX)"]
    D --> E["Tentukan Nama Properti Numerik (misal: amount)"]
    E --> F["Simpan & Sematkan ke Bento Dashboard"]
```

1. Di halaman utama proyek, klik tombol **Create Custom Insight**.
2. Beri judul grafik Anda (misalnya: *"Total Pendapatan Harian"*).
3. Pilih **Event Name** target (misal: `checkout_completed`).
4. Pada dropdown **Aggregation**, pilih salah satu: `COUNT`, `SUM`, `AVG`, `MIN`, atau `MAX`.
5. Masukkan **Target Property** yang berisi angka di payload JSON (misal: `amount` atau `duration_seconds`).
6. Klik **Save Widget**. Kartu metrik baru akan langsung tersemat dan ter-update secara berkala di dashboard Anda.

---

## 3. Query via REST API

Anda juga dapat mengeksekusi kueri agregasi lanjutan secara terprogram melalui REST API:

```bash title="Terminal"
curl -X POST http://localhost:8080/api/v1/projects/YOUR_PROJECT_ID/insights/query \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_SESSION_TOKEN" \
  -d '{
    "event_name": "checkout_completed",
    "aggregation": "AVG",
    "property_name": "amount",
    "timeframe": "7d"
  }'
```

#### Contoh Respon API

```json title="Response 200 OK"
{
  "event_name": "checkout_completed",
  "aggregation": "AVG",
  "property_name": "amount",
  "computed_value": 475200.50,
  "data_points": 1420,
  "unit": "currency"
}
```
