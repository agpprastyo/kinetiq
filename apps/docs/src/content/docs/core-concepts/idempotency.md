---
title: Panduan Integrasi Bebas Duplikasi
description: Cara memastikan event analitik Anda terkirim secara andal tanpa risiko duplikasi data saat koneksi terputus.
---

import { Tabs, TabItem } from '@astrojs/starlight/components';

Saat aplikasi klien (web atau mobile) berada dalam kondisi sinyal lemah atau jaringan tidak stabil, mekanisme *retry* otomatis berisiko mengirimkan event yang sama lebih dari satu kali (*duplicate events*).

Tilik telah dirancang dengan jaminan **idempotensi data di tingkat platform**, sehingga Anda tidak perlu khawatir metrik analitik atau funnel Anda terdistorsi.

---

## 1. Bagaimana Idempotensi Bekerja untuk Anda?

Setiap kali Anda memanggil fungsi `.track()`, SDK Tilik secara otomatis menyematkan sebuah identifier unik berstandar UUID ke dalam properti payload (`event_id` / `id`).

```mermaid
sequenceDiagram
    autonumber
    participant App as Aplikasi Klien (SDK)
    participant API as Ingestion Gateway
    participant Engine as Tilik Analytics Engine

    App->>API: POST /api/v1/ingest (Event ID: "evt_9981")
    Note over App,API: Jaringan Timeout sebelum terima respon 202
    App->>API: Retry Otomatis: POST /api/v1/ingest (Event ID: "evt_9981")
    API->>Engine: Teruskan Event ID: "evt_9981"
    Engine->>Engine: Cek Keberadaan Event ID
    Note over Engine: Event "evt_9981" sudah pernah dicatat!
    Engine-->>API: Abaikan Duplikasi (Idempotent Safe)
    API-->>App: Status 202 Accepted (Terkirim Sukses)
```

Jika permintaan pertama sebenarnya sudah sampai di server namun responsnya terputus di jalan (*network timeout*), pengiriman ulang (*retry*) berikutnya yang membawa ID yang sama **tidak akan pernah dihitung ganda**.

---

## 2. Praktik Terbaik di Sisi Klien

Jika Anda menggunakan HTTP cURL atau custom fetch tanpa SDK resmi, Anda cukup menyertakan kolom `id` unik pada setiap objek event:

<Tabs>
  <TabItem label="HTTP REST API">
```json {4}
{
  "events": [
    {
      "id": "c8a6f3b0-1092-4d82-b7e3-08f3d1b948c2",
      "event_name": "payment_submitted",
      "user_id": "usr_771",
      "properties": {
        "invoice_no": "INV-2026-10-001",
        "amount": 250000
      }
    }
  ]
}
```
  </TabItem>
  <TabItem label="TypeScript / Browser SDK">
```typescript
import { StreamPulseClient } from '@tilik/sdk';

const analytics = new StreamPulseClient({
  endpoint: 'http://localhost:8080',
  apiKey: 'sp_live_YOUR_KEY',
  maxRetries: 3, // Otomatis retry hingga 3x jika koneksi putus
});

// SDK otomatis membuat ID unik untuk setiap panggilan track()
await analytics.track('payment_submitted', {
  invoice_no: 'INV-2026-10-001',
  amount: 250000,
});
```
  </TabItem>
</Tabs>

> [!TIP]
> Saat mencatat transaksi penting (seperti *checkout* atau *pembayaran*), Anda disarankan menyertakan Nomor Invoice atau Order ID Anda sebagai bagian dari properti untuk memudahkan penelusuran di *Live Stream Tail*.
