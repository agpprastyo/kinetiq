---
title: Quickstart Guide
description: Step-by-step guide to dispatching your first telemetry event and inspecting it on the live dashboard in under 5 minutes.
---

Follow these 3 practical steps to start streaming product telemetry with Kinetiq.

---

### Step 1: Retrieve Your Project API Key

Before dispatching events, obtain an active **API Key** from your project settings:

1. Navigate to the Kinetiq dashboard at `http://localhost:5173`.
2. Sign in or register a new workspace account.
3. In the sidebar navigation, select **Project Settings** and open the **API Keys** tab.
4. Copy the public key beginning with `sp_live_` (e.g., `sp_live_9f83a1b...`).

> [!TIP]
> Keys with the `sp_live_` prefix are safe to use across both backend systems and frontend client applications.

---

### Step 2: Dispatch Your First Telemetry Event

Choose your preferred integration method based on your application stack:

#### Option A: cURL (Terminal / HTTP REST)

Dispatch raw JSON directly to the ingestion gateway:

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

#### Option B: TypeScript / Browser SDK

Install the official client library:

```bash
bun add @kinetiq/sdk
```

Initialize the client and track user actions:

```typescript title="analytics.ts"
import { KinetiqClient } from '@kinetiq/sdk';

// 1. Initialize client
export const kinetiq = new KinetiqClient({
  endpoint: 'http://localhost:8080',
  apiKey: 'sp_live_YOUR_API_KEY',
  batchSize: 20,           // Automatic flush at 20 events
  flushIntervalMs: 2000,   // Or periodic flush every 2 seconds
});

// 2. Dispatch telemetry
await kinetiq.track('checkout_completed', {
  total_amount: 750000,
  currency: 'IDR',
  payment_method: 'qris',
  items_count: 3,
}, 'usr_94821');
```

#### Option C: Node.js / Backend Server

Dispatch events within backend controllers:

```javascript title="server.js"
import { KinetiqClient } from '@kinetiq/sdk';

const kinetiq = new KinetiqClient({
  endpoint: process.env.KINETIQ_URL || 'http://localhost:8080',
  apiKey: process.env.KINETIQ_API_KEY,
});

app.post('/api/checkout', async (req, res) => {
  // Fire and forget to Kinetiq
  kinetiq.track('checkout_completed', {
    order_id: req.body.orderId,
    total_amount: req.body.amount,
  }, req.user.id);

  res.json({ success: true });
});
```

#### Expected Gateway Response

The ingestion gateway immediately responds with HTTP status **`202 Accepted`** in 1–2 milliseconds:

```json title="Response 202 Accepted"
{
  "status": "accepted",
  "queued_count": 1,
  "ingested_at": "2026-10-23T12:00:00Z"
}
```

---

### Step 3: Inspect the Real-Time Live Tail Stream

Verify your telemetry stream immediately on the interactive dashboard:

1. Return to the dashboard and open the **Live Stream** tab.
2. Your incoming `checkout_completed` event will appear instantly via Server-Sent Events (SSE).
3. Click the event row to expand parsed JSON attributes (such as `payment_method` and `total_amount`).
4. Navigate to **Top Events** and **Volume** views to monitor real-time aggregations.
