# 🛡️ Enterprise Complete PNTC Matrix (Positive & Negative Test Cases)
### Kinetiq / Kinetiq Real-Time Analytics Platform

Dokumen ini merupakan **Super-Matrix PNTC (Positive & Negative Test Cases)** terlengkap dan terukur untuk kebutuhan pengujian menyeluruh (End-to-End, Boundary, Security, Concurrency, & Failure Recovery) oleh **AI Agent** atau Automation Test Runner.

Matriks ini mencakup **14 Domain Arsitektur** dengan total **200 Skenario Pengujian Deterministik**.

---

## 📊 Ringkasan Domain & Distribusi Skenario

| No | Modul / Domain Pengujian | Target URL / Layer | Positive (P) | Negative (N) | Total |
| :---: | :--- | :--- | :---: | :---: | :---: |
| **1** | **Authentication, Session & Credentials** | `:3001/api/auth` | 8 | 10 | **18** |
| **2** | **Project Lifecycle & Multi-Key Management** | `:8080/api/v1/projects` | 8 | 8 | **16** |
| **3** | **Event Ingestion Pipeline & Schemas** | `:8080/api/v1/ingest` | 10 | 12 | **22** |
| **4** | **Worker Processing, Idempotency & Stream DLQ** | Redis Streams -> Worker -> DB | 8 | 8 | **16** |
| **5** | **Analytics Aggregations, Timeseries & Breakdown** | `:8080/api/v1/projects/:id/analytics` | 8 | 8 | **16** |
| **6** | **Conversion Funnel Math & Drop-off Analysis** | `:8080/api/v1/projects/:id/analytics/funnel` | 5 | 5 | **10** |
| **7** | **Real-Time Live SSE Streaming & PubSub** | `:8080/api/v1/projects/:id/live` | 6 | 4 | **10** |
| **8** | **Data Export (CSV/JSON) & Audit Event Purge** | `:8080/api/v1/projects/:id/export` | 6 | 6 | **12** |
| **9** | **Alerting Rules, Dynamic Thresholds & Webhooks** | `:8080/api/v1/projects/:id/alerts` | 7 | 7 | **14** |
| **10** | **Billing, Subscriptions, IPN & Quota Enforcer** | `:8080/api/v1/billing` | 8 | 8 | **16** |
| **11** | **Workspace Custom Roles & Granular RBAC** | `:3001/api/workspace` | 8 | 8 | **16** |
| **12** | **Platform Staff Mission Control (`/ops`)** | `:8080/api/v1/ops` & `:3001/api/ops` | 8 | 8 | **16** |
| **13** | **Observability, Tracing Headers & Healthchecks** | `/readyz`, `/metrics`, W3C Tracing | 6 | 4 | **10** |
| **14** | **Frontend SvelteKit UI Routes & Auth Guards** | `http://localhost:5173` | 5 | 3 | **8** |
| **TOTAL** | **Semua Domain Terpadu** | **Full System Architecture** | **99** | **101** | **200 Skenario** |

---

## 1. Authentication, Session & Credentials (`:3001`)

| TC ID | Tipe | Skenario Pengujian | Request / Payload | Expected Output & Assertion |
| :--- | :---: | :--- | :--- | :--- |
| `AUTH-P01` | **P** | Sign-up user baru dengan email & password valid | `POST /api/auth/sign-up/email`<br>`{"name":"Owner","email":"u1@test.local","password":"Password123!"}` | HTTP `200 OK`, cookie `better-auth.session_token`, body `user.id` |
| `AUTH-P02` | **P** | Sign-in email & password | `POST /api/auth/sign-in/email`<br>`{"email":"u1@test.local","password":"Password123!"}` | HTTP `200 OK`, session token valid |
| `AUTH-P03` | **P** | Get active session profile | `GET /api/auth/get-session`<br>Cookie: `<valid_session>` | HTTP `200 OK`, user payload matches authenticated session |
| `AUTH-P04` | **P** | Internal session introspection via Secret | `POST /internal/session/introspect`<br>Header `X-Internal-Auth: <secret>`<br>`{"cookie":"<valid_cookie>"}` | HTTP `200 OK`, `authenticated: true`, `user.id` matches |
| `AUTH-P05` | **P** | User update display name | `POST /api/auth/update-user`<br>`{"name":"Owner Updated"}` | HTTP `200 OK`, `user.name == "Owner Updated"` |
| `AUTH-P06` | **P** | Change password dengan old password valid | `POST /api/auth/change-password`<br>`{"currentPassword":"Password123!","newPassword":"NewPassword456!"}` | HTTP `200 OK` |
| `AUTH-P07` | **P** | Sign-in dengan password baru setelah ganti | `POST /api/auth/sign-in/email`<br>`{"email":"u1@test.local","password":"NewPassword456!"}` | HTTP `200 OK` |
| `AUTH-P08` | **P** | Sign-out user aktif | `POST /api/auth/sign-out`<br>Cookie: `<valid_session>` | HTTP `200 OK`, cookie invalidation |
| `AUTH-N01` | **N** | Sign-up email invalid | `POST /api/auth/sign-up/email`<br>`{"name":"Bad","email":"not-an-email","password":"Password123!"}` | HTTP `400 Bad Request` |
| `AUTH-N02` | **N** | Sign-up password < 8 karakter | `POST /api/auth/sign-up/email`<br>`{"name":"Short","email":"s@test.local","password":"123"}` | HTTP `400 Bad Request` |
| `AUTH-N03` | **N** | Sign-up email duplikat | `POST /api/auth/sign-up/email` dengan email yang sudah ada | HTTP `422` / `400` email already in use |
| `AUTH-N04` | **N** | Sign-in password salah | `POST /api/auth/sign-in/email`<br>`{"email":"u1@test.local","password":"Wrong!"}` | HTTP `401` / `400` invalid credentials |
| `AUTH-N05` | **N** | Sign-in user yang belum terdaftar | `POST /api/auth/sign-in/email`<br>`{"email":"ghost@test.local","password":"Password123!"}` | HTTP `401` / `400` user not found |
| `AUTH-N06` | **N** | Introspect tanpa X-Internal-Auth | `POST /internal/session/introspect` (no header) | HTTP `401 Unauthorized` |
| `AUTH-N07` | **N** | Introspect token palsu | `POST /internal/session/introspect`<br>`{"cookie":"better-auth.session_token=fake_tok"}` | HTTP `200 OK`, `authenticated: false` |
| `AUTH-N08` | **N** | Akses API setelah sign-out | `GET /api/v1/projects` dengan token lama | HTTP `401 Unauthorized` |
| `AUTH-N09` | **N** | Ganti password dengan current password keliru | `POST /api/auth/change-password`<br>`{"currentPassword":"Wrong!","newPassword":"NewPassword456!"}` | HTTP `400 Bad Request` |
| `AUTH-N10` | **N** | Session hijack attempt dengan modified cookie signature | Modifikasi 4 karakter terakhir cookie string | HTTP `401 Unauthorized` (`Invalid session signature`) |

---

## 2. Project Lifecycle & Multi-API-Key Management (`:8080`)

| TC ID | Tipe | Skenario Pengujian | Request / Payload | Expected Output & Assertion |
| :--- | :---: | :--- | :--- | :--- |
| `PROJ-P01` | **P** | Buat project baru | `POST /api/v1/projects`<br>`{"name":"Mobile Analytics"}` | HTTP `201 Created`, UUID `id`, `api_key` `sp_live_*` |
| `PROJ-P02` | **P** | List all projects milik owner | `GET /api/v1/projects` | HTTP `200 OK`, array projects minimal berisi 1 item |
| `PROJ-P03` | **P** | Get detail project by ID | `GET /api/v1/projects/:id` | HTTP `200 OK`, matches owner user |
| `PROJ-P04` | **P** | Update project settings & retention | `PATCH /api/v1/projects/:id`<br>`{"name":"Mobile App v2","retention_days":60,"allowed_origins":"https://myapp.com"}` | HTTP `200 OK`, `retention_days == 60` |
| `PROJ-P05` | **P** | Buat secondary API key | `POST /api/v1/projects/:id/keys`<br>`{"name":"Staging Server Key"}` | HTTP `201 Created`, secondary key `sp_live_*` |
| `PROJ-P06` | **P** | List multiple active API keys | `GET /api/v1/projects/:id/keys` | HTTP `200 OK`, list minimal 2 keys |
| `PROJ-P07` | **P** | Rotate primary API key | `POST /api/v1/projects/:id/rotate-key` | HTTP `200 OK`, new primary key generated |
| `PROJ-P08` | **P** | Soft delete / remove project | `DELETE /api/v1/projects/:id` | HTTP `200 OK`, project marked deleted |
| `PROJ-N01` | **N** | Buat project tanpa cookie | `POST /api/v1/projects` (No cookie) | HTTP `401 Unauthorized` |
| `PROJ-N02` | **N** | Buat project nama kosong | `POST /api/v1/projects`<br>`{"name":""}` | HTTP `400 Bad Request` |
| `PROJ-N03` | **N** | Buat project nama whitespace | `POST /api/v1/projects`<br>`{"name":"    "}` | HTTP `400 Bad Request` |
| `PROJ-N04` | **N** | Buat project nama > 100 char | `POST /api/v1/projects`<br>`{"name":"101+ characters..."}` | HTTP `400 Bad Request` |
| `PROJ-N05` | **N** | Buat project nama duplikat | `POST /api/v1/projects`<br>`{"name":"Mobile Analytics"}` (sama) | HTTP `409 Conflict` |
| `PROJ-N06` | **N** | Ingest pakai old key yang di-rotate | `POST /api/v1/ingest` pakai primary key lama | HTTP `401 Unauthorized` |
| `PROJ-N07` | **N** | Ingest pakai secondary key yang di-revoke | `DELETE /keys/:keyID`, lalu kirim ingest | HTTP `401 Unauthorized` |
| `PROJ-N08` | **N** | Delete project bukan miliknya | User 2 `DELETE /api/v1/projects/:user1_proj_id` | HTTP `403 Forbidden` / `404 Not Found` |

---

## 3. Event Ingestion Pipeline & Schemas (`:8080/api/v1/ingest`)

| TC ID | Tipe | Skenario Pengujian | Request / Payload | Expected Output & Assertion |
| :--- | :---: | :--- | :--- | :--- |
| `ING-P01` | **P** | Ingest single event standar | `{"event_id":"e-01","event_name":"page_view","distinct_id":"u-1"}` | HTTP `202 Accepted`, `accepted: 1, rejected: 0` |
| `ING-P02` | **P** | Ingest batch kecil (5 events) | `{"events":[5 valid events]}` | HTTP `202 Accepted`, `accepted: 5` |
| `ING-P03` | **P** | Ingest batch batas maksimum (100 events) | `{"events":[100 valid events]}` | HTTP `202 Accepted`, `accepted: 100` |
| `ING-P04` | **P** | Timestamp eksplisit masa lalu (`occurred_at`) | `{"event_id":"e-04","event_name":"signup","occurred_at":"2026-10-20T00:00:00Z"}` | HTTP `202 Accepted` |
| `ING-P05` | **P** | Nested JSONB properties | `{"event_id":"e-05","event_name":"order","properties":{"cart":{"total":150000,"items":[1,2]}}}` | HTTP `202 Accepted` |
| `ING-P06` | **P** | Multibyte unicode & emoji | `{"event_id":"e-06","event_name":"chat","properties":{"msg":"Mantap! 🚀🔥"}}` | HTTP `202 Accepted` |
| `ING-P07` | **P** | Distinct ID opsional (anonymous event) | `{"event_id":"e-07","event_name":"system_ping"}` (no `distinct_id`) | HTTP `202 Accepted` |
| `ING-P08` | **P** | Event dengan legacy format `tlk_live_*` key | Ingest menggunakan format prefix `tlk_live_` | HTTP `202 Accepted` |
| `ING-P09` | **P** | Large properties payload (< 16KB per property) | JSON properties dengan ukuran 10KB | HTTP `202 Accepted` |
| `ING-P10` | **P** | High-throughput concurrent ingestion (5 parallel workers) | 5 client paralel kirim @ 20 events | Seluruh request HTTP `202 Accepted` tanpa dropped connection |
| `ING-N01` | **N** | Missing Authorization header | `POST /api/v1/ingest` tanpa header Authorization | HTTP `401 Unauthorized` |
| `ING-N02` | **N** | Header auth tanpa Bearer prefix | `Authorization: sp_live_key_without_bearer` | HTTP `401 Unauthorized` |
| `ING-N03` | **N** | Format Bearer key malformed (< 4 parts) | `Authorization: Bearer sp_live_short` | HTTP `401 Unauthorized` |
| `ING-N04` | **N** | Invalid/non-existent API key | `Authorization: Bearer sp_live_invalid_1234567890abcdef` | HTTP `401 Unauthorized` |
| `ING-N05` | **N** | Malformed JSON syntax | Body: `{event_id: unclosed` | HTTP `400 Bad Request` (`INVALID_BODY`) |
| `ING-N06` | **N** | Missing `event_id` | `{"event_name":"click"}` | HTTP `400 Bad Request` (`VALIDATION_ERROR`) |
| `ING-N07` | **N** | Missing `event_name` | `{"event_id":"e-n07"}` | HTTP `400 Bad Request` (`VALIDATION_ERROR`) |
| `ING-N08` | **N** | `event_id` melebihi 64 karakter | `{"event_id":"65+ characters string..."}` | HTTP `400 Bad Request` |
| `ING-N09` | **N** | `distinct_id` melebihi 128 karakter | `{"event_id":"e-n09","event_name":"view","distinct_id":"129+ chars..."}` | HTTP `400 Bad Request` |
| `ING-N10` | **N** | Batch over limit (> 100 items) | `{"events":[101 valid events]}` | HTTP `400 Bad Request` (`BATCH_TOO_LARGE`) |
| `ING-N11` | **N** | Oversized body payload (> 256KB) | Payload string ukuran 300KB | HTTP `400` / `413 Request Entity Too Large` |
| `ING-N12` | **N** | Single event invalid di tengah batch (Atomic failure) | Batch 10 events di mana event ke-5 `event_name: ""` | HTTP `400 Bad Request`, 0 event di-enqueue (Atomic) |

---

## 4. Worker Processing, Idempotency & Stream DLQ

| TC ID | Tipe | Skenario Pengujian | Request / Payload | Expected Assertion |
| :--- | :---: | :--- | :--- | :--- |
| `WRK-P01` | **P** | Background stream consumption ke Postgres | Ingest 10 events. Tunggu 2 detik. Query DB `events` | Row bertambah 10 baris pada project_id |
| `WRK-P02` | **P** | Idempotensi `event_id` duplikat | Kirim 2x event dengan `event_id: "idempotent-1"` | Keduanya `202 Accepted`, row di DB hanya 1 |
| `WRK-P03` | **P** | Out-of-order event timestamps | Kirim event T2 lalu kirim event T1 | Keduanya tersimpan dengan `occurred_at` akurat |
| `WRK-P04` | **P** | Worker batching throughput (50 events) | Ingest batch 50 events | Consumer worker memproses batch sekaligus dalam 1 SQL insert |
| `WRK-P05` | **P** | Replay DLQ batch message | `POST /api/v1/ops/dlq/replay/:id` via Staff session | HTTP `200 OK`, event diproses ulang |
| `WRK-P06` | **P** | Replay all messages in DLQ | `POST /api/v1/ops/dlq/replay-all` via Staff session | HTTP `200 OK`, status antrean di-requeue |
| `WRK-P07` | **P** | Purge specific DLQ message | `DELETE /api/v1/ops/dlq/:id` via Staff session | HTTP `200 OK`, row dihapus dari dead_letters |
| `WRK-P08` | **P** | Purge all messages in DLQ | `DELETE /api/v1/ops/dlq` via Staff session | HTTP `200 OK`, seluruh dead letter dibersihkan |
| `WRK-N01` | **N** | Replay DLQ ID palsu | `POST /api/v1/ops/dlq/replay/00000000-0000-0000-0000-000000000000` | HTTP `404 Not Found` |
| `WRK-N02` | **N** | Purge DLQ ID palsu | `DELETE /api/v1/ops/dlq/00000000-0000-0000-0000-000000000000` | HTTP `404 Not Found` |
| `WRK-N03` | **N** | Non-staff mencoba replay DLQ | `POST /api/v1/ops/dlq/replay/:id` dengan cookie tenant | HTTP `403 Forbidden` |
| `WRK-N04` | **N** | Replay DLQ tanpa cookie autentikasi | `POST /api/v1/ops/dlq/replay/:id` (No auth) | HTTP `401 Unauthorized` |
| `WRK-N05` | **N** | Poison pill message tracking | Event gagal diproses setelah `max_retries` (5x) | Tersimpan di tabel `dead_letter_events` dengan error detail |
| `WRK-N06` | **N** | Consumer crash recovery test | Kill worker process saat pending stream di Redis | Worker restart mampu claim pending messages via XAUTOCLAIM |
| `WRK-N07` | **N** | DB connection pool exhaustion handling | Simulasikan DB pool freeze saat worker consume | Worker menahan ACK di Redis stream hingga DB pulih |
| `WRK-N08` | **N** | List DLQ tanpa authorization | `GET /api/v1/ops/dlq` (No auth) | HTTP `401 Unauthorized` |

---

## 5. Analytics Aggregations, Timeseries & Breakdown (`:8080`)

| TC ID | Tipe | Skenario Pengujian | Request / Payload | Expected Assertion |
| :--- | :---: | :--- | :--- | :--- |
| `ANA-P01` | **P** | Summary date range valid | `GET /analytics/summary?from=<T1>&to=<T2>` | HTTP `200 OK`, `total_events` & `unique_distinct_ids` |
| `ANA-P02` | **P** | Top events ranking | `GET /analytics/top-events?from=<T1>&to=<T2>&limit=10` | HTTP `200 OK`, array sorted descending by count |
| `ANA-P03` | **P** | Volume timeseries hourly | `GET /analytics/volume?from=<T1>&to=<T2>&interval=hour` | HTTP `200 OK`, array buckets timestamp & count |
| `ANA-P04` | **P** | Volume timeseries daily | `GET /analytics/volume?from=<T1>&to=<T2>&interval=day` | HTTP `200 OK`, array buckets harian |
| `ANA-P05` | **P** | Property breakdown string value | `GET /analytics/breakdown?property=plan&from=<T1>&to=<T2>` | HTTP `200 OK`, list properti & frekuensi count |
| `ANA-P06` | **P** | Property breakdown numeric value | `GET /analytics/breakdown?property=amount&from=<T1>&to=<T2>` | HTTP `200 OK`, agregasi nilai angka |
| `ANA-P07` | **P** | Cache hit acceleration | Request analytics summary 2x berturut-turut | Request kedua lebih cepat (< 3ms) via Redis cache |
| `ANA-P08` | **P** | Empty analytics data range | Request range 1 tahun lalu tanpa event | HTTP `200 OK`, `total_events: 0`, `unique_distinct_ids: 0` |
| `ANA-N01` | **N** | Request tanpa parameter `from`/`to` | `GET /analytics/summary` (no params) | HTTP `400 Bad Request` (`INVALID_DATE_RANGE`) |
| `ANA-N02` | **N** | Date range terbalik (`from > to`) | `GET /analytics/summary?from=2026-10-30&to=2026-10-01` | HTTP `400 Bad Request` |
| `ANA-N03` | **N** | Malformed date string | `GET /analytics/summary?from=yesterday&to=tomorrow` | HTTP `400 Bad Request` |
| `ANA-N04` | **N** | Interval volume invalid | `GET /analytics/volume?interval=yearly&from=<T1>&to=<T2>` | HTTP `400 Bad Request` |
| `ANA-N05` | **N** | Property breakdown tanpa query `property` | `GET /analytics/breakdown?from=<T1>&to=<T2>` | HTTP `400 Bad Request` |
| `ANA-N06` | **N** | Akses analitik project lain | User 2 `GET /projects/:user1_id/analytics/summary?...` | HTTP `403 Forbidden` / `404 Not Found` |
| `ANA-N07` | **N** | Top events limit negatif | `GET /analytics/top-events?limit=-5&from=<T1>&to=<T2>` | HTTP `400 Bad Request` |
| `ANA-N08` | **N** | SQL injection attempt di breakdown query | `GET /analytics/breakdown?property=url';DROP+TABLE...` | HTTP `400` / `200` aman via parameter binding |

---

## 6. Conversion Funnel Math & Drop-off Analysis

| TC ID | Tipe | Skenario Pengujian | Request / Payload | Expected Assertion |
| :--- | :---: | :--- | :--- | :--- |
| `FNL-P01` | **P** | 2-step funnel konversi | `GET /analytics/funnel?steps=page_view,signup&from=<T1>&to=<T2>` | HTTP `200 OK`, 2 steps, dropoff rate calculated |
| `FNL-P02` | **P** | 3-step funnel (view -> cart -> checkout) | `GET /analytics/funnel?steps=view,cart,checkout&from=...` | HTTP `200 OK`, conversion rate step 1 to 3 akurat |
| `FNL-P03` | **P** | Funnel dengan 100% conversion | Distinct user melakukan seluruh urutan event | Conversion rate == `100.0%`, dropoff == `0.0%` |
| `FNL-P04` | **P** | Funnel dengan 0% conversion | Distinct user hanya melakukan step 1 | Step 1 count N, Step 2 count 0, dropoff == `100.0%` |
| `FNL-P05` | **P** | Funnel strict order verification | User melakukan step 2 SEBELUM step 1 | User tidak dihitung sebagai konversi di step 2 |
| `FNL-N01` | **N** | Funnel dengan step tunggal (< 2) | `GET /analytics/funnel?steps=view&from=...` | HTTP `400 Bad Request` (Minimal 2 steps required) |
| `FNL-N02` | **N** | Funnel tanpa parameter `steps` | `GET /analytics/funnel?from=...&to=...` | HTTP `400 Bad Request` |
| `FNL-N03` | **N** | Funnel melebihi batas maksimum steps (> 10) | `GET /analytics/funnel?steps=1,2,3,4,5,6,7,8,9,10,11` | HTTP `400 Bad Request` |
| `FNL-N04` | **N** | Funnel dengan duplicate step berturutan | `GET /analytics/funnel?steps=view,view,view` | HTTP `400 Bad Request` / handled deterministik |
| `FNL-N05` | **N** | Akses funnel project orang lain | User 2 request funnel project User 1 | HTTP `403 Forbidden` / `404 Not Found` |

---

## 7. Real-Time Live SSE Streaming & PubSub (`:8080`)

| TC ID | Tipe | Skenario Pengujian | Request / Payload | Expected Assertion |
| :--- | :---: | :--- | :--- | :--- |
| `LIVE-P01` | **P** | Konek live stream SSE | `GET /projects/:id/live`<br>Cookie: `<valid_session>` | HTTP `200 OK`, header `Content-Type: text/event-stream` |
| `LIVE-P02` | **P** | Penerimaan frame event real-time | Stream aktif, kirim event via ingest | Client SSE menerima frame `data: {"event_name":"...", ...}` |
| `LIVE-P03` | **P** | Keepalive heartbeat SSE | Stream idle selama 15 detik | Menerima frame komentar/ping keepalive |
| `LIVE-P04` | **P** | Multiple simultaneous SSE subscribers | 3 client konek ke live stream project yang sama | Ketiga client serentak menerima broadcast event yang sama |
| `LIVE-P05` | **P** | Graceful client disconnect | Client close SSE stream connection | Server mendeteksi disconnect dan free Redis pubsub sub |
| `LIVE-P06` | **P** | Event payload integrity di SSE | Event dengan JSONB nested dikirim | JSON diparse kembali oleh client SSE tanpa karakter terpotong |
| `LIVE-N01` | **N** | Konek SSE tanpa cookie auth | `GET /projects/:id/live` (No cookie) | HTTP `401 Unauthorized` |
| `LIVE-N02` | **N** | Konek SSE ke project orang lain | User 2 request `GET /projects/:user1_id/live` | HTTP `403 Forbidden` / `404 Not Found` |
| `LIVE-N03` | **N** | Konek SSE pada invalid project UUID | `GET /projects/invalid-uuid/live` | HTTP `400 Bad Request` / `404 Not Found` |
| `LIVE-N04` | **N** | Server restart / Redis outage recovery | Redis stream di-restart saat live SSE aktif | Client menerima signal disconnect / auto-reconnect |

---

## 8. Data Export (CSV/JSON) & Audit Event Purge

| TC ID | Tipe | Skenario Pengujian | Request / Payload | Expected Assertion |
| :--- | :---: | :--- | :--- | :--- |
| `EXP-P01` | **P** | Export event format CSV | `GET /projects/:id/export?format=csv&from=<T1>&to=<T2>` | HTTP `200 OK`, `Content-Type: text/csv`, header kolom valid |
| `EXP-P02` | **P** | Export event format JSON | `GET /projects/:id/export?format=json&from=<T1>&to=<T2>` | HTTP `200 OK`, array JSON events |
| `EXP-P03` | **P** | Export dengan batas limit | `GET /projects/:id/export?format=csv&limit=5&from=...` | HTTP `200 OK`, maksimal 5 baris data |
| `EXP-P04` | **P** | Export data dengan filter event_name | `GET /projects/:id/export?event_name=payment&format=csv` | Hanya event `payment` yang di-export |
| `EXP-P05` | **P** | Purge seluruh event project | `POST /projects/:id/purge-events`<br>`{"confirm":true}` | HTTP `200 OK`, tabel events bersih |
| `EXP-P06` | **P** | Ingestion normal setelah purge | Kirim event baru setelah purge | Event baru tersimpan dan analytics dimulai dari 1 |
| `EXP-N01` | **N** | Export tanpa date range | `GET /projects/:id/export?format=csv` | HTTP `400 Bad Request` |
| `EXP-N02` | **N** | Export format tidak didukung | `GET /projects/:id/export?format=xml&from=...` | HTTP `400 Bad Request` |
| `EXP-N03` | **N** | Purge tanpa payload confirmation | `POST /projects/:id/purge-events`<br>`{}` | HTTP `400 Bad Request` |
| `EXP-N04` | **N** | Purge project milik user lain | User 2 `POST /projects/:user1_id/purge-events` | HTTP `403 Forbidden` |
| `EXP-N05` | **N** | Export limit melebihi batas (> 50000) | `GET /projects/:id/export?limit=999999` | HTTP `400 Bad Request` |
| `EXP-N06` | **N** | Export tanpa cookie autentikasi | `GET /projects/:id/export` (No cookie) | HTTP `401 Unauthorized` |

---

## 9. Alerting Rules, Dynamic Thresholds & Webhooks

| TC ID | Tipe | Skenario Pengujian | Request / Payload | Expected Assertion |
| :--- | :---: | :--- | :--- | :--- |
| `ALT-P01` | **P** | Buat alert rule baru | `POST /projects/:id/alerts`<br>`{"name":"Spike","event_name":"error","condition":"spike_gt","threshold_count":50,"window_minutes":5}` | HTTP `201 Created`, alert rule ID |
| `ALT-P02` | **P** | List all alert rules | `GET /projects/:id/alerts` | HTTP `200 OK`, array rules |
| `ALT-P03` | **P** | Update alert threshold | `PUT /projects/:id/alerts/:ruleID`<br>`{"threshold_count":100}` | HTTP `200 OK`, updated threshold |
| `ALT-P04` | **P** | Test alert dispatch webhook | `POST /projects/:id/alerts/:ruleID/test` | HTTP `200 OK`, webhook test payload terkirim |
| `ALT-P05` | **P** | Webhook cooldown period | Trigger alert 2x berturut-turut dalam cooldown window | Alert kedua tidak mengirim duplikat notifikasi |
| `ALT-P06` | **P** | Discord/Slack channel payload structure | Set channel_type "discord" dan test | Format payload webhook sesuai format Embed Discord |
| `ALT-P07` | **P** | Delete alert rule | `DELETE /projects/:id/alerts/:ruleID` | HTTP `200 OK`, rule terhapus |
| `ALT-N01` | **N** | Buat alert threshold negatif | `POST /alerts`<br>`{"name":"Bad","threshold_count":-10}` | HTTP `400 Bad Request` |
| `ALT-N02` | **N** | Buat alert window_minutes < 1 | `POST /alerts`<br>`{"name":"Bad","window_minutes":0}` | HTTP `400 Bad Request` |
| `ALT-N03` | **N** | Webhook URL format invalid | `POST /alerts`<br>`{"webhook_url":"not-a-valid-url"}` | HTTP `400 Bad Request` |
| `ALT-N04` | **N** | Update non-existent rule | `PUT /alerts/00000000-0000-0000-0000-000000000000` | HTTP `404 Not Found` |
| `ALT-N05` | **N** | Delete rule project orang lain | User 2 `DELETE /alerts/:user1_rule_id` | HTTP `403 Forbidden` |
| `ALT-N06` | **N** | Test webhook ke host internal terlarang (SSRF guard) | `POST /alerts`<br>`{"webhook_url":"http://169.254.169.254/latest"}` | HTTP `400 Bad Request` (SSRF blocked) |
| `ALT-N07` | **N** | Buat alert rule tanpa auth | `POST /alerts` (No cookie) | HTTP `401 Unauthorized` |

---

## 10. Billing, Subscriptions, IPN & Quota Enforcer

| TC ID | Tipe | Skenario Pengujian | Request / Payload | Expected Assertion |
| :--- | :---: | :--- | :--- | :--- |
| `BIL-P01` | **P** | Inisiasi checkout paket Pro via Midtrans | `POST /billing/checkout`<br>`{"plan":"growth","provider":"midtrans"}` | HTTP `200 OK`, snap token & redirect URL |
| `BIL-P02` | **P** | Cek kuota pemakaian project default (100k) | `GET /projects/:id/quota` | HTTP `200 OK`, `limit: 100000`, `remaining` |
| `BIL-P03` | **P** | Midtrans settlement webhook IPN | `POST /billing/webhook/midtrans`<br>`{"order_id":"tx-01","transaction_status":"settlement"}` | HTTP `200 OK`, quota naik ke 1,000,000 |
| `BIL-P04` | **P** | Stripe payment_intent webhook | `POST /billing/webhook/stripe`<br>`{"type":"payment_intent.succeeded"}` | HTTP `200 OK`, status pembayaran active |
| `BIL-P05` | **P** | List riwayat transaksi akun | `GET /billing/transactions` | HTTP `200 OK`, array transaksi order |
| `BIL-P06` | **P** | 80% Quota Warning Header | Gunakan 80% dari kuota | Header `X-Quota-Warning: true` saat ingest |
| `BIL-P07` | **P** | Midtrans pending transaction handling | Webhook status "pending" | Subscription status tetap pending |
| `BIL-P08` | **P** | Midtrans expire/cancel transaction | Webhook status "expire" | Order ditandai expired |
| `BIL-N01` | **N** | Checkout paket tidak dikenal | `POST /billing/checkout`<br>`{"plan":"invalid_tier"}` | HTTP `400 Bad Request` |
| `BIL-N02` | **N** | Midtrans signature hash palsu | Webhook dengan SHA-512 signature mismatch | HTTP `400` / `401 Unauthorized` |
| `BIL-N03` | **N** | Ingest saat kuota 100% habis | Simulasikan usage >= limit | HTTP `429 Too Many Requests` (`QUOTA_EXCEEDED`) |
| `BIL-N04` | **N** | Akses transaksi tanpa auth | `GET /billing/transactions` (No cookie) | HTTP `401 Unauthorized` |
| `BIL-N05` | **N** | Webhook tanpa Stripe-Signature | `POST /billing/webhook/stripe` tanpa header | HTTP `400 Bad Request` |
| `BIL-N06` | **N** | Replay webhook yang sudah pernah sukses | Kirim 2x webhook settlement yang sama | HTTP `200 OK` (Idempotent, tidak gandakan quota) |
| `BIL-N07` | **N** | Checkout provider tidak didukung | `POST /billing/checkout`<br>`{"provider":"paypal"}` | HTTP `400 Bad Request` |
| `BIL-N08` | **N** | Intip kuota project milik tenant lain | User 2 request `GET /projects/:user1_id/quota` | HTTP `403 Forbidden` / `404 Not Found` |

---

## 11. Workspace Custom Roles & Granular RBAC (`:3001` & `:8080`)

| TC ID | Tipe | Skenario Pengujian | Request / Payload | Expected Assertion |
| :--- | :---: | :--- | :--- | :--- |
| `RBAC-P01` | **P** | Buat custom role tenant baru | `POST /api/workspace/roles`<br>`{"name":"Auditor","permissions":[{"resource":"analytics","action":"read"},{"resource":"export","action":"create"}]}` | HTTP `201 Created` / `200 OK` |
| `RBAC-P02` | **P** | List workspace custom roles | `GET /api/workspace/roles` | HTTP `200 OK`, role "Auditor" ada di array |
| `RBAC-P03` | **P** | Invite member dengan role Auditor | `POST /api/workspace/invitations`<br>`{"email":"auditor@test.local","role":"Auditor"}` | HTTP `200 OK`, invitation link |
| `RBAC-P04` | **P** | Accept invitation & join workspace | `POST /api/workspace/invitations/:id/accept` | HTTP `200 OK`, member tergabung |
| `RBAC-P05` | **P** | Auditor membaca analitik (diizinkan) | Auditor request `GET /projects/:id/analytics/summary` | HTTP `200 OK` (diizinkan `analytics:read`) |
| `RBAC-P06` | **P** | Auditor export data (diizinkan) | Auditor request `GET /projects/:id/export?format=csv` | HTTP `200 OK` (diizinkan `export:create`) |
| `RBAC-P07` | **P** | Owner update permissions Auditor | `PATCH /api/workspace/roles/:roleId`<br>`{"permissions":[{"resource":"analytics","action":"read"}]}` | HTTP `200 OK` |
| `RBAC-P08` | **P** | Owner remove member dari workspace | `DELETE /api/workspace/members/:memberId` | HTTP `200 OK`, member removed |
| `RBAC-N01` | **N** | Auditor delete project (ditolak) | Auditor request `DELETE /projects/:id` | HTTP `403 Forbidden` (`INSUFFICIENT_PERMISSIONS`) |
| `RBAC-N02` | **N** | Auditor buat API key baru (ditolak) | Auditor request `POST /projects/:id/keys` | HTTP `403 Forbidden` |
| `RBAC-N03` | **N** | Auditor update project settings (ditolak) | Auditor request `PATCH /projects/:id` | HTTP `403 Forbidden` |
| `RBAC-N04` | **N** | Non-owner mencoba buat custom role | Member biasa `POST /api/workspace/roles` | HTTP `403 Forbidden` |
| `RBAC-N05` | **N** | Buat role dengan nama duplikat | `POST /api/workspace/roles`<br>`{"name":"Auditor"}` (lagi) | HTTP `400` / `409 Conflict` |
| `RBAC-N06` | **N** | Hapus system role default | `DELETE /api/workspace/roles/:systemRoleId` | HTTP `400 Bad Request` (Cannot delete system role) |
| `RBAC-N07` | **N** | Cross-tenant member inspection | Tenant A intip anggota workspace Tenant B | HTTP `403 Forbidden` / `404 Not Found` |
| `RBAC-N08` | **N** | Accept expired invitation token | Accept token undangan yang kedaluwarsa (> 7 hari) | HTTP `400 Bad Request` (`INVITATION_EXPIRED`) |

---

## 12. Platform Staff Mission Control (`/ops`)

| TC ID | Tipe | Skenario Pengujian | Request / Payload | Expected Assertion |
| :--- | :---: | :--- | :--- | :--- |
| `OPS-P01` | **P** | Telemetry overview cluster | Staff session `GET /api/v1/ops/overview` | HTTP `200 OK`, DB connections, worker health, lag |
| `OPS-P02` | **P** | List seluruh tenants & status | Staff session `GET /api/v1/ops/tenants` | HTTP `200 OK`, array tenant profiles |
| `OPS-P03` | **P** | Emergency pause tenant project | Staff session `POST /api/v1/ops/projects/:id/status`<br>`{"status":"paused"}` | HTTP `200 OK`, project status == "paused" |
| `OPS-P04` | **P** | Resume paused tenant project | Staff session `POST /api/v1/ops/projects/:id/status`<br>`{"status":"active"}` | HTTP `200 OK`, project status == "active" |
| `OPS-P05` | **P** | Superadmin override tenant quota | Superadmin `PATCH /api/v1/ops/tenants/:id/quota`<br>`{"quota":5000000}` | HTTP `200 OK`, updated quota limit |
| `OPS-P06` | **P** | Audit logs query | Staff session `GET /api/v1/ops/audit-logs?limit=20` | HTTP `200 OK`, array audit logs staff actions |
| `OPS-P07` | **P** | Financial reports & settlements list | Finance staff `GET /api/v1/ops/financials` | HTTP `200 OK`, list transaksi masuk |
| `OPS-P08` | **P** | Grant staff role to user | Superadmin `POST /api/ops/staff/grant`<br>`{"email":"u@test.local","staffRole":"ops"}` | HTTP `200 OK`, user granted ops staff role |
| `OPS-P09` | **P** | Emergency 2FA reset untuk user bermasalah | Superadmin `POST /api/ops/users/:userId/reset-2fa`<br>`{"reason":"Customer ticket #9876 identity verified"}` | HTTP `200 OK`, `two_factor_enabled == false`, audit log tercatat |
| `OPS-P10` | **P** | Impersonate tenant user session | Superadmin `POST /api/ops/impersonate/:userId` | HTTP `200 OK`, token impersonasi diterbitkan, audit log tersimpan |
| `OPS-P11` | **P** | Stop impersonation session | Impersonator `POST /api/ops/impersonate/stop` | HTTP `200 OK`, kembali ke platform session |
| `OPS-N01` | **N** | Regular tenant akses `/ops/overview` | Regular user `GET /api/v1/ops/overview` | HTTP `403 Forbidden` (`Staff privilege required`) |
| `OPS-N02` | **N** | Akses endpoint ops tanpa credentials | `GET /api/v1/ops/overview` (No auth) | HTTP `401 Unauthorized` |
| `OPS-N03` | **N** | Ingest ke project yang di-pause oleh ops | Ingest event ke project berstatus "paused" | HTTP `403 Forbidden` (`PROJECT_PAUSED`) |
| `OPS-N04` | **N** | Staff support mencoba override kuota | Staff `support` panggil `PATCH /ops/tenants/:id/quota` | HTTP `403 Forbidden` (Superadmin only) |
| `OPS-N05` | **N** | Staff ops akses laporan finansial | Staff `ops` panggil `GET /ops/financials` | HTTP `403 Forbidden` (Finance/Superadmin only) |
| `OPS-N06` | **N** | Reconcile transaksi palsu | Finance `POST /api/v1/ops/financials/reconcile/fake-id` | HTTP `404 Not Found` |
| `OPS-N07` | **N** | Non-superadmin panggil staff grant | Staff `ops` panggil `POST /api/ops/staff/grant` | HTTP `403 Forbidden` |
| `OPS-N08` | **N** | Revoke staff role dari non-existent user | Superadmin `POST /api/ops/staff/revoke`<br>`{"userId":"ghost"}` | HTTP `404 Not Found` |
| `OPS-N09` | **N** | Emergency 2FA reset tanpa justification reason | Superadmin `POST /api/ops/users/:userId/reset-2fa`<br>`{}` | HTTP `400 Bad Request` (`reason is mandatory`) |
| `OPS-N10` | **N** | Non-staff mencoba impersonasi tenant | Regular tenant `POST /api/ops/impersonate/:userId` | HTTP `403 Forbidden` |
| `OPS-N11` | **N** | Impersonate user non-existent | Superadmin `POST /api/ops/impersonate/ghost-user` | HTTP `404 Not Found` |

---

## 13. Observability, Tracing Headers & Healthchecks

| TC ID | Tipe | Skenario Pengujian | Request / Payload | Expected Assertion |
| :--- | :---: | :--- | :--- | :--- |
| `OBS-P01` | **P** | Liveness probe check | `GET /healthz` | HTTP `200 OK`, `{"status":"alive"}` |
| `OBS-P02` | **P** | Readiness probe check (Postgres & Redis up) | `GET /readyz` | HTTP `200 OK`, `{"services":{"postgres":"connected","redis":"connected"}}` |
| `OBS-P03` | **P** | Prometheus metrics scraping | `GET /metrics` | HTTP `200 OK`, Prometheus format counters & gauges |
| `OBS-P04` | **P** | W3C Distributed Tracing passthrough | Request dengan header `traceparent: 00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01` | Response menyertakan `traceparent` dengan trace-id yang sama |
| `OBS-P05` | **P** | Auto-generate X-Request-ID | Request tanpa `X-Request-ID` | Response menyertakan header `X-Request-ID` format UUID |
| `OBS-P06` | **P** | Swagger API documentation UI | `GET /swagger/index.html` | HTTP `200 OK`, Swagger OpenAPI rendered |
| `OBS-N01` | **N** | Readiness probe saat DB down | Matikan koneksi DB, panggil `/readyz` | HTTP `503 Service Unavailable`, `postgres: unavailable` |
| `OBS-N02` | **N** | Readiness probe saat Redis down | Matikan koneksi Redis, panggil `/readyz` | HTTP `503 Service Unavailable`, `redis: unavailable` |
| `OBS-N03` | **N** | Swagger akses route non-existent | `GET /swagger/invalid-path` | HTTP `404 Not Found` |
| `OBS-N04` | **N** | Request dengan traceparent malformed | Header `traceparent: invalid_format` | Server generate trace-id baru yang valid tanpa error 500 |

---

## 14. Frontend SvelteKit Routes & UI Auth Guards (`:5173`)

| TC ID | Tipe | Skenario Pengujian | Request / Payload | Expected Assertion |
| :--- | :---: | :--- | :--- | :--- |
| `WEB-P01` | **P** | Landing page umum render | `GET /` | HTTP `200 OK`, Bento design, slogan Kinetiq |
| `WEB-P02` | **P** | Sign-up form render | `GET /signup` | HTTP `200 OK`, formulir registrasi akun |
| `WEB-P03` | **P** | Login form render | `GET /login` | HTTP `200 OK`, formulir masuk |
| `WEB-P04` | **P** | Ops login portal render | `GET /ops/login` | HTTP `200 OK`, portal masuk khusus staff |
| `WEB-P05` | **P** | Forgot password page render | `GET /forgot-password` | HTTP `200 OK`, formulir reset password |
| `WEB-N01` | **N** | Akses `/app` dashboard tanpa login | `GET /app` (No session cookie) | HTTP `302` / `307` Redirect ke `/login` |
| `WEB-N02` | **N** | Akses `/ops` tanpa session staff | `GET /ops` (Regular user session) | HTTP `302` Redirect ke `/app` atau `/ops/login` |
| `WEB-N03` | **N** | Halaman 404 Not Found | `GET /non-existent-page-xyz` | HTTP `404 Not Found`, friendly error shell |

---

## 15. User Retention & Cohort Heatmap Analytics (`GET /api/v1/projects/:projectId/analytics/retention`) - Phase 8

| TC ID | Tipe | Skenario Pengujian | Request / Payload | Expected Assertion |
| :--- | :---: | :--- | :--- | :--- |
| `RET-P01` | **P** | Query retention default (`first_event=signup`, `return_event=app_opened`, `granularity=day`) | `GET /api/v1/projects/:id/analytics/retention?from=...&to=...` | HTTP `200 OK`, `cohorts` array dengan `cohort_date`, `total_users`, `periods` (percentage `0.0` - `100.0`) |
| `RET-P02` | **P** | Query retention granularity `week` | `GET /api/v1/projects/:id/analytics/retention?granularity=week&from=...&to=...` | HTTP `200 OK`, `granularity: "week"`, cohort dates group weekly |
| `RET-P03` | **P** | Custom first and return event retention | `GET /api/v1/projects/:id/analytics/retention?first_event=custom_a&return_event=custom_b&from=...&to=...` | HTTP `200 OK`, `first_event: "custom_a"`, `return_event: "custom_b"` |
| `RET-P04` | **P** | Verifikasi Redis caching retention query | Panggil retention endpoint 2x berurutan dengan query identik | HTTP `200 OK`, response kedua dilayani dari Redis cache dengan hasil deterministik |
| `RET-P05` | **P** | Rentang waktu tanpa aktivitas retention | `GET /api/v1/projects/:id/analytics/retention?from=2020-01-01T00:00:00Z&to=2020-01-02T00:00:00Z` | HTTP `200 OK`, `cohorts: []` |
| `RET-N01` | **N** | Akses retention tanpa auth session | `GET /api/v1/projects/:id/analytics/retention` (No auth) | HTTP `401 Unauthorized`, `UNAUTHORIZED` |
| `RET-N02` | **N** | Akses retention dengan Project ID bukan milik user | `GET /api/v1/projects/:foreignId/analytics/retention` (User B token) | HTTP `403 Forbidden` / `404 Not Found`, `FORBIDDEN` |
| `RET-N03` | **N** | Format date range `from` / `to` malformed | `GET /api/v1/projects/:id/analytics/retention?from=invalid-date` | HTTP `400 Bad Request`, `INVALID_REQUEST` |
| `RET-N04` | **N** | Format UUID project malformed | `GET /api/v1/projects/not-a-uuid/analytics/retention` | HTTP `400 Bad Request`, `INVALID_REQUEST` |

---

## 16. Custom Dashboard Insights & Widget Builder (`/api/v1/projects/:projectId/insights`) - Phase 9

| TC ID | Tipe | Skenario Pengujian | Request / Payload | Expected Assertion |
| :--- | :---: | :--- | :--- | :--- |
| `INS-P01` | **P** | Create custom insight widget valid | `POST /api/v1/projects/:id/insights` payload: `title`, `chart_type: "metric"`, `event_name: "checkout_completed"`, `aggregation: "count"` | HTTP `201 Created`, data objek insight dengan `id`, `project_id`, `computed_value` |
| `INS-P02` | **P** | List project insights & verify computed value | `GET /api/v1/projects/:id/insights` | HTTP `200 OK`, list array insight items dengan `computed_value` akurat |
| `INS-P03` | **P** | Update existing insight widget | `PUT /api/v1/projects/:id/insights/:insightId` payload: `title: "Updated Title"` | HTTP `200 OK`, field `title` terupdate dan timestamp `updated_at` bertambah |
| `INS-P04` | **P** | Delete insight widget | `DELETE /api/v1/projects/:id/insights/:insightId` | HTTP `200 OK`, `{"message":"Insight deleted successfully"}` |
| `INS-P05` | **P** | Create insight dengan aggregation `unique_users` & `sum_property` | `POST /api/v1/projects/:id/insights` `aggregation: "sum_property"`, `property_key: "revenue"` | HTTP `201 Created`, kalkulasi aggregasi property numerik berjalan akurat |
| `INS-N01` | **N** | Create insight tanpa autentikasi | `POST /api/v1/projects/:id/insights` (No session) | HTTP `401 Unauthorized`, `UNAUTHORIZED` |
| `INS-N02` | **N** | Create insight dengan project ID milik user lain | `POST /api/v1/projects/:foreignId/insights` (User B token) | HTTP `404 Not Found` (Data isolation) |
| `INS-N03` | **N** | Create insight judul kosong | `POST /api/v1/projects/:id/insights` payload: `title: ""` | HTTP `400 Bad Request`, `VALIDATION_ERROR` |
| `INS-N04` | **N** | Create insight chart_type invalid | `POST /api/v1/projects/:id/insights` payload: `chart_type: "pie_3d"` | HTTP `400 Bad Request`, `VALIDATION_ERROR` (oneof=metric bar line donut) |
| `INS-N05` | **N** | Create insight aggregation invalid | `POST /api/v1/projects/:id/insights` payload: `aggregation: "average"` | HTTP `400 Bad Request`, `VALIDATION_ERROR` (oneof=count unique_users sum_property) |
| `INS-N06` | **N** | Update / Delete insight dengan UUID non-existent | `PUT /api/v1/projects/:id/insights/00000000-0000-0000-0000-000000000000` | HTTP `500` / `404 Not Found`, handling deterministik |

---

## 17. Automated Intelligence Weekly Digest & Anomaly Detector (`/api/v1/projects/:projectId/intelligence/...`) - Phase 10

| TC ID | Tipe | Skenario Pengujian | Request / Payload | Expected Assertion |
| :--- | :---: | :--- | :--- | :--- |
| `INT-P01` | **P** | Query weekly performance digest valid | `GET /api/v1/projects/:id/intelligence/digest` | HTTP `200 OK`, `WeeklyDigestReport` dengan `total_events`, `unique_users`, `top_events`, `conversion_rate` |
| `INT-P02` | **P** | Check traffic anomaly untuk event valid | `GET /api/v1/projects/:id/intelligence/anomaly?event_name=checkout` | HTTP `200 OK`, `AnomalyResult` dengan `current_hourly`, `baseline_hourly`, `drop_percentage`, `is_anomaly` (boolean) |
| `INT-P03` | **P** | Trigger manual batch digest dispatch ke outbox | `POST /api/v1/ops/intelligence/dispatch-digests` (staff ops) | HTTP `200 OK`, `dispatched_count >= 0`, outbox rows inserted |
| `INT-N01` | **N** | Akses weekly digest tanpa auth session | `GET /api/v1/projects/:id/intelligence/digest` (No session) | HTTP `401 Unauthorized`, `UNAUTHORIZED` |
| `INT-N02` | **N** | Akses weekly digest untuk project orang lain | `GET /api/v1/projects/:foreignId/intelligence/digest` (User B token) | HTTP `404 Not Found` (Isolation) |
| `INT-N03` | **N** | Check anomaly tanpa parameter `event_name` | `GET /api/v1/projects/:id/intelligence/anomaly` | HTTP `400 Bad Request`, `MISSING_EVENT_NAME` |
| `INT-N04` | **N** | Check anomaly dengan format project ID invalid | `GET /api/v1/projects/not-a-uuid/intelligence/anomaly?event_name=test` | HTTP `400 Bad Request`, `INVALID_PROJECT_ID` |

---

## 18. Transactional Mailer Engine & Outbox Reliability Dispatcher (`/internal/mailer`) - Phase 14

| TC ID | Tipe | Skenario Pengujian | Target Komponen / Trigger | Expected Assertion |
| :--- | :---: | :--- | :--- | :--- |
| `MAIL-P01` | **P** | Dispatch email outbox pending secara sukses | `Dispatcher.DispatchBatch(ctx, 10)` dengan `status = 'pending'` | Item terkirim via provider, status berubah menjadi `'sent'`, `processed_at` tercatat |
| `MAIL-P02` | **P** | Retry exponential backoff saat provider transient failure | Simulasi error SMTP/HTTP pada pengiriman pertama | `attempts` naik (+1), `status = 'pending'`, `next_retry_at` dijadwalkan dengan exponential delay |
| `MAIL-P03` | **P** | Dead-lettering / failed terminal saat max attempts tercapai | Pengiriman gagal berulang kali hingga `attempts >= max_attempts` | `status = 'failed'`, `last_error` tercatat, tidak lagi diambil oleh poller normal |
| `MAIL-P04` | **P** | Retention cleaner membersihkan outbox terkirim yang expired | `Cleaner.PurgeOldSentEmails(ctx, 30 days)` | Baris email dengan `status = 'sent'` lebih lama dari retensi berhasil dihapus |
| `MAIL-P05` | **P** | Manual trigger force retry via ops portal | `POST /api/v1/ops/mailer/retry-failed` (Staff Session) | HTTP `200 OK`, `retried_count >= 0`, status kembali menjadi `'pending'` |
| `MAIL-N01` | **N** | Dispatch outbox kosong atau tidak ada email pending | `Dispatcher.DispatchBatch(ctx, 10)` saat outbox kosong | `dispatched: 0`, tidak ada log error atau lock exception |
| `MAIL-N02` | **N** | Manual force retry tanpa session staff | `POST /api/v1/ops/mailer/retry-failed` (Regular User Session) | HTTP `403 Forbidden`, `Kinetiq platform staff access required` |
| `MAIL-N03` | **N** | Dispatcher menangani malformed recipient email | Outbox row dengan invalid email format | Gagal kirim tertangani gracefully tanpa membuat dispatcher thread panik |

---

## 19. Workspace Audit Trail & Activity Logs (`/api/v1/workspaces/:workspaceId/audit-logs`) - Phase 18

| TC ID | Tipe | Skenario Pengujian | Request / Payload | Expected Assertion |
| :--- | :---: | :--- | :--- | :--- |
| `AUD-P01` | **P** | List audit logs workspace milik owner | `GET /api/v1/workspaces/:wsId/audit-logs` (Owner session) | HTTP `200 OK`, daftar event terurut `created_at DESC`, pagination valid |
| `AUD-P02` | **P** | Filter audit logs berdasarkan `action` | `GET .../audit-logs?action=project.created` | HTTP `200 OK`, hanya event dengan action terkait |
| `AUD-P03` | **P** | Filter audit logs berdasarkan `actor` | `GET .../audit-logs?actor=<userId>` | HTTP `200 OK`, hanya event dari aktor tersebut |
| `AUD-P04` | **P** | Audit log auto-recorded saat project dibuat | `POST /api/v1/projects` lalu `GET .../audit-logs` | Event `project.created` muncul dengan metadata target |
| `AUD-P05` | **P** | Audit log mencatat perubahan membership | Tambah/hapus member workspace | Event `workspace.member_added` / `member_removed` tercatat |
| `AUD-N01` | **N** | List audit logs tanpa autentikasi | `GET /api/v1/workspaces/:wsId/audit-logs` (No session) | HTTP `401 Unauthorized`, `UNAUTHORIZED` |
| `AUD-N02` | **N** | Akses audit logs workspace milik user lain | `GET /api/v1/workspaces/:foreignWsId/audit-logs` (User B) | HTTP `404 Not Found` / `403 Forbidden` (Isolation) |
| `AUD-N03` | **N** | Filter dengan action tidak valid | `GET .../audit-logs?action=foo.bar` | HTTP `400 Bad Request`, `VALIDATION_ERROR` |
| `AUD-N04` | **N** | Pagination param out of range | `GET .../audit-logs?page=0&limit=10000` | HTTP `400 Bad Request`, `VALIDATION_ERROR` |
| `AUD-N05` | **N** | Non-member viewer (read-only role) tidak bisa lihat audit log sensitif | `GET .../audit-logs` (Viewer role) | HTTP `403 Forbidden`, `FORBIDDEN` |

---

## 20. Automated Cloud Storage Sync (S3/R2/GCS) (`/api/v1/projects/:projectId/storage/sync`) - Phase 17

| TC ID | Tipe | Skenario Pengujian | Request / Payload | Expected Assertion |
| :--- | :---: | :--- | :--- | :--- |
| `SYNC-P01` | **P** | Konfigurasi storage sync valid (S3/R2/GCS) | `PUT /api/v1/projects/:id/storage/sync` dengan kredensial valid & bucket/path benar | HTTP `200 OK`, konfigurasi tersimpan, `enabled: true`/`configured: true` |
| `SYNC-P02` | **P** | Trigger manual sync export sukses | `POST /api/v1/projects/:id/storage/sync/trigger` | HTTP `202 Accepted` / `200 OK`, `job_id` tercatat, status `queued/running` |
| `SYNC-P03` | **P** | Sync berhasil upload artifact ke object storage | Trigger sync dengan dataset valid | File ter-upload, checksum/object key tercatat, status `completed`, `last_synced_at` ter-update |
| `SYNC-P04` | **P** | List history sync job | `GET /api/v1/projects/:id/storage/sync/jobs` | HTTP `200 OK`, daftar job terurut `created_at DESC`, ada `status`, `duration_ms` |
| `SYNC-P05` | **P** | Rotasi/disable sync tanpa hapus history | `PUT /api/v1/projects/:id/storage/sync` `{"enabled": false}` | HTTP `200 OK`, sync dinonaktifkan, history tetap ada |
| `SYNC-N01` | **N** | Konfigurasi tanpa autentikasi | `PUT /api/v1/projects/:id/storage/sync` (no session) | HTTP `401 Unauthorized`, `UNAUTHORIZED` |
| `SYNC-N02` | **N** | Konfigurasi untuk project milik user lain | `PUT /api/v1/projects/:foreignId/storage/sync` (User B) | HTTP `404 Not Found` (Data isolation) |
| `SYNC-N03` | **N** | Kredensial storage invalid | `PUT .../storage/sync` dengan `access_key/secret` salah | HTTP `400 Bad Request` / `422 Unprocessable Entity`, `STORAGE_AUTH_FAILED` |
| `SYNC-N04` | **N** | Bucket tidak ditemukan / tidak diizinkan | Konfigurasi bucket non-existent / cross-account tanpa izin | HTTP `400 Bad Request`, `BUCKET_NOT_ACCESSIBLE` |
| `SYNC-N05` | **N** | Trigger sync saat belum dikonfigurasi/disabled | `POST .../storage/sync/trigger` saat `enabled=false` | HTTP `409 Conflict`, `SYNC_NOT_ENABLED` |

---

## 20. Automated Cloud Storage Sync (S3/R2/GCS) (`/api/v1/projects/:projectId/storage/sync`) - Phase 17

| TC ID | Tipe | Skenario Pengujian | Request / Payload | Expected Assertion |
| :--- | :---: | :--- | :--- | :--- |
| `SYNC-P01` | **P** | Konfigurasi storage sync valid (S3/R2/GCS) | `PUT /api/v1/projects/:id/storage/sync` dengan kredensial valid & bucket/path benar | HTTP `200 OK`, konfigurasi tersimpan, `enabled: true`/`configured: true` |
| `SYNC-P02` | **P** | Trigger manual sync export sukses | `POST /api/v1/projects/:id/storage/sync/trigger` | HTTP `202 Accepted` / `200 OK`, `job_id` tercatat, status `queued/running` |
| `SYNC-P03` | **P** | Sync berhasil upload artifact ke object storage | Trigger sync dengan dataset valid | File ter-upload, checksum/object key tercatat, status `completed`, `last_synced_at` ter-update |
| `SYNC-P04` | **P** | List history sync job | `GET /api/v1/projects/:id/storage/sync/jobs` | HTTP `200 OK`, daftar job terurut `created_at DESC`, ada `status`, `duration_ms` |
| `SYNC-P05` | **P** | Rotasi/disable sync tanpa hapus history | `PUT /api/v1/projects/:id/storage/sync` `{"enabled": false}` | HTTP `200 OK`, sync dinonaktifkan, history tetap ada |
| `SYNC-N01` | **N** | Konfigurasi tanpa autentikasi | `PUT /api/v1/projects/:id/storage/sync` (no session) | HTTP `401 Unauthorized`, `UNAUTHORIZED` |
| `SYNC-N02` | **N** | Konfigurasi untuk project milik user lain | `PUT /api/v1/projects/:foreignId/storage/sync` (User B) | HTTP `404 Not Found` (Data isolation) |
| `SYNC-N03` | **N** | Kredensial storage invalid | `PUT .../storage/sync` dengan `access_key/secret` salah | HTTP `400 Bad Request` / `422 Unprocessable Entity`, `STORAGE_AUTH_FAILED` |
| `SYNC-N04` | **N** | Bucket tidak ditemukan / tidak diizinkan | Konfigurasi bucket non-existent / cross-account tanpa izin | HTTP `400 Bad Request`, `BUCKET_NOT_ACCESSIBLE` |
| `SYNC-N05` | **N** | Trigger sync saat belum dikonfigurasi/disabled | `POST .../storage/sync/trigger` saat `enabled=false` | HTTP `409 Conflict`, `SYNC_NOT_ENABLED` |

---

## 19. Workspace Audit Trail & Activity Logs (`/api/v1/workspaces/:workspaceId/audit-logs`) - Phase 18

| TC ID | Tipe | Skenario Pengujian | Request / Payload | Expected Assertion |
| :--- | :---: | :--- | :--- | :--- |
| `AUD-P01` | **P** | List audit logs workspace milik owner | `GET /api/v1/workspaces/:wsId/audit-logs` (Owner session) | HTTP `200 OK`, daftar event terurut `created_at DESC`, pagination valid |
| `AUD-P02` | **P** | Filter audit logs berdasarkan `action` | `GET .../audit-logs?action=project.created` | HTTP `200 OK`, hanya event dengan action terkait |
| `AUD-P03` | **P** | Filter audit logs berdasarkan `actor` | `GET .../audit-logs?actor=<userId>` | HTTP `200 OK`, hanya event dari aktor tersebut |
| `AUD-P04` | **P** | Audit log auto-recorded saat project dibuat | `POST /api/v1/projects` lalu `GET .../audit-logs` | Event `project.created` muncul dengan metadata target |
| `AUD-P05` | **P** | Audit log mencatat perubahan membership | Tambah/hapus member workspace | Event `workspace.member_added` / `member_removed` tercatat |
| `AUD-N01` | **N** | List audit logs tanpa autentikasi | `GET /api/v1/workspaces/:wsId/audit-logs` (No session) | HTTP `401 Unauthorized`, `UNAUTHORIZED` |
| `AUD-N02` | **N** | Akses audit logs workspace milik user lain | `GET /api/v1/workspaces/:foreignWsId/audit-logs` (User B) | HTTP `404 Not Found` / `403 Forbidden` (Isolation) |
| `AUD-N03` | **N** | Filter dengan action tidak valid | `GET .../audit-logs?action=foo.bar` | HTTP `400 Bad Request`, `VALIDATION_ERROR` |
| `AUD-N04` | **N** | Pagination param out of range | `GET .../audit-logs?page=0&limit=10000` | HTTP `400 Bad Request`, `VALIDATION_ERROR` |
| `AUD-N05` | **N** | Non-member viewer (read-only role) tidak bisa lihat audit log sensitif | `GET .../audit-logs` (Viewer role) | HTTP `403 Forbidden`, `FORBIDDEN` |




