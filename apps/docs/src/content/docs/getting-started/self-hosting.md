---
title: Instalasi & Self-Hosting
description: Panduan deploy seluruh stack Tilik secara mandiri dengan Docker Compose dan Kubernetes.
---

import { Tabs, TabItem } from '@astrojs/starlight/components';

Tilik dirancang secara native agar dapat di-host secara mandiri (*self-hosted*) dengan dependensi minimal: **PostgreSQL 16** dan **Redis 7**.

---

## Persyaratan Minimum Infrastruktur

- **Sistem Operasi**: Linux (Ubuntu 22.04+ / Debian 12 / Alpine) atau macOS.
- **Runtime**: Docker Engine v24.0+ & Docker Compose v2.20+.
- **Resource Hardware**:
  - Pengembangan / Uji Coba: 2 vCPU, 2GB RAM.
  - Produksi Skala Menengah: 4 vCPU, 8GB RAM (mampu memproses > 10.000 event/detik).

---

## 1. Quickstart Self-Host via Docker Compose

Clone repositori dan gunakan template produksi mandiri:

```bash
git clone https://github.com/agpprastyo/streampulse-mvp.git
cd streampulse-mvp

# Salin konfigurasi environment
cp .env.example .env

# Jalankan seluruh stack
docker compose -f docker-compose.selfhost.yml up -d
```

Perintah di atas akan menyalakan kontainer:
1. `tilik-postgres`: Database PostgreSQL 16 dengan ekstensi UUID.
2. `tilik-redis`: Buffer Redis Streams dan Pub/Sub broker.
3. `tilik-auth`: Layanan autentikasi Better-Auth di port `:3001`.
4. `tilik-api`: Go Fiber API Server di port `:8080`.
5. `tilik-worker`: Go Daemon worker untuk pemrosesan background.
6. `tilik-web`: Dashboard SvelteKit 5 di port `:5173`.

---

## 2. Verifikasi Status Kesehatan Servis

Jalankan perintah status untuk memeriksa apakah seluruh komponen berstatus healthy:

```bash
make status
```
Respon yang diharapkan:
```txt
=== Status Infrastruktur & Servis ===
streampulse-postgres   Up (healthy)   0.0.0.0:5432->5432/tcp
streampulse-redis      Up (healthy)   0.0.0.0:6379->6379/tcp

Auth Service (:3001) : {"status":"ok"}
API Server   (:8080) : {"status":"ready"}
Web UI       (:5173) : HTTP 200
```
