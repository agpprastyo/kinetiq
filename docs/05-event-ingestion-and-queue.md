# 05 --- Event Ingestion and Queue

## 1. Endpoints

### `POST /v1/ingest`

Accept one event or a batch. Authenticate using project API key in
`Authorization: Bearer <project-key>` or a documented `X-Project-Key`
header. Choose one convention and use it consistently; preferred:
`Authorization: Bearer`.

Single event:

``` json
{
  "event_id": "evt_01J...",
  "event_name": "page_view",
  "occurred_at": "2026-10-14T12:30:00Z",
  "distinct_id": "visitor_123",
  "properties": { "path": "/pricing" }
}
```

`occurred_at` is clamped to `[now - 90d, now + 1h]`; a value outside that window (or a zero time) is replaced by the server receive time so bad client clocks cannot pollute charts.

Batch:

``` json
{
  "events": [
    {
      "event_id": "evt_01J...",
      "event_name": "page_view",
      "distinct_id": "visitor_123",
      "properties": { "path": "/" }
    }
  ]
}
```

Response on accepted queue write:

``` json
{
  "status": "accepted",
  "accepted": 1,
  "rejected": 0
}
```

HTTP status: `202 Accepted`.

For MVP, prefer atomic validation of the whole batch: if any event is
invalid, reject the batch with a 4xx response and do not enqueue any
event from it. This avoids ambiguous partial success. If batch size
exceeds limit, return `413` or `400` consistently and document it.

## 2. Validation and errors

-   Missing/invalid/revoked API key: `401`.
-   Project disabled: `403`.
-   Invalid JSON/schema: `400`.
-   Body too large: `413`.
-   Rate limit exceeded: `429`, include `Retry-After` where applicable.
-   Queue unavailable: `503`.
-   Accepted queue write: `202`.

Validate before enqueue: - Body and batch limits. - Required event
ID/name. - Event name length. - Property object and serialized size. -
Timestamp parse/range. - `distinct_id` length. - Project key status.

Never include key secret in logs or error response.

## 3. Queue design

Use Redis Streams with consumer groups for the MVP unless implementation
constraints justify another Redis queue with equivalent durable
pending-message and recovery behavior.

Required semantics: - API enqueues a normalized envelope containing
project ID and validated events. - Worker reads through a consumer
group. - Worker acknowledges a message only after successful database
persistence. - On transient database error, leave/reclaim the pending
message for retry; avoid infinite hot loops. - Recover messages left
pending by crashed consumers using a pending-entry recovery mechanism. -
After retry limit, write a bounded/sanitized payload and reason to
dead-letter storage, then acknowledge the original message. - Queue and
consumer group names are configuration constants documented in README. -
Configure Redis persistence for local/demo use; document that Redis
durability is not equivalent to a replicated production message broker.

## 4. Worker behavior

1.  Start with config validation.
2.  Connect to PostgreSQL and Redis.
3.  Join consumer group.
4.  Read messages with a blocking timeout.
5.  Parse envelope and validate defensively.
6.  Persist events using batched parameterized SQL.
7.  Use `ON CONFLICT (project_id, event_id) DO NOTHING` or equivalent
    idempotent insert.
8.  Acknowledge only after commit.
9.  Emit counters and structured logs.
10. On shutdown, stop reading new messages, finish or safely leave
    in-flight messages pending, then close resources.

Use bounded worker concurrency. Start with a conservative configurable
number of workers and batch size; benchmark before tuning. Avoid one
goroutine per event without a limit.

## 5. Retry policy

-   Retry transient database/network errors with exponential backoff and
    jitter.
-   Distinguish transient infrastructure errors from permanent malformed
    messages.
-   Maximum attempts are configurable.
-   Dead-letter record includes reason category and attempt count, not
    credentials.
-   Do not retry forever without visibility.
-   If persistence succeeds but acknowledgement fails, message may be
    delivered again; uniqueness constraint must make redelivery safe.

## 6. Backpressure

-   Queue depth and oldest pending age must be observable.
-   If Redis refuses writes or queue capacity policy is reached, return
    `503`; never return accepted before queue confirmation.
-   Do not allow unlimited in-memory buffering.
-   Keep ingestion request timeout and batch limits bounded.

## 7. Event ingestion tests

-   Valid single event returns `202`.
-   Valid batch returns correct accepted count.
-   Invalid event rejects entire batch.
-   Duplicate event ID persists only once.
-   Queue outage returns `503`.
-   Worker DB outage leaves/retries message.
-   Worker restart recovers pending messages.
-   Poison message reaches dead-letter path.
-   API key regeneration invalidates old key.
