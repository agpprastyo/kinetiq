---
title: Plugin & Webhook Extensibility Framework
description: Pengiriman outbound webhook yang andal dengan tanda tangan HMAC SHA-256, proteksi SSRF, retry exponential backoff, dan circuit breaker.
---

**Plugin & Webhook Extensibility Framework** (Fase 26) menyediakan fondasi pengiriman event keluar (*outbound webhooks*) secara andal dan aman ke layanan pihak ketiga (Slack, Discord, PagerDuty, maupun endpoint kustom) tanpa membebani jalur ingestion utama.

---

## Arsitektur & Komponen Inti

Seluruh mekanisme pengiriman dan keamanan webhook berada di paket Go `apps/api/internal/webhook`:

### 1. Reliable Webhook Dispatcher (`delivery.go`)
`webhook.Dispatcher` mengelola pengiriman HTTP POST asinkron dengan konfigurasi default (`DefaultConfig()`):

| Parameter | Default | Keterangan |
| :--- | :--- | :--- |
| `Timeout` | `5s` | Batas waktu permintaan HTTP per percobaan |
| `MaxRetries` | `5` | Jumlah maksimum percobaan ulang untuk status non-2xx / error jaringan |
| `InitialBackoff` | `5s` | Jeda awal exponential backoff (`ComputeBackoff`) |
| `MaxBackoff` | `30m` | Batas maksimum jeda antar percobaan |

### 2. Circuit Breaker (`delivery.go`)
`webhook.CircuitBreaker` melindungi worker dari endpoint target yang mati berkepanjangan menggunakan 3 state atomik:
- **`StateClosed`**: Pengiriman berjalan normal; kegagalan berturut-turut dihitung.
- **`StateOpen`**: Terpicu saat kegagalan mencapai `failThreshold`; sirkuit terbuka selama **5 menit** untuk menghentikan lalu lintas ke target bermasalah.
- **`StateHalfOpen`**: Setelah jendela 5 menit berakhir, percobaan uji coba diizinkan; kembali ke `StateClosed` setelah mencapai `successThreshold` sukses.

---

## Verifikasi Tanda Tangan HMAC SHA-256 (`hmac.go`)

Setiap permintaan webhook keluar ditandatangani dengan HMAC SHA-256 dan menyertakan dua header:

- `X-Kinetiq-Signature`: `sha256=<hex_digest>`
- `X-Kinetiq-Timestamp`: Unix timestamp (detik)

Format string yang ditandatangani adalah `<timestamp>.<raw_json_payload>`. Gunakan helper `VerifySignature(secret, payload, signature, timestamp, maxAge)` (atau padanannya di sisi penerima) untuk memverifikasi integritas payload sekaligus mencegah *replay attack* menggunakan `hmac.Equal` (constant-time comparison).

---

## Proteksi SSRF Ketat (`ssrf.go`)

Sebelum koneksi keluar dibuat, `IsSafeTargetURL(rawURL)` melakukan resolusi DNS (`net.LookupIP`) dan menolak setiap target yang mengarah ke rentang IP sensitif:

- **Loopback**: `127.0.0.0/8`, `::1/128`
- **Jaringan Privat (RFC 1918 & IPv6 ULA)**: `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, `fc00::/7`
- **Link-Local & Cloud Metadata**: `169.254.0.0/16`, `169.254.169.254`, `fe80::/10`

---

## Skema Database (`000021_create_project_webhooks`)

Migrasi `migrations/app/000021_create_project_webhooks.up.sql` menyediakan dua tabel inti:

1. **`project_webhooks`**: Menyimpan konfigurasi endpoint webhook per proyek (`target_url`, `secret_key_enc`, `event_filter` JSONB dengan default `{"all": true}`, `is_active`, `status` `healthy|degraded|suspended`, dan `failure_count`).
2. **`webhook_deliveries`**: Mencatat riwayat pengiriman per event (`event_id`, `event_name`, `status_code`, `response_time_ms`, `error_message`, `attempt`, `created_at`) dengan indeks `(webhook_id, created_at DESC)`.
