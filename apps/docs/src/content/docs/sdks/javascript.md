---
title: JavaScript & TypeScript SDK
description: Dokumentasi lengkap SDK klien (@kinetiq/sdk) dengan offline persistence (IndexedDB/localStorage) dan telemetry resilience.
---

Pustaka `@kinetiq/sdk` adalah SDK resmi client-side untuk merekam event pengguna dengan dukungan *batching*, antrean persisten offline (**IndexedDB** / **localStorage**), sinkronisasi otomatis saat kembali online, serta flush aman saat tab ditutup (Fase 20).

## Instalasi

```bash
bun add @kinetiq/sdk
```

---

## Konfigurasi Klien (`KinetiqConfig`)

```typescript
import { KinetiqClient } from '@kinetiq/sdk';

export const analytics = new KinetiqClient({
  endpoint: 'http://localhost:8080',      // URL Ingestion Server
  apiKey: 'sp_live_YOUR_API_KEY',         // Kunci API Proyek Anda
  maxBatchSize: 50,                       // Flush otomatis saat antrean mencapai 50 event
  maxQueueSize: 1000,                     // Batas kapasitas ring-buffer antrean
  flushIntervalMs: 5000,                  // Flush berkala setiap 5 detik
  defaultUserId: 'user_881',              // distinct_id default (opsional)

  // Fase 20: Offline Persistence & Telemetry Resilience
  storage: 'indexeddb',                   // 'indexeddb' | 'localstorage' | 'memory'
  storageKey: 'kinetiq_telemetry_events', // Key penyimpanan lokal
  autoSyncOnOnline: true,                 // Flush otomatis saat browser kembali online
  flushOnPageHide: true,                  // Flush dengan keepalive saat visibilitychange / pagehide
});
```

---

## Offline Persistence & Storage Adapters

SDK menyediakan 3 adapter `StorageEngine` (`packages/sdk/src/storage/index.ts`):

| Opsi `storage` | Implementasi | Kegunaan |
| :--- | :--- | :--- |
| `'indexeddb'` | `IndexedDBStorage` | Direkomendasikan untuk aplikasi browser bervolume tinggi; otomatis *fallback* ke `LocalStorageAdapter` jika `indexedDB` tidak tersedia |
| `'localstorage'` | `LocalStorageAdapter` | Penyimpanan persisten ringan berbasis `window.localStorage` |
| `'memory'` | `MemoryStorage` | Default untuk SSR/Node.js atau lingkungan tanpa storage persisten |

### Mekanisme Ketahanan (Resilience)
- **Ring-Buffer Queue Cap (`maxQueueSize`)**: Mencegah kebocoran memori/storage saat klien offline berkepanjangan dengan membuang event tertua saat antrean melebihi batas.
- **Auto-Sync on Online**: Mendengarkan event `window` `online` untuk segera mengirim antrean tertunda saat koneksi pulih.
- **Page-Hide Keepalive Flush**: Mendengarkan `visibilitychange` (`hidden`) dan `pagehide` untuk mengirimkan batch terakhir menggunakan `fetch(..., { keepalive: true })`.
- **Exponential Backoff + Jitter**: Batch yang gagal terkirim di-*requeue* dan dicoba ulang dengan penundaan eksponensial ditambah jitter (maksimum 10 detik).

---

## Panduan Metode API

### `identify(userId, traits?)`
Mengaitkan sesi aktif dengan `userId` (`distinct_id`). Jika `traits` diberikan, SDK otomatis mengirimkan event `$identify`.

```typescript
analytics.identify('user_881', {
  plan: 'pro',
  role: 'admin',
});
```

### `track(eventName, properties?, userId?)`
Menambahkan event ke antrean (memori atau storage persisten) dengan `event_id` unik untuk menjamin idempotensi di sisi server.

```typescript
analytics.track('article_read', {
  article_id: 'art-102',
  category: 'engineering',
  read_time_seconds: 185,
}, 'user_881');
```

### `flush()`
Mengirimkan seluruh event yang tertahan di antrean secara manual.

```typescript
await analytics.flush();
```
