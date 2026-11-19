---
title: Plugin & Webhook Extensibility Framework
description: Reliable outbound webhook delivery engine with HMAC SHA-256 signatures, strict SSRF protection, exponential backoff retries, and circuit breaking.
---

The **Plugin & Webhook Extensibility Framework** (Phase 26) provides a secure, reliable foundation for forwarding telemetry events to external systems (Slack, Discord, PagerDuty, or custom HTTP consumers) without degrading primary ingestion throughput.

---

## Core Architecture

The webhook delivery and security primitives live in `apps/api/internal/webhook`:

### 1. Reliable Webhook Dispatcher (`delivery.go`)
`webhook.Dispatcher` executes outbound HTTP POST deliveries using a pooled transport and configurable retry policy (`DefaultConfig()`):

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `Timeout` | `5s` | Per-attempt HTTP request timeout |
| `MaxRetries` | `5` | Maximum retry attempts on network errors or non-2xx responses |
| `InitialBackoff` | `5s` | Base delay for exponential backoff (`ComputeBackoff`) |
| `MaxBackoff` | `30m` | Maximum cap on retry delay |

### 2. Circuit Breaker (`delivery.go`)
`webhook.CircuitBreaker` isolates unhealthy endpoints using atomic state transitions:
- **`StateClosed`**: Normal delivery; consecutive failures are counted.
- **`StateOpen`**: Tripped when failures reach `failThreshold`; remains open for **5 minutes** to shed load against failing consumers.
- **`StateHalfOpen`**: After the cooldown window, probe deliveries are permitted and transition back to `StateClosed` once `successThreshold` is met.

---

## HMAC SHA-256 Signature Verification (`hmac.go`)

Every outbound request includes two authentication headers:

- `X-Kinetiq-Signature`: `sha256=<hex_digest>`
- `X-Kinetiq-Timestamp`: Unix timestamp in seconds

The signed message format is `<timestamp>.<raw_json_payload>`. Consumers should verify signatures using constant-time comparison (`hmac.Equal`) and reject stale timestamps exceeding their configured `maxAge` window (see `VerifySignature`).

---

## Strict SSRF Protection (`ssrf.go`)

Before dispatching requests, `IsSafeTargetURL(rawURL)` resolves target hostnames via `net.LookupIP` and blocks all unsafe IP ranges:

- **Loopback**: `127.0.0.0/8`, `::1/128`
- **Private Networks (RFC 1918 & IPv6 ULA)**: `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, `fc00::/7`
- **Link-Local & Cloud Metadata**: `169.254.0.0/16`, `169.254.169.254`, `fe80::/10`

---

## Database Schema (`000021_create_project_webhooks`)

Migration `migrations/app/000021_create_project_webhooks.up.sql` provisions two tables:

1. **`project_webhooks`**: Stores per-project webhook configurations (`target_url`, `secret_key_enc`, JSONB `event_filter` defaulting to `{"all": true}`, `is_active`, `status`, and `failure_count`).
2. **`webhook_deliveries`**: Tracks delivery attempts (`event_id`, `event_name`, `status_code`, `response_time_ms`, `error_message`, `attempt`, `created_at`) indexed by `(webhook_id, created_at DESC)`.
