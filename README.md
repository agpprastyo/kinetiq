<div align="center">

# ⚡ Kinetiq

**The Lightweight, Ultra-Fast Open-Source Event Telemetry & Product Analytics Engine**

[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go)](https://go.dev)
[![Bun](https://img.shields.io/badge/Bun-1.2+-000000?logo=bun)](https://bun.sh)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker)](docker-compose.yml)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](CONTRIBUTING.md)

[Quickstart](docs/quickstart.md) • [SDK Guide](docs/sdk.md) • [Backup & Restore](docs/operations/backup-restore.md) • [Upgrade](docs/operations/upgrade.md) • [Contributing](CONTRIBUTING.md)

</div>

---

## 📌 Overview

**Kinetiq** is a self-hosted event ingestion and product telemetry platform engineered for high throughput, sub-millisecond response latency, and complete data sovereignty.

Whether you are tracking website pageviews, mobile user interactions, SaaS product conversions, or distributed service events, Kinetiq gives you full visibility on your own infrastructure without sending customer data to third-party networks.

### ✨ Key Capabilities

- 🚀 **High-Throughput Ingestion**: Powered by Go and Fiber with non-blocking Redis Streams queueing.
- 📊 **Real-Time Analytics & Funnels**: Measure user retention, conversion funnels, top events, active devices, and geolocation distribution.
- 🔒 **Self-Hosted Data Sovereignty**: 100% of your telemetry stays on your servers (PostgreSQL / TimescaleDB).
- 🎨 **Modern Bento Dashboard**: SvelteKit 5 web interface featuring real-time stream inspector, interactive graphs, and dark/light modes.
- 📦 **Multi-Tenant RBAC & API Keys**: Project-scoped API keys (`tlk_live_...`), team invitations, and role-based permissions.
- 🔔 **Multi-Channel Alerting & Webhooks**: Native webhooks with HMAC signatures, Discord/Slack webhooks, and automatic retry circuit breaker.
- 🧩 **Single-Binary Standalone Option**: Run API, in-process worker (`--with-worker`), embedded SvelteKit UI, Go-native auth (`KINETIQ_AUTH_MODE=native`), and durable DiskWAL (`REDIS_URL=""`) in a single Go binary + PostgreSQL.
- 🛡️ **Ad-Blocker Bypass & Drop-In Adapters**: Configurable `KINETIQ_INGEST_ALIAS`, first-party reverse proxy snippets, `<script src="/kinetiq.js">`, and PostHog/Segment ingestion compatibility.

---

## 🏗️ Architecture

```mermaid
flowchart TD
    subgraph Clients["Data Sources"]
        Browser["Web / Node / Bun Apps<br/>(@agpprastyo/kinetiq-sdk)"]
        Backend["Backend Services<br/>(HTTP REST API)"]
    end

    subgraph Edge["Ingestion Tier"]
        API["API Gateway & Ingest<br/>(Go Fiber :8080)"]
        Auth["Auth Service<br/>(Better Auth :3001)"]
    end

    subgraph Buffer["Queue & Cache"]
        Queue[("Redis 7 Streams<br/>(Buffer :6379)")]
    end

    subgraph Async["Processing Tier"]
        Worker["Consumer Worker<br/>(Batch Pipeline Engine)"]
    end

    subgraph Storage["Storage & Analytics"]
        DB[("PostgreSQL / TimescaleDB<br/>(Time-Series Analytics :5432)")]
    end

    subgraph Presentation["User Interface"]
        Web["Web Dashboard<br/>(SvelteKit 5 :3000)"]
    end

    Browser -->|"POST /api/v1/ingest"| API
    Backend -->|"POST /api/v1/ingest"| API
    API -->|"Validate Key & Push"| Queue
    Queue -->|"XREADGROUP Batch"| Worker
    Worker -->|"COPY / Batch INSERT"| DB
    Web -->|"Session API Requests"| API
    Web -->|"Auth & RBAC"| Auth
    API -->|"Query Analytics"| DB
```

---

## ⚡ Benchmarks & Resource Footprint

Measured on a self-hosted Docker Compose stack (`make benchmark` via `grafana/k6:latest`, `VUS=10`, `DURATION=30s`):

### Ingestion Throughput (`ingest` scenario)

| Metric | Measured Result |
| --- | --- |
| **Throughput** | `189.77 events/sec` (5,701 accepted in 30s) |
| **Latency (avg)** | `1.87 ms` |
| **Latency (p90)** | `2.11 ms` |
| **Latency (p95)** | `2.44 ms` |
| **Latency (max)** | `41.96 ms` |
| **Error Rate** | `0.00%` (0 / 5,701 failed) |

### Container Memory Footprint (`docker stats --no-stream`)

| Container | Memory Usage |
| --- | --- |
| `kinetiq-api` | `40.16 MiB` |
| `kinetiq-worker` | `21.02 MiB` |
| `kinetiq-auth` | `63.26 MiB` |
| `kinetiq-web` | `11.18 MiB` |
| `kinetiq-postgres` | `89.70 MiB` |
| `kinetiq-redis` | `8.29 MiB` |
| **Total Stack** | **`~233.6 MiB`** |

> **Test Environment:** Linux `7.0.0-48-generic` (`x86_64`, 12 vCPU, 14 GiB RAM), Docker Engine `27.5.1`, Go `1.23.0`, PostgreSQL + Redis 7.

---

## 🚀 60-Second Self-Hosted Quickstart

Deploy the complete Kinetiq stack using Docker Compose:

```bash
# 1. Clone the repository
git clone https://github.com/agpprastyo/kinetiq.git
cd kinetiq

# 2. Configure environment variables & generate secrets
cp .env.example .env
./scripts/generate-secrets.sh

# 3. Launch all services
docker compose up -d

# 4. Verify stack health
kinetiq doctor
# or: make status
```

Once running, open **[http://localhost:3000](http://localhost:3000)** in your browser to complete the **First-Run Setup Wizard** (`/setup`), create your administrator account & workspace, and create your first project.

| Service | URL | Default Purpose |
| --- | --- | --- |
| **Web Dashboard** | [http://localhost:3000](http://localhost:3000) | Visual UI, charts, and project administration |
| **Ingestion API** | [http://localhost:8080](http://localhost:8080) | High-speed event telemetry endpoint |
| **Auth Service** | [http://localhost:3001](http://localhost:3001) | User sessions and authentication sidecar |

👉 See the full **[Self-Hosted Quickstart Guide](docs/quickstart.md)** for production `.env` secrets, first event walkthrough, and troubleshooting, or **[PaaS Deployment Templates](deploy/paas/README.md)** for **Coolify, Dokploy, Railway, and Fly.io**.

---

## 📦 Client SDK Quick Usage

For zero-build HTML/SPA sites, drop in the `< 4 KB` script served by your Kinetiq API:

```html
<script defer src="http://localhost:8080/kinetiq.js" data-key="tlk_live_your_project_api_key_here" data-spa="true"></script>
```

Or install the official `@agpprastyo/kinetiq-sdk`:

```bash
bun add @agpprastyo/kinetiq-sdk
# or
npm install @agpprastyo/kinetiq-sdk
```

Initialize the client and send your first event:

```typescript
import { KinetiqClient } from "@agpprastyo/kinetiq-sdk";

const kinetiq = new KinetiqClient({
  endpoint: "http://localhost:8080",
  apiKey: "tlk_live_your_project_api_key_here",
});

// Track custom user actions
kinetiq.track("button_click", {
  button_id: "hero-cta",
  screen: "landing_page",
});

// Identify logged-in users
kinetiq.identify("user_10293", {
  email: "alex@company.com",
  role: "engineering_lead",
});
```

👉 See the **[SDK & Ingestion Guide](docs/sdk.md)** for batching, offline storage, autocapture, and `curl` REST API examples.

---

## 📚 Documentation

- **[Self-Hosted Quickstart](docs/quickstart.md)** — Clone, `.env` setup, Docker Compose, `kinetiq doctor`, `kinetiq tail`, and `kinetiq import` (PostHog / Mixpanel migration).
- **[PaaS & One-Click Deploy](deploy/paas/README.md)** — Ready-to-use templates for **Coolify**, **Dokploy**, **Railway**, and **Fly.io**.
- **[SDK & Ingestion API](docs/sdk.md)** — `@agpprastyo/kinetiq-sdk`, `<script src="/kinetiq.js">`, reverse proxy snippets, and PostHog/Segment drop-in adapters.
- **[Single-Binary Architecture (ADR-001)](docs/architecture/ADR-001-single-binary-go-native.md)** — Build a single Go binary (`make build-single-binary`) with `--with-worker`, `KINETIQ_AUTH_MODE=native`, and optional Redis (`REDIS_URL=""`).
- **[Backup & Restore](docs/operations/backup-restore.md)** — Automated PostgreSQL backups (`scripts/backup-postgres.sh`) and point-in-time restore (`scripts/restore-postgres.sh`).
- **[Upgrade Guide](docs/operations/upgrade.md)** — Zero-data-loss container upgrades and automatic migrations.
- **[DR & Incident Runbook](docs/runbooks/SELF_HOSTED_DR_AND_INCIDENT_RUNBOOK.md)** — Disaster recovery and incident response procedures.

---

## 🛠️ Monorepo Structure

```text
kinetiq/
├── apps/
│   ├── api/             # Go Fiber telemetry ingestion, worker & CLI
│   ├── auth/            # Better-Auth TypeScript authentication sidecar
│   └── web/             # SvelteKit 5 Bento dashboard
├── packages/
│   └── sdk/             # Official TypeScript/JavaScript client SDK (@agpprastyo/kinetiq-sdk)
├── deploy/              # Production deployment templates
├── docker/              # PostgreSQL initializers & container configurations
├── docs/                # Self-hosted documentation & operational runbooks
├── migrations/          # Versioned SQL database migrations
├── scripts/             # Backup, restore, and verification scripts
└── docker-compose.yml   # Self-hosted Docker Compose stack
```

---

## 🤝 Contributing

We welcome contributions from the community! Check out [CONTRIBUTING.md](CONTRIBUTING.md) to get started with local development, running tests, and submitting pull requests.

## 🛡️ Security

If you discover a security vulnerability, please refer to our [SECURITY.md](SECURITY.md) for instructions on confidential disclosure.

## 📄 License

Kinetiq is open-source software licensed under the [Apache License 2.0](LICENSE).
