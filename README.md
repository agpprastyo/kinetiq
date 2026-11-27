<picture><source media="(prefers-color-scheme: dark)" srcset="docs/assets/kinetiq-logo-dark.jpg"><img src="docs/assets/kinetiq-logo-light.jpg" alt="Kinetiq" width="72"></picture>

# Kinetiq

**The Lightweight, Ultra-Fast Open-Source Event Telemetry & Product Analytics Engine**

[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go)](https://go.dev)
[![Bun](https://img.shields.io/badge/Bun-1.2+-000000?logo=bun)](https://bun.sh)
[![Docker Pulls](https://img.shields.io/badge/ghcr.io-kinetiq-2496ED?logo=docker)](https://github.com/agpprastyo/kinetiq/pkgs/container/kinetiq-api)

Kinetiq is a high-performance, self-hostable event telemetry and product analytics platform. Built for speed and simplicity, it gives you full control over your product analytics data with a clean, modern dashboard.

## Features

- **Blazing Fast Ingestion** - High-throughput event ingestion API built with Go and Fiber
- **Real-time Analytics** - Track user behavior, funnels, retention, and custom events
- **Privacy-First** - Self-host on your own infrastructure, your data stays yours
- **Lightweight Stack** - PostgreSQL + Redis, runs efficiently on modest hardware
- **Modern Dashboard** - Clean SvelteKit UI for exploring and analyzing your data
- **SDK Support** - Easy integration with the `@agpprastyo/kinetiq-sdk` JavaScript/TypeScript library

## 60-Second Quickstart

```bash
# Download docker-compose
curl -O https://raw.githubusercontent.com/agpprastyo/kinetiq/main/docker-compose.yml

# Start all services
docker compose up -d

# Open the dashboard
open http://localhost:3000
```

## Architecture

```mermaid
graph TD
    A[Client SDK] --> B[Ingestion API]
    B --> C[Redis Queue]
    C --> D[Worker]
    D --> E[PostgreSQL/TimescaleDB]
    F[Dashboard Web] --> B
    G[Auth Service] --> F
```

## Services

| Service | Port | Description |
| --- | --- | --- |
| kinetiq-web | 3000 | SvelteKit dashboard UI |
| kinetiq-api | 8080 | Go ingestion & analytics API |
| kinetiq-auth | 3001 | Authentication service (Better Auth) |
| kinetiq-worker | - | Background worker for aggregation |
| kinetiq-db | 5432 | PostgreSQL/TimescaleDB |
| kinetiq-redis | 6379 | Redis cache & queue |

## Documentation

- [Getting Started](docs/getting-started.md)
- [API Reference](docs/api-reference.md)
- [SDK Documentation](docs/sdk.md)
- [Self-Hosting Guide](docs/self-hosting.md)

## Contributing

We welcome contributions! See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## Security

If you discover a security vulnerability, please report it responsibly. See [SECURITY.md](SECURITY.md).

## License

Licensed under the [Apache License 2.0](LICENSE).
