---
title: Node.js & Server SDK
description: Telemetry ingestion for Node.js backends and edge runtimes.
---

Use `@tilik/sdk` across backend services like Express, Fastify, NestJS, or serverless workers:

```typescript
import { StreamPulseClient } from '@tilik/sdk';

const tilik = new StreamPulseClient({
  endpoint: process.env.TILIK_API_URL || 'http://localhost:8080',
  apiKey: process.env.TILIK_API_KEY!,
  batchSize: 50,
  flushIntervalMs: 1000,
});

export async function logUserSignup(userId: string, email: string) {
  await tilik.track('user_registered', {
    email_domain: email.split('@')[1],
    registration_source: 'web_oauth',
  }, userId);
}
```
