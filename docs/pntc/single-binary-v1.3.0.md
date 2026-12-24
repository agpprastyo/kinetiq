# PNTC Suite: Single-Binary Go-Native Mode (`v1.3.0`)

Target: `kinetiq-server --with-worker` (`KINETIQ_AUTH_MODE=native`, `REDIS_URL=""`, `KINETIQ_WAL_DIR=/tmp/kinetiq-pntc-wal`, `KINETIQ_INGEST_ALIAS=/e`).

---

## 1. Setup & Go-Native Auth (`internal/goauth`)

| ID | Type | Endpoint / Action | Expected Result |
| :--- | :---: | :--- | :--- |
| `PNTC-AUTH-P01` | Positive | `GET /api/v1/setup/status` | `200 OK` with setup status (`needs_setup`) |
| `PNTC-AUTH-P02` | Positive | `POST /api/v1/setup` (first admin) | `200`/`201` creating first admin & org |
| `PNTC-AUTH-P03` | Positive | `POST /api/auth/sign-in/email` (valid) | `200 OK` with session cookie |
| `PNTC-AUTH-P04` | Positive | `GET /api/auth/get-session` (with cookie) | `200 OK` with user & session JSON |
| `PNTC-AUTH-P05` | Positive | `POST /api/auth/sign-out` | `200 OK` (`{"success":true}`), clears session |
| `PNTC-AUTH-N01` | Negative | `POST /api/auth/sign-in/email` (wrong password) | `401 Unauthorized` |
| `PNTC-AUTH-N02` | Negative | `POST /api/auth/sign-up/email` (duplicate email) | `409 Conflict` or `422` rejecting duplicate |
| `PNTC-AUTH-N03` | Negative | `GET /api/v1/projects` (unauthenticated) | `401 Unauthorized` |
| `PNTC-AUTH-N04` | Negative | `GET /api/auth/get-session` (after sign-out) | `200 OK` with `null` body |

---

## 2. Workspace & Projects RBAC

| ID | Type | Endpoint / Action | Expected Result |
| :--- | :---: | :--- | :--- |
| `PNTC-PROJ-P01` | Positive | `POST /api/v1/projects` | `201 Created` returning project `id` & `api_key` |
| `PNTC-PROJ-P02` | Positive | `GET /api/v1/projects?limit=2` | `200 OK` with up to 2 items |
| `PNTC-PROJ-P03` | Positive | `GET /api/v1/projects?limit=2&cursor=<next>` | `200 OK` with next page |
| `PNTC-PROJ-P04` | Positive | `GET /api/v1/projects?search=Alpha` | `200 OK` filtered results |
| `PNTC-PROJ-P05` | Positive | `POST /api/v1/projects/bulk-archive` (`archived: true`) | `200 OK` |
| `PNTC-PROJ-P06` | Positive | `POST /api/v1/projects/bulk-archive` (`archived: false`) | `200 OK` |
| `PNTC-PROJ-N01` | Negative | `GET /api/v1/projects?cursor=invalid-cursor-xyz` | `400 Bad Request` (`INVALID_CURSOR`) |
| `PNTC-PROJ-N02` | Negative | `GET /api/v1/projects/:id` (unauthenticated) | `401 Unauthorized` |
| `PNTC-PROJ-N03` | Negative | `GET /api/v1/projects/00000000-0000-0000-0000-000000000000` | `404 Not Found` |

---

## 3. Zero-Build SDK & Ingestion

| ID | Type | Endpoint / Action | Expected Result |
| :--- | :---: | :--- | :--- |
| `PNTC-INGEST-P01` | Positive | `GET /kinetiq.js` (`Accept-Encoding: gzip`) | `200 OK`, `Cache-Control`, `ETag`, `gzip`, `< 4 KB` |
| `PNTC-INGEST-P02` | Positive | `POST /api/v1/ingest` (valid batch + Bearer key) | `202 Accepted` (`accepted: 1, rejected: 0`) |
| `PNTC-INGEST-P03` | Positive | `POST /e` (neutral alias + Bearer key) | `202 Accepted` (`accepted: 1, rejected: 0`) |
| `PNTC-INGEST-P04` | Positive | PostHog `POST /capture` & `POST /batch` | `202 Accepted` |
| `PNTC-INGEST-P05` | Positive | Segment `POST /v1/t`, `/v1/i`, `/v1/batch` | `202 Accepted` |
| `PNTC-INGEST-N01` | Negative | `POST /api/v1/ingest` (missing API key) | `401 Unauthorized` |
| `PNTC-INGEST-N02` | Negative | `POST /api/v1/ingest` (invalid API key) | `401 Unauthorized` |
| `PNTC-INGEST-N03` | Negative | `POST /api/v1/ingest` (malformed JSON) | `400 Bad Request` (`INVALID_BODY`) |

---

## 4. In-Process Worker, Analytics & Growth Loops

| ID | Type | Endpoint / Action | Expected Result |
| :--- | :---: | :--- | :--- |
| `PNTC-ANALYTICS-P01` | Positive | `GET /api/v1/projects/:id/analytics/summary?from=...&to=...&tz=Asia/Jakarta&compare=previous_period` | `200 OK`, no `tz` error, `total_events >= 2` |
| `PNTC-GROWTH-P01` | Positive | `POST /api/v1/projects/:id/annotations` | `201 Created` |
| `PNTC-GROWTH-P02` | Positive | `GET /api/v1/projects/:id/annotations` | `200 OK` |
| `PNTC-GROWTH-P03` | Positive | `DELETE /api/v1/projects/:id/annotations/:annId` | `200`/`204` |
| `PNTC-GROWTH-P04` | Positive | `POST /api/v1/projects/:id/shares` | `201 Created` returning `slug` |
| `PNTC-GROWTH-P05` | Positive | `GET /api/v1/public/dashboards/:slug` | `200 OK` without auth cookie |
| `PNTC-GROWTH-P06` | Positive | `GET /share/:slug` | `200 OK` HTML |
| `PNTC-GROWTH-N01` | Negative | `POST /api/v1/projects/:id/annotations` (empty `label`) | `400 Bad Request` (`VALIDATION_ERROR`) |
| `PNTC-GROWTH-N02` | Negative | `GET /api/v1/public/dashboards/nonexistent-slug-999` | `404 Not Found` |

---

## 5. Embedded SvelteKit UI

| ID | Type | Endpoint / Action | Expected Result |
| :--- | :---: | :--- | :--- |
| `PNTC-UI-P01` | Positive | `GET /` | `200 OK` (`text/html`) |
| `PNTC-UI-P02` | Positive | `GET /login` | `200 OK` (`text/html`) |
| `PNTC-UI-P03` | Positive | `GET /setup` | `200 OK` (`text/html`) |
| `PNTC-UI-P04` | Positive | `GET /app` | `200 OK` (`text/html`) |

---

## 6. Redis-Free Resilience (`DiskWAL`)

| ID | Type | Endpoint / Action | Expected Result |
| :--- | :---: | :--- | :--- |
| `PNTC-WAL-P01` | Positive | Startup + ingest + worker flush with `REDIS_URL=""` | `wal.log` & `wal.offset` created; events flushed to Postgres |
