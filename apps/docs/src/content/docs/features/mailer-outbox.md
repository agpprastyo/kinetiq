---
title: Transactional Mailer & Outbox Dispatcher
description: Arsitektur pengiriman email transaksional yang andal menggunakan Transactional Outbox Pattern dengan exponential backoff dan pemantauan Ops.
---

**Transactional Mailer Engine** (Fase 14) menjamin pengiriman email sistem — seperti tautan verifikasi akun, undangan workspace, reset kata sandi, dan digest mingguan — tetap andal meskipun penyedia SMTP/email eksternal mengalami gangguan sementara.

---

## Arsitektur Outbox Pattern

Alih-alih mengirim email secara sinkron di dalam request HTTP, layanan autentikasi dan API menulis catatan email ke tabel database `auth_email_outbox` dengan status awal `pending`.

1. **Outbox Dispatcher (`apps/api/internal/mailer/dispatcher.go`)**: Background worker yang secara berkala menarik antrean email berstatus `pending` atau siap dicoba ulang (`next_retry_at <= NOW()`).
2. **Exponential Backoff & Retry**: Jika pengiriman gagal, `retry_count` bertambah dan `next_retry_at` dijadwalkan mundur secara eksponensial hingga batas `max_retries`. Jika melebihi batas, status berubah menjadi `failed` dengan `error_message` tersimpan.
3. **Outbox Cleaner (`apps/api/internal/mailer/cleaner.go`)**: Background cleaner yang memangkas entri email lama yang sudah terkirim (`sent`) sesuai kebijakan retensi agar ukuran tabel tetap ramping.

---

## Antarmuka `EmailSender`

Pengiriman email diabstraksikan melalui interface `EmailSender` (`apps/api/internal/mailer/sender.go`):

- **`ConsoleSender`**: Implementasi default untuk lingkungan pengembangan/self-hosted yang mencetak payload email (`id`, `recipient`, `subject`, `type`, `url`) melalui `slog` terstruktur tanpa memanggil layanan pihak ketiga.
- **`MockSender`**: Digunakan pada unit & component test untuk memverifikasi alur retry dan pengiriman tanpa efek samping jaringan.

---

## Pemantauan Metrik di Ops Portal

Untuk menjaga isolasi multi-tenant (remediasi Issue #45), seluruh metrik dan inspeksi outbox hanya dapat diakses oleh staf platform melalui endpoint internal:

```http
GET /api/v1/ops/mailer/metrics
```

- **Otorisasi**: Memerlukan sesi staf platform dengan peran `ops` atau `support` (`RequirePlatformStaff("ops", "support")`).
- **Response**: Mengembalikan ringkasan jumlah email berdasarkan `delivery_status` (`pending`, `sent`, `failed`) untuk kebutuhan pemantauan operasional di `/ops`.
