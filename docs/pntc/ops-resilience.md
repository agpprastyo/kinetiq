# PNTC Suite: Operations, Resilience, CLI & Security

Target: `kinetiq-server --with-worker` (`KINETIQ_AUTH_MODE=native`, `REDIS_URL=""`, `KINETIQ_WAL_DIR=/tmp/kinetiq-pntc-wal`).

---

## 1. Embedded SvelteKit UI Routes (5 cases)

| ID | Type | Endpoint / Action | Expected Result |
| :--- | :---: | :--- | :--- |
| `PNTC-UI-P01` | Positive | `GET /` | `200 OK` (`text/html; charset=utf-8`) |
| `PNTC-UI-P02` | Positive | `GET /login` | `200 OK` (`text/html; charset=utf-8`) |
| `PNTC-UI-P03` | Positive | `GET /setup` | `200 OK` (`text/html; charset=utf-8`) |
| `PNTC-UI-P04` | Positive | `GET /app` | `200 OK` (`text/html; charset=utf-8`) |
| `PNTC-UI-N01` | Negative | `GET /api/v1/nonexistent-endpoint` | `404 Not Found` JSON (not SPA HTML) |

---

## 2. Redis-Free Mode & `DiskWAL` Durability (3 cases)

| ID | Type | Endpoint / Action | Expected Result |
| :--- | :---: | :--- | :--- |
| `PNTC-WAL-P01` | Positive | Startup + ingest + worker flush with `REDIS_URL=""` | `wal.log` & `wal.offset` created; events flushed to Postgres |
| `PNTC-WAL-P02` | Positive | Ingest event, restart `kinetiq-server` cleanly, verify persistence | Event survives restart and is queryable in Postgres |
| `PNTC-WAL-P03` | Positive | Graceful shutdown (`SIGTERM`) flushes in-flight WAL batch | Zero event loss on clean shutdown |
| `PNTC-WAL-N01` | Negative | Startup with unwritable `KINETIQ_WAL_DIR` | Fails fast with clear permission error |
| `PNTC-WAL-N02` | Negative | Corrupted/truncated trailing WAL line on startup | Logs warning and skips bad record without crashing |

---

## 3. Health, Readiness & DLQ Operations (6 cases)

| ID | Type | Endpoint / Action | Expected Result |
| :--- | :---: | :--- | :--- |
| `PNTC-OPS-P01` | Positive | `GET /healthz` | `200 OK` |
| `PNTC-OPS-P02` | Positive | `GET /api/v1/ops/dlq` (authenticated owner) | `200 OK` listing DLQ items |
| `PNTC-OPS-P03` | Positive | `POST /api/v1/ops/dlq/replay-all` (authenticated owner) | `200 OK` |
| `PNTC-OPS-P04` | Positive | `GET /readyz` (or readiness check) | `200 OK` confirming DB connectivity |
| `PNTC-OPS-P05` | Positive | `GET /api/v1/ops/backup` (authenticated owner) | `200 OK` exporting workspace backup |
| `PNTC-OPS-N01` | Negative | `GET /api/v1/ops/dlq` (unauthenticated) | `401 Unauthorized` |
| `PNTC-OPS-N02` | Negative | `POST /api/v1/ops/dlq/replay/00000000-0000-0000-0000-000000000000` | `404 Not Found` |
| `PNTC-OPS-N03` | Negative | `DELETE /api/v1/ops/dlq/00000000-0000-0000-0000-000000000000` | `404 Not Found` |
| `PNTC-OPS-N04` | Negative | `GET /api/v1/ops/dlq` as `viewer` role | `403 Forbidden` |

---

## 4. CLI Subcommands (`kinetiq`) (4 cases)

| ID | Type | Endpoint / Action | Expected Result |
| :--- | :---: | :--- | :--- |
| `PNTC-CLI-P01` | Positive | `kinetiq version` | `0` exit code printing version string |
| `PNTC-CLI-P02` | Positive | `kinetiq doctor` | Runs system/DB/HTTP checks and prints report |
| `PNTC-CLI-N01` | Negative | `kinetiq tail` (missing `--project-id`) | Non-zero exit code with usage error |
| `PNTC-CLI-N02` | Negative | `kinetiq unknown-cmd` | Non-zero exit code |

---

## 5. Security Headers, CORS & Error Hygiene (5 cases)

| ID | Type | Endpoint / Action | Expected Result |
| :--- | :---: | :--- | :--- |
| `PNTC-SEC-P01` | Positive | `GET /healthz` security headers check (`#202`) | `X-Content-Type-Options: nosniff`, `X-Frame-Options` |
| `PNTC-SEC-P02` | Positive | `OPTIONS /api/v1/ingest` with allowed `Origin` | `200`/`204` with `Access-Control-Allow-Origin` |
| `PNTC-SEC-P03` | Positive | `GET /` & `/login` security headers check | `X-Content-Type-Options: nosniff`, `X-Frame-Options` |
| `PNTC-SEC-P04` | Positive | `GET /api/v1/projects` security headers check | `X-Content-Type-Options: nosniff` |
| `PNTC-SEC-P05` | Positive | `GET /kinetiq.js` security headers check | `X-Content-Type-Options: nosniff` |
| `PNTC-SEC-N01` | Negative | `OPTIONS /api/v1/projects` with disallowed `Origin: https://evil.example` | No wildcard `*` `Access-Control-Allow-Origin` |
| `PNTC-SEC-N02` | Negative | Trigger `400`/`500` error and inspect response body | No internal port, stack trace, or DB DSN leaked |
| `PNTC-SEC-N03` | Negative | Burst requests exceeding rate limit (if enabled) | `429 Too Many Requests` or clean handling |
| `PNTC-SEC-N04` | Negative | `GET /api/v1/projects` with `X-Forwarded-For` spoofing | Untrusted proxy headers ignored |
