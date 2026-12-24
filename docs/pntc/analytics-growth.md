# PNTC Suite: Analytics, Projects Pagination & Growth Loops

Target: `kinetiq-server --with-worker` (`KINETIQ_AUTH_MODE=native`, `REDIS_URL=""`, `KINETIQ_WAL_DIR=/tmp/kinetiq-pntc-wal`).

---

## 1. Analytics Summary, Timezone & Comparison (6 cases)

| ID | Type | Endpoint / Action | Expected Result |
| :--- | :---: | :--- | :--- |
| `PNTC-ANALYTICS-P01` | Positive | `GET /api/v1/projects/:id/analytics/summary?from=...&to=...&tz=Asia/Jakarta` | `200 OK`, no `tz` error, `total_events >= 1` |
| `PNTC-ANALYTICS-P02` | Positive | `GET /api/v1/projects/:id/analytics/summary?from=...&to=...&tz=UTC&compare=previous_period` | `200 OK` with `previous_period` comparison |
| `PNTC-ANALYTICS-P03` | Positive | `GET /api/v1/projects/:id/analytics/volume?from=...&to=...&tz=Asia/Jakarta` | `200 OK` time-series buckets |
| `PNTC-ANALYTICS-N01` | Negative | `GET /api/v1/projects/:id/analytics/summary?tz=Invalid/Zone` | `400 Bad Request` |
| `PNTC-ANALYTICS-N02` | Negative | `GET /api/v1/projects/:id/analytics/summary?from=2099-01-01&to=2099-01-02` | `200 OK` with `total_events: 0` |
| `PNTC-ANALYTICS-N03` | Negative | `GET /api/v1/projects/:id/analytics/summary` (unauthenticated) | `401 Unauthorized` |

---

## 2. Project List Cursor Pagination, Search & Bulk Actions (7 cases)

| ID | Type | Endpoint / Action | Expected Result |
| :--- | :---: | :--- | :--- |
| `PNTC-PROJ-P01` | Positive | `GET /api/v1/projects?limit=2` | `200 OK` with up to 2 items + `next_cursor` |
| `PNTC-PROJ-P02` | Positive | `GET /api/v1/projects?limit=2&cursor=<next_cursor>` | `200 OK` with next page |
| `PNTC-PROJ-P03` | Positive | `GET /api/v1/projects?search=Alpha` | `200 OK` filtered results |
| `PNTC-PROJ-P04` | Positive | `POST /api/v1/projects/bulk-archive` (`archived: true`) | `200 OK` (`updated >= 1`) |
| `PNTC-PROJ-P05` | Positive | `POST /api/v1/projects/bulk-archive` (`archived: false`) | `200 OK` (`updated >= 1`) |
| `PNTC-PROJ-N01` | Negative | `GET /api/v1/projects?cursor=invalid-cursor-xyz` | `400 Bad Request` (`INVALID_CURSOR`) |
| `PNTC-PROJ-N02` | Negative | `POST /api/v1/projects/bulk-archive` (empty `project_ids: []`) | `400 Bad Request` |

---

## 3. Funnels, Retention & Anomaly Detection (5 cases)

| ID | Type | Endpoint / Action | Expected Result |
| :--- | :---: | :--- | :--- |
| `PNTC-ANALYTICS-P04` | Positive | `GET /api/v1/projects/:id/analytics/funnel?steps=page_view,signup` | `200 OK` funnel conversion steps |
| `PNTC-ANALYTICS-P05` | Positive | `GET /api/v1/projects/:id/analytics/retention?from=...&to=...` | `200 OK` cohort retention matrix |
| `PNTC-ANALYTICS-P06` | Positive | `GET /api/v1/projects/:id/intelligence/anomaly` | `200 OK` anomaly check response |
| `PNTC-ANALYTICS-N04` | Negative | `GET /api/v1/projects/:id/analytics/funnel` (missing `steps`) | `400 Bad Request` |
| `PNTC-ANALYTICS-N05` | Negative | `GET /api/v1/projects/:id/intelligence/anomaly` (unauthenticated) | `401 Unauthorized` |

---

## 4. Deploy Annotations & Public Shareable Dashboards (10 cases)

| ID | Type | Endpoint / Action | Expected Result |
| :--- | :---: | :--- | :--- |
| `PNTC-GROWTH-P01` | Positive | `POST /api/v1/projects/:id/annotations` | `201 Created` returning annotation `id` |
| `PNTC-GROWTH-P02` | Positive | `GET /api/v1/projects/:id/annotations` | `200 OK` listing annotations |
| `PNTC-GROWTH-P03` | Positive | `PATCH /api/v1/projects/:id/annotations/:annId` | `200 OK` updating annotation |
| `PNTC-GROWTH-P04` | Positive | `DELETE /api/v1/projects/:id/annotations/:annId` | `200`/`204` deleting annotation |
| `PNTC-GROWTH-P05` | Positive | `POST /api/v1/projects/:id/shares` | `201 Created` returning `slug` |
| `PNTC-GROWTH-P06` | Positive | `GET /api/v1/public/dashboards/:slug` (no auth cookie) | `200 OK` public dashboard JSON |
| `PNTC-GROWTH-P07` | Positive | `GET /share/:slug` | `200 OK` HTML |
| `PNTC-GROWTH-N01` | Negative | `POST /api/v1/projects/:id/annotations` (empty `label`) | `400 Bad Request` (`VALIDATION_ERROR`) |
| `PNTC-GROWTH-N02` | Negative | `DELETE /api/v1/projects/:id/annotations/00000000-0000-0000-0000-000000000000` | `404 Not Found` |
| `PNTC-GROWTH-N03` | Negative | `GET /api/v1/public/dashboards/nonexistent-slug-999` (no auth) | `404 Not Found` |
