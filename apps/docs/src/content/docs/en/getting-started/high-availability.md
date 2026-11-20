---
title: High Availability (Redis Sentinel, Compose HA & Helm)
description: Run self-hosted Kinetiq with Redis Sentinel failover, the reference Docker Compose HA stack, and the Kubernetes Helm chart.
---

**Phase 28** adds a scalability and high-availability (HA) path for self-hosted deployments: a Redis client that follows Sentinel failovers, a reference Docker Compose stack, and the `deploy/helm/kinetiq` Helm chart.

---

## Redis Sentinel Configuration

Sentinel is **optional**. When `REDIS_SENTINEL_ADDRS` is empty, the API and worker use a standalone Redis client built from `REDIS_URL`.

| Environment Variable | Default | Description |
| :--- | :--- | :--- |
| `REDIS_SENTINEL_ADDRS` | _(empty)_ | Comma-separated Sentinel addresses, e.g. `sentinel-1:26379,sentinel-2:26379,sentinel-3:26379` |
| `REDIS_SENTINEL_MASTER` | _(empty)_ | Master name monitored by Sentinel (e.g. `kinetiq`). **Required** when `REDIS_SENTINEL_ADDRS` is set |

Behavior (`apps/api/internal/config/redis.go`):
- When `REDIS_SENTINEL_ADDRS` is set, the client is created with `redis.NewFailoverClient` and automatically follows the new master after a failover.
- `DB`, username, and password are still read from `REDIS_URL`. The host in `REDIS_URL` is not used to connect while Sentinel is active.
- If `REDIS_SENTINEL_MASTER` is empty while Sentinel addresses are set, startup fails with `REDIS_SENTINEL_MASTER is required when REDIS_SENTINEL_ADDRS is set`.
- The startup log includes the `redis_sentinel_enabled` attribute.

```bash
REDIS_URL=redis://:${REDIS_PASSWORD}@redis-master:6379/0
REDIS_SENTINEL_ADDRS=sentinel-1:26379,sentinel-2:26379,sentinel-3:26379
REDIS_SENTINEL_MASTER=kinetiq
```

---

## Docker Compose HA Stack (`deploy/ha/docker-compose.ha.yml`)

The reference stack contains:

| Component | Detail |
| :--- | :--- |
| PostgreSQL | `postgres-primary` + `postgres-replica` (streaming replication via `pg_basebackup`, user `replicator`) |
| Redis | `redis-master` + `redis-replica` + 3 Sentinels (`sentinel-1..3`, quorum `2`, `down-after-milliseconds 5000`) |
| API & Worker | 2 replicas each, `stop_grace_period: 30s` for graceful shutdown |
| Auth & Web | 1 instance each |

API and worker automatically receive `DATABASE_READ_REPLICA_URL` (pointing to the replica) plus `REDIS_SENTINEL_ADDRS` / `REDIS_SENTINEL_MASTER`.

Required variables: `POSTGRES_PASSWORD`, `REPLICATION_PASSWORD`, `REDIS_PASSWORD`, `BETTER_AUTH_SECRET`, `AUTH_INTERNAL_SECRET`.

```bash
docker compose -f deploy/ha/docker-compose.ha.yml up -d --build
```

> [!NOTE]
> This stack is a single-host **reference** for validating topology and failover. For production, place primaries/replicas and Sentinels on separate hosts.

---

## Kubernetes Helm Chart (`deploy/helm/kinetiq`)

The chart deploys `api`, `worker`, `auth`, and `web`. PostgreSQL and Redis are **external** (managed DB / operator). Secrets are never stored in `values.yaml`.

1. Create the Secret:
   ```bash
   kubectl create secret generic kinetiq-secrets \
     --from-literal=DATABASE_URL=... \
     --from-literal=DATABASE_READ_REPLICA_URL=... \
     --from-literal=REDIS_URL=... \
     --from-literal=AUTH_INTERNAL_SECRET=... \
     --from-literal=BETTER_AUTH_SECRET=...
   ```
2. Install:
   ```bash
   helm install kinetiq deploy/helm/kinetiq \
     --set redis.sentinelAddrs="redis-sentinel-0:26379,redis-sentinel-1:26379,redis-sentinel-2:26379" \
     --set redis.sentinelMaster=mymaster \
     --set config.PUBLIC_APP_URL=https://kinetiq.example.com
   ```

| Value | Default | Description |
| :--- | :--- | :--- |
| `existingSecret` | `kinetiq-secrets` | Name of the Secret holding credentials |
| `image.registry` / `image.tag` | `ghcr.io/kinetiq` / `""` | Empty tag falls back to `Chart.appVersion` |
| `redis.sentinelAddrs` / `redis.sentinelMaster` | `""` | Enables Sentinel. `sentinelMaster` is required when `sentinelAddrs` is set (template rendering fails otherwise) |
| `api.autoscaling`, `worker.autoscaling` | enabled, 2-10 replicas, CPU 70% | HorizontalPodAutoscaler |
| `*.pdb.minAvailable` | `1` | Per-component PodDisruptionBudget |

Built-in hardening: preferred pod anti-affinity (per hostname), PDBs, resource requests/limits including `ephemeral-storage`, and `automountServiceAccountToken: false`.
