---
title: Self-Hosting & Deployment
description: Deploy Kinetiq on your own infrastructure using Docker Compose or Kubernetes.
---

Kinetiq is architected for frictionless self-hosting with only two infrastructure dependencies: **PostgreSQL 16** and **Redis 7**.

---

## Hardware Prerequisites

- **OS**: Linux (Ubuntu 22.04+ / Debian 12 / Alpine) or macOS.
- **Runtimes**: Docker Engine v24.0+ & Docker Compose v2.20+.
- **Resource Recommendations**:
  - Development / Staging: 2 vCPUs, 2GB RAM.
  - Production (Handling >10k events/sec): 4 vCPUs, 8GB RAM.

---

## 1. Quickstart Self-Host via Docker Compose

```bash
git clone https://github.com/agpprastyo/kinetiq.git
cd kinetiq-cloud

cp .env.example .env
docker compose -f docker-compose.selfhost.yml up -d
```

Containers initialized:
1. `kinetiq-postgres`: PostgreSQL 16 database.
2. `kinetiq-redis`: Redis 7 stream buffer and pub/sub engine.
3. `kinetiq-auth`: Better-Auth service on port `:3001`.
4. `kinetiq-api`: Go Fiber API Server on port `:8080`.
5. `kinetiq-worker`: Go ingestion worker daemon.
6. `kinetiq-web`: SvelteKit 5 Web Dashboard on port `:5173`.

---

## 2. Verify Stack Health

```bash
make status
```
Expected output:
```txt
=== Status Infrastruktur & Servis ===
kinetiq-postgres   Up (healthy)   0.0.0.0:5432->5432/tcp
kinetiq-redis      Up (healthy)   0.0.0.0:6379->6379/tcp

Auth Service (:3001) : {"status":"ok"}
API Server   (:8080) : {"status":"ready"}
Web UI       (:5173) : HTTP 200
```
