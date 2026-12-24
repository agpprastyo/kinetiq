# `@agpprastyo/kinetiq-sdk`

Official lightweight TypeScript/JavaScript SDK for **Kinetiq** self-hosted real-time product analytics.

## Installation

```bash
bun add @agpprastyo/kinetiq-sdk
# or
npm install @agpprastyo/kinetiq-sdk
```

## Quick Start

```typescript
import { KinetiqClient } from "@agpprastyo/kinetiq-sdk";

const kinetiq = new KinetiqClient({
  endpoint: "https://analytics.yourdomain.com", // or "/_k/ingest" via first-party proxy
  apiKey: "tlk_live_your_project_api_key_here",
  maxBatchSize: 50,
  autocapture: true,
});

kinetiq.track("order_completed", {
  currency: "USD",
  amount: 49.99,
});

kinetiq.identify("usr_10293", {
  email: "alex@company.com",
  plan: "pro",
});

await kinetiq.flush();
```

## Zero-Build `<script>` Tag

For HTML/SPA sites without a bundler, load the `< 4 KB` IIFE script directly from your Kinetiq API:

```html
<script
  defer
  src="https://analytics.yourdomain.com/kinetiq.js"
  data-key="tlk_live_your_project_api_key_here"
  data-spa="true"
></script>
```

See the full **[SDK & Ingestion Guide](../../docs/sdk.md)** for first-party reverse proxy configs (Next.js, SvelteKit, Caddy, Nginx, Cloudflare Workers) and PostHog/Segment drop-in compatibility.
