---
title: JavaScript & TypeScript SDK
description: Official client library (@kinetiq/sdk) with offline persistence (IndexedDB/localStorage) and telemetry resilience.
---

The `@kinetiq/sdk` library is the official client-side package for dispatching user behavioral telemetry with automatic batching, persistent offline queues (**IndexedDB** / **localStorage**), automatic online recovery, and keepalive flushing on tab unload (Phase 20).

## Installation

```bash
bun add @kinetiq/sdk
```

---

## Client Setup (`KinetiqConfig`)

```typescript
import { KinetiqClient } from '@kinetiq/sdk';

export const analytics = new KinetiqClient({
  endpoint: 'http://localhost:8080',
  apiKey: 'sp_live_YOUR_API_KEY',
  maxBatchSize: 50,
  maxQueueSize: 1000,
  flushIntervalMs: 5000,
  defaultUserId: 'user_881',

  // Phase 20: Offline Persistence & Telemetry Resilience
  storage: 'indexeddb',                   // 'indexeddb' | 'localstorage' | 'memory'
  storageKey: 'kinetiq_telemetry_events',
  autoSyncOnOnline: true,                 // Auto-flush when browser fires 'online'
  flushOnPageHide: true,                  // Keepalive flush on 'visibilitychange' / 'pagehide'
});
```

---

## Offline Persistence & Storage Adapters

The SDK ships with three `StorageEngine` adapters (`packages/sdk/src/storage/index.ts`):

| `storage` Option | Adapter | Recommended Use |
| :--- | :--- | :--- |
| `'indexeddb'` | `IndexedDBStorage` | Recommended for high-volume browser telemetry; gracefully falls back to `LocalStorageAdapter` if `indexedDB` is unavailable |
| `'localstorage'` | `LocalStorageAdapter` | Lightweight persistent storage backed by `window.localStorage` |
| `'memory'` | `MemoryStorage` | Default for SSR/Node.js or environments without persistent web storage |

### Resilience Guarantees
- **Bounded Queue (`maxQueueSize`)**: Drops the oldest queued items when capacity is exceeded, preventing unbounded storage growth during extended offline periods.
- **Auto-Sync on Online**: Subscribes to `window`'s `online` event to immediately flush buffered events once connectivity returns.
- **Page-Hide Keepalive Flush**: Hooks into `visibilitychange` (`hidden`) and `pagehide` to deliver remaining events via `fetch(..., { keepalive: true })`.
- **Exponential Backoff with Jitter**: Failed batches are requeued and retried with capped exponential backoff plus jitter (up to 10s).

---

## API Methods

### `identify(userId, traits?)`
Sets the active `distinct_id` for subsequent events and emits an `$identify` event when `traits` are supplied.

```typescript
analytics.identify('user_881', {
  plan: 'pro',
  role: 'admin',
});
```

### `track(eventName, properties?, userId?)`
Enqueues an event with a generated unique `event_id` for server-side idempotency.

```typescript
analytics.track('article_read', {
  article_id: 'art-102',
  category: 'engineering',
  read_time_seconds: 185,
}, 'user_881');
```

### `flush()`
Manually flushes all buffered events to the ingestion endpoint.

```typescript
await analytics.flush();
```
