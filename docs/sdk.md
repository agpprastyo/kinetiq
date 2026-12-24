# SDK & Ingestion API Guide

Kinetiq provides the official `@agpprastyo/kinetiq-sdk` for TypeScript/JavaScript (Browser, Bun, and Node.js) as well as a standard HTTP REST ingestion endpoint.

---

## 0. Zero-Build `<script>` Tag (Fastest Setup)

Drop a single `<script>` tag into your HTML `<head>` — served directly by your Kinetiq API server (`GET /kinetiq.js`, `< 4 KB` gzipped):

```html
<script
  defer
  src="http://localhost:8080/kinetiq.js"
  data-key="tlk_live_your_project_api_key_here"
  data-spa="true"
></script>
```

- **Declarative click tracking** (no JS required):
  ```html
  <button data-kinetiq-event="pricing_cta_click" data-kinetiq-plan="pro">
    Get Started
  </button>
  ```
- **Pre-load queue** (safe to call before the script finishes loading):
  ```html
  <script>
    window.kinetiq = window.kinetiq || [];
    window.kinetiq.push(["track", "hero_viewed", { variant: "b" }]);
  </script>
  ```

---

## 1. NPM / Bun Installation

```bash
bun add @agpprastyo/kinetiq-sdk
# or
npm install @agpprastyo/kinetiq-sdk
```

---

## 2. Initialize the Client

```typescript
import { KinetiqClient } from "@agpprastyo/kinetiq-sdk";

const kinetiq = new KinetiqClient({
  endpoint: "http://localhost:8080", // Your self-hosted Kinetiq API URL
  apiKey: "tlk_live_your_project_api_key_here",
  maxBatchSize: 50,
  autocapture: true, // Automatically captures pageviews & clicks in browsers
});
```

### Configuration Options

| Option | Type | Default | Description |
| --- | --- | --- | --- |
| `apiKey` | `string` | *(required)* | Project API key (`tlk_live_...`) |
| `endpoint` | `string` | `"http://localhost:8080"` | Base URL of your Kinetiq API server |
| `maxBatchSize` | `number` | `50` | Maximum events per batch flush |
| `maxQueueSize` | `number` | `1000` | Maximum queued events before dropping oldest |
| `storage` | `"memory" \| "localstorage" \| "indexeddb"` | `"memory"` | Persistence backend for offline/retry queueing |
| `autocapture` | `boolean` | `true` (browser) | Enable automatic pageview/click capture in browsers |
| `respectDoNotTrack` | `boolean` | `true` | Honor browser `Do Not Track` header |

---

## 3. Track Events & Identify Users

```typescript
// Track a custom event with properties
kinetiq.track("order_completed", {
  currency: "USD",
  amount: 49.99,
  items_count: 2,
});

// Associate subsequent events with a user ID and traits
kinetiq.identify("usr_99812", {
  email: "alex@company.com",
  plan: "pro",
});

// Manually flush queued events (useful in short-lived scripts/serverless)
await kinetiq.flush();
```

---

## 4. Direct HTTP REST API (`POST /api/v1/ingest`)

If you are sending events from Go, Python, Rust, or any backend service without the JS SDK, send a JSON object (`{"events": [...]}` or a single event object) to `/api/v1/ingest` with your project API key:

```bash
curl -X POST http://localhost:8080/api/v1/ingest \
  -H "Authorization: Bearer <API_KEY>" \
  -H "Content-Type: application/json" \
  -d '{
    "events": [
      {
        "event_id": "evt_order_99812",
        "event_name": "order_completed",
        "distinct_id": "usr_99812",
        "occurred_at": "2026-11-27T09:00:00Z",
        "properties": {
          "currency": "USD",
          "amount": 49.99
        }
      }
    ]
  }'
```

A successful request returns `202 Accepted` and queues the batch into Redis Streams for asynchronous processing into PostgreSQL.

---

## 5. Ad-Blocker Bypass (First-Party Reverse Proxy)

Browser ad-blockers commonly block requests to third-party analytics domains or URLs containing `/api/v1/ingest`. Serving Kinetiq through a first-party path on your own domain (e.g. `https://app.yourdomain.com/_k/*` → your Kinetiq API) prevents client-side blocking.

You can also set `KINETIQ_INGEST_ALIAS=/e` on the Kinetiq API server to expose a neutral ingestion path (`POST /e`).

### Next.js (`next.config.ts`)

```typescript
import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  async rewrites() {
    const kinetiqUrl = process.env.KINETIQ_API_URL ?? "https://analytics.yourdomain.com";
    return [
      { source: "/_k/script.js", destination: `${kinetiqUrl}/kinetiq.js` },
      { source: "/_k/ingest", destination: `${kinetiqUrl}/api/v1/ingest` },
      { source: "/_k/identify", destination: `${kinetiqUrl}/api/v1/identify` },
      { source: "/_k/alias", destination: `${kinetiqUrl}/api/v1/alias` },
    ];
  },
};

export default nextConfig;
```

### SvelteKit (`src/hooks.server.ts`)

```typescript
import type { Handle } from "@sveltejs/kit";

const KINETIQ_API_URL = process.env.KINETIQ_API_URL ?? "https://analytics.yourdomain.com";

export const handle: Handle = async ({ event, resolve }) => {
  if (event.url.pathname.startsWith("/_k/")) {
    const targetPath = event.url.pathname
      .replace(/^\/_k\/script\.js$/, "/kinetiq.js")
      .replace(/^\/_k\//, "/api/v1/");
    const targetUrl = `${KINETIQ_API_URL}${targetPath}${event.url.search}`;

    return fetch(targetUrl, {
      method: event.request.method,
      headers: event.request.headers,
      body: event.request.method === "GET" || event.request.method === "HEAD"
        ? undefined
        : await event.request.arrayBuffer(),
    });
  }

  return resolve(event);
};
```

### Caddy (`Caddyfile`)

```caddyfile
app.yourdomain.com {
  handle_path /_k/* {
    rewrite * /api/v1{path}
    reverse_proxy https://analytics.yourdomain.com {
      header_up Host {upstream_hostport}
    }
  }

  # Optional: serve kinetiq.js from a neutral path
  handle /_k/script.js {
    rewrite * /kinetiq.js
    reverse_proxy https://analytics.yourdomain.com {
      header_up Host {upstream_hostport}
    }
  }
}
```

### Nginx (`nginx.conf`)

```nginx
location = /_k/script.js {
  proxy_pass https://analytics.yourdomain.com/kinetiq.js;
  proxy_ssl_server_name on;
  proxy_set_header Host analytics.yourdomain.com;
}

location /_k/ {
  rewrite ^/_k/(.*)$ /api/v1/$1 break;
  proxy_pass https://analytics.yourdomain.com;
  proxy_ssl_server_name on;
  proxy_set_header Host analytics.yourdomain.com;
  proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
}
```

### Cloudflare Workers (`worker.ts`)

```typescript
const KINETIQ_ORIGIN = "https://analytics.yourdomain.com";

export default {
  async fetch(request: Request): Promise<Response> {
    const url = new URL(request.url);
    if (!url.pathname.startsWith("/_k/")) {
      return fetch(request);
    }

    const mapped =
      url.pathname === "/_k/script.js"
        ? "/kinetiq.js"
        : url.pathname.replace(/^\/_k\//, "/api/v1/");

    const upstream = new URL(mapped + url.search, KINETIQ_ORIGIN);
    return fetch(new Request(upstream.toString(), request));
  },
};
```

---

## 6. Drop-In PostHog & Segment Compatibility

Migrating from **PostHog** or **Segment**? Point your existing SDK `api_host` / ingestion endpoint at Kinetiq with your project API key (`tlk_live_...`) before swapping SDKs:

| Source | Supported Endpoints | Authentication |
| --- | --- | --- |
| **PostHog** | `POST /capture`, `POST /batch` | `Authorization: Bearer <API_KEY>` or `api_key` in JSON body |
| **Segment** | `POST /v1/t`, `POST /v1/i`, `POST /v1/batch` | `Authorization: Bearer <API_KEY>`, `Basic <base64(API_KEY:)>`, or `writeKey` in JSON body |


