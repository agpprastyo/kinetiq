---
title: Live Tail Streaming (SSE & Pub/Sub)
description: Penyiaran event real-time ke web dashboard menggunakan Redis Pub/Sub dan Server-Sent Events.
---

Kinetiq menyajikan feed event langsung (*Live Stream Tail*) dengan latensi sub-detik.

## Aliran Penyiaran Real-Time

1. Worker mengonsumsi event dari Redis Streams.
2. Worker mem-publish notifikasi event ke channel Redis Pub/Sub: `events:pubsub:<projectId>`.
3. API Server yang terhubung ke browser klien via endpoint SSE (`/api/v1/projects/:id/stream`) langsung meneruskan payload event ke browser.
4. Dashboard SvelteKit merender baris event secara reaktif tanpa perlu polling berulang kali.
