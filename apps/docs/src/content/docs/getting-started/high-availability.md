---
title: High Availability (Redis Sentinel, Compose HA & Helm)
description: Menjalankan Kinetiq self-hosted dengan Redis Sentinel failover, stack Docker Compose HA referensi, dan Helm chart Kubernetes.
---

**Fase 28** menambahkan jalur skalabilitas dan high availability (HA) untuk deployment self-hosted: klien Redis yang otomatis mengikuti failover Sentinel, stack Docker Compose referensi, dan Helm chart `deploy/helm/kinetiq`.

---

## Konfigurasi Redis Sentinel

Sentinel bersifat **opsional**. Bila `REDIS_SENTINEL_ADDRS` kosong, API dan worker memakai klien Redis standalone dari `REDIS_URL`.

| Variabel Environment | Default | Keterangan |
| :--- | :--- | :--- |
| `REDIS_SENTINEL_ADDRS` | _(kosong)_ | Daftar alamat Sentinel dipisah koma, contoh `sentinel-1:26379,sentinel-2:26379,sentinel-3:26379` |
| `REDIS_SENTINEL_MASTER` | _(kosong)_ | Nama master yang dimonitor Sentinel (contoh `kinetiq`). **Wajib** bila `REDIS_SENTINEL_ADDRS` diisi |

Perilaku (`apps/api/internal/config/redis.go`):
- Jika `REDIS_SENTINEL_ADDRS` terisi, klien dibuat via `redis.NewFailoverClient` dan otomatis mengikuti master baru setelah failover.
- `DB`, username, dan password tetap dibaca dari `REDIS_URL`. Host pada `REDIS_URL` tidak dipakai untuk koneksi saat Sentinel aktif.
- Jika `REDIS_SENTINEL_MASTER` kosong padahal alamat Sentinel diisi, startup gagal dengan error `REDIS_SENTINEL_MASTER is required when REDIS_SENTINEL_ADDRS is set`.
- Log startup memuat atribut `redis_sentinel_enabled`.

```bash
REDIS_URL=redis://:${REDIS_PASSWORD}@redis-master:6379/0
REDIS_SENTINEL_ADDRS=sentinel-1:26379,sentinel-2:26379,sentinel-3:26379
REDIS_SENTINEL_MASTER=kinetiq
```

---

## Stack Docker Compose HA (`deploy/ha/docker-compose.ha.yml`)

Stack referensi berisi:

| Komponen | Detail |
| :--- | :--- |
| PostgreSQL | `postgres-primary` + `postgres-replica` (streaming replication via `pg_basebackup`, user `replicator`) |
| Redis | `redis-master` + `redis-replica` + 3 Sentinel (`sentinel-1..3`, quorum `2`, `down-after-milliseconds 5000`) |
| API & Worker | 2 replika masing-masing, `stop_grace_period: 30s` untuk graceful shutdown |
| Auth & Web | 1 instance masing-masing |

API dan worker otomatis menerima `DATABASE_READ_REPLICA_URL` (ke replica) serta `REDIS_SENTINEL_ADDRS` / `REDIS_SENTINEL_MASTER`.

Variabel wajib: `POSTGRES_PASSWORD`, `REPLICATION_PASSWORD`, `REDIS_PASSWORD`, `BETTER_AUTH_SECRET`, `AUTH_INTERNAL_SECRET`.

```bash
docker compose -f deploy/ha/docker-compose.ha.yml up -d --build
```

> [!NOTE]
> Stack ini adalah **referensi** satu host untuk validasi topologi dan failover. Untuk produksi, tempatkan primary/replica dan Sentinel pada host berbeda.

---

## Helm Chart Kubernetes (`deploy/helm/kinetiq`)

Chart men-deploy `api`, `worker`, `auth`, dan `web`. PostgreSQL dan Redis **eksternal** (managed DB / operator). Secret tidak disimpan di `values.yaml`.

1. Buat Secret:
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

| Value | Default | Keterangan |
| :--- | :--- | :--- |
| `existingSecret` | `kinetiq-secrets` | Nama Secret berisi kredensial |
| `image.registry` / `image.tag` | `ghcr.io/kinetiq` / `""` | Tag kosong memakai `Chart.appVersion` |
| `redis.sentinelAddrs` / `redis.sentinelMaster` | `""` | Mengaktifkan Sentinel. `sentinelMaster` wajib bila `sentinelAddrs` diisi (template gagal render jika kosong) |
| `api.autoscaling`, `worker.autoscaling` | aktif, 2-10 replika, CPU 70% | HorizontalPodAutoscaler |
| `*.pdb.minAvailable` | `1` | PodDisruptionBudget per komponen |

Hardening bawaan: pod anti-affinity (preferred, per hostname), PDB, resource requests/limits termasuk `ephemeral-storage`, dan `automountServiceAccountToken: false`.
