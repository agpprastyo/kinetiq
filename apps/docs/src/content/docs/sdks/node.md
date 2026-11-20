---
title: Node.js & Server SDK
description: Integrasi pengiriman telemetry event pada sisi backend Node.js dan edge runtimes.
---

Gunakan `@kinetiq/sdk` pada lingkungan backend Node.js, Express, Fastify, NestJS, atau serverless functions.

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
