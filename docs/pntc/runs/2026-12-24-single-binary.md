# PNTC Execution Report — Single-Binary `v1.3.0` (2026-12-24)

## Environment & Footprint
- **Binary:** `./bin/kinetiq-server` (`77,995,079` bytes / `74.4 MiB`)
- **Database:** Ephemeral `postgres:16-alpine` (`kinetiq-pntc-pg`) on Docker context `kiri`, port `15432`, all 29 migrations (`000001`–`000029`) applied cleanly.
- **Mode:** `KINETIQ_AUTH_MODE=native`, `KINETIQ_WITH_WORKER=true`, `REDIS_URL=""`, `KINETIQ_WAL_DIR=/tmp/kinetiq-pntc-wal`, `KINETIQ_INGEST_ALIAS=/e`.
- **Idle RAM:** `kinetiq-server` `28.0 MiB` RSS (`28,668 KB`), `kinetiq-pntc-pg` `57.81 MiB`.
- **Post-Load RAM:** `kinetiq-server` `34.5 MiB` RSS (`35,292 KB`), `kinetiq-pntc-pg` `67.5 MiB`.

## Summary
- **Total Executed:** 35
- **PASS:** 29
- **FAIL:** 6

---

## Execution Results

| ID | Status | Observed HTTP / Metric | Notes |
| :--- | :---: | :--- | :--- |
| `PNTC-AUTH-P01` | **FAIL** | `401` (`0.005s`) | `GET /api/v1/setup/status` requires auth cookie on fresh DB |
| `PNTC-AUTH-P02` | **FAIL** | `401` (`0.001s`) | `POST /api/v1/setup` requires auth cookie on fresh DB |
| `PNTC-AUTH-P03` | PASS | `200` | Valid sign-in via `/api/auth/sign-in/email` |
| `PNTC-AUTH-P04` | PASS | `200` | Session returned with cookie |
| `PNTC-AUTH-P05` | PASS | `200` (`0.0004s`) | `{"success":true}` |
| `PNTC-AUTH-N01` | PASS | `401` (`0.0009s`) | `INVALID_EMAIL_OR_PASSWORD` |
| `PNTC-AUTH-N02` | **FAIL** | `200` (`0.078s`) | Duplicate `sign-up/email` returned `200` + token instead of `409`/`422` |
| `PNTC-AUTH-N03` | PASS | `401` (`0.0004s`) | `Missing authentication cookie` |
| `PNTC-AUTH-N04` | PASS | `200` (`0.0003s`) | `null` session after sign-out |
| `PNTC-PROJ-P01` | PASS | `201` | Project created with `sp_live_...` key |
| `PNTC-PROJ-P02` | PASS | `200` | `limit=2` returned 2 items |
| `PNTC-PROJ-P03` | PASS | `200` | Cursor pagination |
| `PNTC-PROJ-P04` | PASS | `200` (`0.0024s`) | Search filter |
| `PNTC-PROJ-P05` | PASS | `200` | `POST /api/v1/projects/bulk-archive` (`updated: 1`) |
| `PNTC-PROJ-P06` | PASS | `200` | `POST /api/v1/projects/bulk-archive` (`updated: 1`) |
| `PNTC-PROJ-N01` | PASS | `400` (`0.0012s`) | `INVALID_CURSOR` |
| `PNTC-PROJ-N02` | PASS | `401` (`0.0003s`) | Unauthenticated project GET |
| `PNTC-PROJ-N03` | PASS | `404` (`0.0018s`) | `Project not found` |
| `PNTC-INGEST-P01` | PASS | `200` | `gzip_bytes=4044` (`3.95 KB`), `Cache-Control: public, max-age=3600`, `Etag` |
| `PNTC-INGEST-P02` | PASS | `202` (`0.0010s`) | `accepted: 1, rejected: 0` |
| `PNTC-INGEST-P03` | PASS | `202` (`0.0011s`) | Neutral alias `/e` accepted |
| `PNTC-INGEST-P04` | PASS | `202` (`0.0009s` / `0.0081s`) | PostHog `/capture` and `/batch` accepted |
| `PNTC-INGEST-P05` | PASS | `202` (`0.0012s`–`0.0015s`) | Segment `/v1/t`, `/v1/i`, `/v1/batch` accepted |
| `PNTC-INGEST-N01` | PASS | `401` (`0.0005s`) | Missing API key |
| `PNTC-INGEST-N02` | PASS | `401` (`0.0003s`) | Invalid API key |
| `PNTC-INGEST-N03` | PASS | `400` (`0.0007s`) | `INVALID_BODY` |
| `PNTC-ANALYTICS-P01` | PASS | `200` | `tz=Asia/Jakarta` & `compare=previous_period` (`total_events: 2, unique_distinct_ids: 1`) |
| `PNTC-GROWTH-P01` | PASS | `201` | Annotation created |
| `PNTC-GROWTH-P02` | PASS | `200` | Annotations listed |
| `PNTC-GROWTH-P03` | **FAIL** | `404` | `DELETE /api/v1/projects/:id/annotations/:annId` returned `404` |
| `PNTC-GROWTH-P04` | PASS | `201` | Share dashboard created (`slug: pub_...`) |
| `PNTC-GROWTH-P05` | **FAIL** | `401` | `GET /api/v1/public/dashboards/:slug` returned `401 Missing authentication cookie` |
| `PNTC-GROWTH-P06` | PASS | `200` | `GET /share/:slug` returned `200` HTML |
| `PNTC-GROWTH-N01` | PASS | `400` | Empty `label` rejected (`VALIDATION_ERROR`) |
| `PNTC-GROWTH-N02` | **FAIL** | `401` (`0.0004s`) | Unknown slug returned `401` instead of `404` |
| `PNTC-UI-P01..P04` | PASS | `200` | `/`, `/login`, `/setup`, `/app` all returned `text/html; charset=utf-8` |
| `PNTC-WAL-P01` | PASS | `wal.log` + `wal.offset` | Redis-free startup & worker flush to Postgres succeeded |

---

## Bugs Discovered
1. **Setup endpoints gated by auth (`PNTC-AUTH-P01`, `PNTC-AUTH-P02`):** `GET /api/v1/setup/status` and `POST /api/v1/setup` return `401 UNAUTHORIZED` (`Missing authentication cookie`) on a fresh empty database.
2. **Duplicate email sign-up (`PNTC-AUTH-N02`):** `POST /api/auth/sign-up/email` with an existing email returns `200 OK` with a new token instead of `409`/`422`.
3. **Public dashboard API gated by auth (`PNTC-GROWTH-P05`, `PNTC-GROWTH-N02`):** `GET /api/v1/public/dashboards/:slug` returns `401 UNAUTHORIZED` (`Missing authentication cookie`) for both valid and unknown slugs.
4. **Annotation delete route (`PNTC-GROWTH-P03`):** `DELETE /api/v1/projects/:id/annotations/:annId` returned `404`.
