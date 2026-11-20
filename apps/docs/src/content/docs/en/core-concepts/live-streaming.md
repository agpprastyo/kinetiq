---
title: Live Tail Streaming (SSE & Pub/Sub)
description: Real-time telemetry broadcasting using Redis Pub/Sub and Server-Sent Events.
---

Kinetiq delivers real-time live event streaming with sub-second responsiveness.

## Streaming Architecture

1. Background workers read events from Redis Streams.
2. The worker publishes the event to Redis Pub/Sub channel: `events:pubsub:<projectId>`.
3. The API Server maintains active SSE connections (`GET /api/v1/projects/:id/stream`) with browser clients.
4. The SvelteKit dashboard displays incoming events reactively without costly polling loops.
