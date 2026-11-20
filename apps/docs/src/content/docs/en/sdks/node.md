---
title: Node.js & Server SDK
description: Telemetry ingestion for Node.js backends and edge runtimes.
---

Use `@kinetiq/sdk` across backend services like Express, Fastify, NestJS, or serverless workers:

```typescript
import { KinetiqClient } from '@kinetiq/sdk';

const kinetiq = new KinetiqClient({
  endpoint: process.env.KINETIQ_API_URL || 'http://localhost:8080',
  apiKey: process.env.KINETIQ_API_KEY!,
  batchSize: 50,
  flushIntervalMs: 1000,
});

export async function logUserSignup(userId: string, email: string) {
  await kinetiq.track('user_registered', {
    email_domain: email.split('@')[1],
    registration_source: 'web_oauth',
  }, userId);
}
```
