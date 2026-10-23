---
title: JavaScript & TypeScript SDK
description: Official client library (@tilik/sdk) for browser and frontend applications.
---

The `@tilik/sdk` library is the official client-side package for dispatching user behavioral telemetry with minimal footprint.

## Installation

```bash
bun add @tilik/sdk
```

---

## Client Setup

```typescript
import { StreamPulseClient } from '@tilik/sdk';

export const analytics = new StreamPulseClient({
  endpoint: 'http://localhost:8080',
  apiKey: 'sp_live_YOUR_API_KEY',
  batchSize: 20,
  flushIntervalMs: 2000,
  maxRetries: 3,
  debug: false,
  onError: (err) => {
    console.error('[Tilik SDK Error]:', err.message);
  }
});
```

---

## API Methods

### `track(eventName, properties, userId?)`
Enqueues an event into the local client buffer.

```typescript
await analytics.track('article_read', {
  article_id: 'art-102',
  category: 'engineering',
  read_time_seconds: 185
}, 'user_881');
```

### `flush()`
Immediately flushes the in-memory buffer:

```typescript
window.addEventListener('beforeunload', () => {
  analytics.flush();
});
```
