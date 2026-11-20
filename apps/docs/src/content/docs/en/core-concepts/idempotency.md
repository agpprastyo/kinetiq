---
title: Deduplication & Idempotent Tracking
description: How Kinetiq ensures your telemetry events remain reliable and deduplicated during network retries.
---

import { Tabs, TabItem } from '@astrojs/starlight/components';

When client applications operate under unstable network connections, automatic retry policies can result in sending the exact same event payload more than once.

Kinetiq natively implements **platform-level event idempotency**, guaranteeing that duplicated transmissions never distort your analytics conversion rates or user metrics.

---

## 1. How Idempotency Works

Every time you call `.track()`, the Kinetiq SDK attaches a unique UUID-based identifier to the event payload (`id`).

```mermaid
sequenceDiagram
    autonumber
    participant App as Client Application (SDK)
    participant API as Ingestion Gateway
    participant Engine as Kinetiq Analytics Engine

    App->>API: POST /api/v1/ingest (Event ID: "evt_9981")
    Note over App,API: Network times out before receiving 202
    App->>API: Auto-Retry: POST /api/v1/ingest (Event ID: "evt_9981")
    API->>Engine: Process Event ID: "evt_9981"
    Engine->>Engine: Check Event ID Existence
    Note over Engine: Event "evt_9981" already recorded!
    Engine-->>API: Safe Idempotent Acknowledge
    API-->>App: Status 202 Accepted
```

If your initial request reaches the server but the connection drops before receiving the confirmation, subsequent retries carrying the same ID **will never count twice**.

---

## 2. Integration Best Practices

When integrating directly over HTTP without our SDK, include a unique `id` in each event item:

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
import { KinetiqClient } from '@kinetiq/sdk';

const analytics = new KinetiqClient({
  endpoint: 'http://localhost:8080',
  apiKey: 'sp_live_YOUR_KEY',
  maxRetries: 3,
});

// The SDK automatically generates unique IDs for every track() call
await analytics.track('payment_submitted', {
  invoice_no: 'INV-2026-10-001',
  amount: 250000,
});
```
  </TabItem>
</Tabs>

> [!TIP]
> When tracking critical business conversions (such as payments or checkouts), always include your internal order ID in properties to streamline live debugging.
