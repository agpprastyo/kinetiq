---
title: Panduan Cepat (Quickstart)
description: Panduan langkah demi langkah mengirim event analitik pertama Anda dan memverifikasinya di live dashboard dalam 5 menit.
---

Ikuti 3 langkah praktis berikut untuk mulai melacak aktivitas pengguna dengan Kinetiq.

---

### Langkah 1: Ambil Kredensial API Key Proyek

Sebelum dapat mengirimkan event, Anda memerlukan **API Key** yang valid dari dashboard proyek:

1. Buka Dashboard Kinetiq di browser Anda: `http://localhost:5173`.
2. Masuk ke akun Anda atau daftar melalui menu **Sign Up**.
3. Pada menu navigasi sebelah kiri, pilih **Project Settings** lalu klik tab **API Keys**.
4. Salin kunci publik yang berawalan `sp_live_` (misalnya: `sp_live_9f83a1b...`).

> [!TIP]
> Kunci dengan awalan `sp_live_` aman digunakan pada aplikasi backend maupun aplikasi web klien Anda.

---

### Langkah 2: Kirim Event Pertama Anda

Pilih metode integrasi yang paling sesuai dengan tumpukan teknologi (*tech stack*) aplikasi Anda:

#### Opsi A: cURL (Terminal / HTTP REST)

Kirim permintaan `POST` langsung ke gateway ingestion:

```bash title="curl"
curl -X POST http://localhost:8080/api/v1/ingest \
  -H "Content-Type: application/json" \
  -H "X-API-Key: sp_live_YOUR_API_KEY" \
  -d '{
    "events": [
      {
        "event_name": "checkout_completed",
        "user_id": "usr_94821",
        "properties": {
          "total_amount": 750000,
          "currency": "IDR",
          "payment_method": "qris",
          "items_count": 3
        }
      }
    ]
  }'
```

#### Opsi B: TypeScript / Browser SDK

Pasang SDK resmi Kinetiq melalui package manager:

```bash
bun add @kinetiq/sdk
```

Inisialisasi klien dan rekam event interaksi pengguna:

```typescript title="analytics.ts"
import { KinetiqClient } from '@kinetiq/sdk';

// 1. Inisialisasi klien analitik
export const kinetiq = new KinetiqClient({
  endpoint: 'http://localhost:8080',
  apiKey: 'sp_live_YOUR_API_KEY',
  batchSize: 20,           // Mengirim otomatis setelah terkumpul 20 event
  flushIntervalMs: 2000,   // Atau mengirim otomatis setiap 2 detik
});

// 2. Rekam event interaksi pengguna
await kinetiq.track('checkout_completed', {
  total_amount: 750000,
  currency: 'IDR',
  payment_method: 'qris',
  items_count: 3,
}, 'usr_94821');
```

#### Opsi C: Node.js / Backend Server

Contoh pemanggilan di sisi backend controller Express / Fastify:

```javascript title="server.js"
import { KinetiqClient } from '@kinetiq/sdk';

const kinetiq = new KinetiqClient({
  endpoint: process.env.KINETIQ_URL || 'http://localhost:8080',
  apiKey: process.env.KINETIQ_API_KEY,
});

app.post('/api/checkout', async (req, res) => {
  // Catat transaksi ke Kinetiq di latar belakang
  kinetiq.track('checkout_completed', {
    order_id: req.body.orderId,
    total_amount: req.body.amount,
  }, req.user.id);

  res.json({ success: true });
});
```

#### Respon HTTP Gateway

Server Kinetiq akan langsung merespons dengan status **`202 Accepted`** dalam waktu 1-2 milidetik:

```json title="Response 202 Accepted"
{
  "status": "accepted",
  "queued_count": 1,
  "ingested_at": "2026-10-23T12:00:00Z"
}
```

---

### Langkah 3: Verifikasi Event di Dashboard Real-Time

Begitu event terkirim, Anda dapat langsung mengamati datanya secara interaktif:

1. Buka kembali dashboard Kinetiq dan klik menu **Live Stream**.
2. Event `checkout_completed` akan muncul seketika secara live via *Server-Sent Events (SSE)* lengkap dengan label waktu.
3. Klik baris event tersebut untuk menginspeksi seluruh metadata JSON (seperti `total_amount` dan `payment_method`).
4. Buka tab **Top Events** dan **Volume** untuk melihat metrik agregasi otomatis dari seluruh event yang masuk.
