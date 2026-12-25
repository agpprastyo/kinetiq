# PNTC Suite: Zero-Build SDK, Ingestion & Adapters

Target: `kinetiq-server --with-worker` (`KINETIQ_AUTH_MODE=native`, `REDIS_URL=""`, `KINETIQ_INGEST_ALIAS=/e`).

---

## 1. Zero-Build First-Party SDK (`/kinetiq.js`) (4 cases)

| ID | Type | Endpoint / Action | Expected Result |
| :--- | :---: | :--- | :--- |
| `PNTC-INGEST-P01` | Positive | `GET /kinetiq.js` (`Accept-Encoding: gzip`) | `200 OK`, `Cache-Control`, `ETag`, `gzip`, `< 4 KB` |
| `PNTC-INGEST-P02` | Positive | `GET /kinetiq.js` with `If-None-Match: <ETag>` | `304 Not Modified` |
| `PNTC-INGEST-P03` | Positive | `GET /kinetiq.js` without `Accept-Encoding` | `200 OK` (`application/javascript`), valid JS |
| `PNTC-INGEST-P13` | Positive | `GET /kinetiq.min.js` | `200 OK` (`application/javascript`), `Cache-Control` set |
| `PNTC-INGEST-N01` | Negative | `POST /kinetiq.js` | `405 Method Not Allowed` |
| `PNTC-INGEST-N16` | Negative | `DELETE /kinetiq.js` | `405 Method Not Allowed` |

---

## 2. Native Event Ingestion (`/api/v1/ingest` & `/e`) (12 cases)

| ID | Type | Endpoint / Action | Expected Result |
| :--- | :---: | :--- | :--- |
| `PNTC-INGEST-P04` | Positive | `POST /api/v1/ingest` (single event + Bearer key) | `202 Accepted` (`accepted: 1, rejected: 0`) |
| `PNTC-INGEST-P05` | Positive | `POST /api/v1/ingest` (batch of 5 events + Bearer key) | `202 Accepted` (`accepted: 5, rejected: 0`) |
| `PNTC-INGEST-P06` | Positive | `POST /e` (neutral alias + Bearer key) | `202 Accepted` (`accepted: 1, rejected: 0`) |
| `PNTC-INGEST-P07` | Positive | `POST /api/v1/ingest` duplicate `event_id` (idempotency) | `202 Accepted`, deduplicated in storage |
| `PNTC-INGEST-P14` | Positive | `POST /api/v1/ingest` with `x-api-key` header | `202 Accepted` (`accepted: 1, rejected: 0`) |
| `PNTC-INGEST-P15` | Positive | `POST /api/v1/ingest` batch of 50 events | `202 Accepted` (`accepted: 50, rejected: 0`) |
| `PNTC-INGEST-P16` | Positive | `POST /api/v1/ingest` with nested `properties` & `$pageview` | `202 Accepted`, properties preserved |
| `PNTC-INGEST-P17` | Positive | `POST /api/v1/ingest` with explicit ISO-8601 `timestamp` | `202 Accepted`, custom timestamp stored |
| `PNTC-INGEST-P18` | Positive | Duplicate `event_id` re-sent after server restart | `202 Accepted`, still deduplicated in Postgres |
| `PNTC-INGEST-N02` | Negative | `POST /api/v1/ingest` (missing API key) | `401 Unauthorized` |
| `PNTC-INGEST-N03` | Negative | `POST /api/v1/ingest` (invalid API key) | `401 Unauthorized` |
| `PNTC-INGEST-N04` | Negative | `POST /api/v1/ingest` (revoked/rotated old API key) | `401 Unauthorized` |
| `PNTC-INGEST-N05` | Negative | `POST /api/v1/ingest` (malformed JSON) | `400 Bad Request` (`INVALID_BODY`) |
| `PNTC-INGEST-N06` | Negative | `POST /api/v1/ingest` (empty `events: []` array) | `400 Bad Request` |
| `PNTC-INGEST-N07` | Negative | `POST /api/v1/ingest` (missing `event` name) | `400`/`202` with `rejected >= 1` |
| `PNTC-INGEST-N08` | Negative | `POST /api/v1/ingest` (oversized payload > limit) | `413 Payload Too Large` or `400` |
| `PNTC-INGEST-N09` | Negative | `POST /e` (missing API key) | `401 Unauthorized` |
| `PNTC-INGEST-N17` | Negative | `POST /api/v1/ingest` (wrong `Content-Type: text/plain` invalid body) | `400 Bad Request` |
| `PNTC-INGEST-N18` | Negative | `POST /api/v1/ingest` (`properties` as string instead of object) | `400`/`202` with `rejected >= 1` |
| `PNTC-INGEST-N19` | Negative | `POST /api/v1/ingest` (batch exceeding max batch size) | `400`/`413` rejecting oversized batch |
| `PNTC-INGEST-N20` | Negative | `POST /e` (invalid API key) | `401 Unauthorized` |

---

## 3. PostHog Compatibility Adapter (`/capture`, `/batch`) (5 cases)

| ID | Type | Endpoint / Action | Expected Result |
| :--- | :---: | :--- | :--- |
| `PNTC-INGEST-P08` | Positive | `POST /capture` (`api_key` in body) | `202 Accepted` |
| `PNTC-INGEST-P09` | Positive | `POST /batch` (`api_key` + `batch[]`) | `202 Accepted` |
| `PNTC-INGEST-P19` | Positive | `POST /capture` with `$identify` & `$set` properties | `202 Accepted` |
| `PNTC-INGEST-N10` | Negative | `POST /capture` (missing `api_key`) | `401 Unauthorized` |
| `PNTC-INGEST-N11` | Negative | `POST /capture` (invalid `api_key`) | `401 Unauthorized` |
| `PNTC-INGEST-N12` | Negative | `POST /batch` (malformed JSON) | `400 Bad Request` |
| `PNTC-INGEST-N21` | Negative | `POST /batch` (empty `batch: []`) | `400 Bad Request` |

---

## 4. Segment Compatibility Adapter (`/v1/t`, `/v1/i`, `/v1/batch`) (6 cases)

| ID | Type | Endpoint / Action | Expected Result |
| :--- | :---: | :--- | :--- |
| `PNTC-INGEST-P10` | Positive | `POST /v1/t` (Segment track + Basic/Bearer key) | `202 Accepted` |
| `PNTC-INGEST-P11` | Positive | `POST /v1/i` (Segment identify + Basic/Bearer key) | `202 Accepted` |
| `PNTC-INGEST-P12` | Positive | `POST /v1/batch` (Segment batch + Basic/Bearer key) | `202 Accepted` |
| `PNTC-INGEST-P20` | Positive | `POST /v1/p` (Segment page + Basic/Bearer key) | `202 Accepted` |
| `PNTC-INGEST-P21` | Positive | `POST /v1/t` with `anonymousId` only (no `userId`) | `202 Accepted` |
| `PNTC-INGEST-N13` | Negative | `POST /v1/t` (missing key) | `401 Unauthorized` |
| `PNTC-INGEST-N14` | Negative | `POST /v1/i` (invalid key) | `401 Unauthorized` |
| `PNTC-INGEST-N15` | Negative | `POST /v1/batch` (malformed JSON) | `400 Bad Request` |
| `PNTC-INGEST-N22` | Negative | `POST /v1/t` (missing `event` name) | `400 Bad Request` |
| `PNTC-INGEST-N23` | Negative | `POST /v1/batch` (empty `batch: []`) | `400 Bad Request` |
