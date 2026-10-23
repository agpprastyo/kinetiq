---
title: Pipeline Ingestion & Streaming
description: Penjelasan mendalam mengenai arsitektur ingestion, Redis Stream buffering, dan background worker.
---

Pipeline Ingestion adalah jantung utama Tilik, dibangun dengan fokus pada **latensi rendah**, **ketahanan terhadap lonjakan trafik**, dan **jaminan nol data hilang**.

## 1. Verifikasi Kunci API Berkecepatan Tinggi

Setiap permintaan HTTP POST ke `/api/v1/ingest` divalidasi melalui header `X-API-Key`.
- **Cache Redis**: Kunci API yang valid di-cache di Redis (`apikey:<hash>`).
- Validasi dilakukan dalam waktu **sub-milidetik (< 0.5ms)** tanpa menyentuh PostgreSQL secara langsung.
- Status proyek yang dinonaktifkan (`is_active = false`) atau kunci kedaluwarsa langsung ditolak dengan kode status `401 Unauthorized` atau `403 Forbidden`.

---

## 2. Buffer Redis Streams (`events:stream`)

Alih-alih langsung menyimpan event ke database relasional pada setiap request masuk, API Server mengeksekusi perintah Redis `XADD`:
```redis
XADD events:stream * project_id <uuid> event_name "button_click" payload <json>
```
Keuntungan mekanisme ini:
- Endpoint ingestion merespons klien dengan status `202 Accepted` dalam hitungan 1-2 milidetik.
- Sistem mampu menampung lonjakan puluhan ribu event per detik saat terjadi flash sale atau event besar.

---

## 3. Background Go Worker

Background worker berjalan secara mandiri dan mengonsumsi data dari antrean menggunakan **Consumer Group** (`streampulse_workers`):
1. **Batch Fetch**: Worker mengambil hingga 1.000 pesan sekaligus via `XREADGROUP`.
2. **Idempotent Database Flush**: Event disisipkan ke PostgreSQL menggunakan pola `ON CONFLICT (id) DO NOTHING` sehingga duplikasi payload jaringan aman dari error integritas.
3. **Dead-Letter Queue (DLQ)**: Jika terjadi kegagalan fatal (misal skema corrupt), event dipindahkan ke tabel DLQ untuk diinspeksi.
4. **Pub/Sub Relay**: Worker mem-publish event ke channel Redis Pub/Sub untuk disiarkan ke dashboard via Server-Sent Events (SSE).
