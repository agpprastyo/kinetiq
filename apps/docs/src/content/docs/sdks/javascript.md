---
title: JavaScript & TypeScript SDK
description: Dokumentasi lengkap SDK klien (@tilik/sdk) untuk peramban dan aplikasi frontend.
---

import { Tabs, TabItem } from '@astrojs/starlight/components';

Pustaka `@tilik/sdk` adalah SDK resmi client-side untuk merekam event pengguna dengan overhead CPU/jaringan minimal.

## Instalasi

```bash
bun add @tilik/sdk
```

---

## Konfigurasi Klien

```typescript
import { StreamPulseClient } from '@tilik/sdk';

export const analytics = new StreamPulseClient({
  endpoint: 'http://localhost:8080',   // URL Ingestion Server Tilik
  apiKey: 'sp_live_YOUR_API_KEY',      // Kunci API Proyek Anda
  batchSize: 20,                       // Flush otomatis saat antrean mencapai 20 event
  flushIntervalMs: 2000,               // Atau flush otomatis setiap 2 detik
  maxRetries: 3,                       // Upaya pengiriman ulang saat jaringan putus
  debug: false,
  onError: (err) => {
    console.error('[Tilik SDK Error]:', err.message);
  }
});
```

---

## Panduan Metode API

### `track(eventName, properties, userId?)`
Menambahkan event ke antrean memori.

```typescript
await analytics.track('article_read', {
  article_id: 'art-102',
  category: 'engineering',
  read_time_seconds: 185
}, 'user_881');
```

### `flush()`
Mengirimkan seluruh event yang tertahan di antrean tanpa menunggu interval timer. Sangat dianjurkan dipanggil sebelum navigasi atau penutupan tab:

```typescript
window.addEventListener('beforeunload', () => {
  analytics.flush();
});
```
