---
title: Transactional Mailer & Outbox Dispatcher
description: Reliable transactional email delivery powered by the Transactional Outbox Pattern with exponential backoff retries and Ops observability.
---

The **Transactional Mailer Engine** (Phase 14) ensures that critical system emails — account verification links, workspace invitations, password resets, and weekly digests — are delivered reliably even when downstream mail providers experience transient outages.

---

## Outbox Pattern Architecture

Instead of dispatching emails synchronously inside HTTP handlers, services persist outbound messages into the `auth_email_outbox` table with an initial `pending` delivery status:

1. **Outbox Dispatcher (`apps/api/internal/mailer/dispatcher.go`)**: Background worker that polls pending and retry-eligible messages (`next_retry_at <= NOW()`) and dispatches them via the configured `EmailSender`.
2. **Exponential Backoff & Retries**: Failed deliveries increment `retry_count`, record `error_message`, and schedule `next_retry_at` with exponential backoff until `max_retries` is exhausted, transitioning permanently failed messages to `failed`.
3. **Outbox Cleaner (`apps/api/internal/mailer/cleaner.go`)**: Scheduled retention worker that prunes old `sent` outbox records to keep table size bounded.

---

## `EmailSender` Interface

Delivery providers implement the `EmailSender` interface (`apps/api/internal/mailer/sender.go`):

- **`ConsoleSender`**: Default local/self-hosted sender that logs structured `slog` entries (`id`, `recipient`, `subject`, `type`, `url`) without external network calls.
- **`MockSender`**: Deterministic in-memory sender with injectable `FailFunc` for automated unit and integration testing.

---

## Ops Portal Metrics

To preserve strict multi-tenant isolation, outbox metrics are restricted to internal platform staff:

```http
GET /api/v1/ops/mailer/metrics
```

- **Authorization**: Requires platform staff session with `ops` or `support` role (`RequirePlatformStaff("ops", "support")`).
- **Response**: Returns aggregate outbox counters grouped by `delivery_status` (`pending`, `sent`, `failed`) for monitoring in `/ops`.
