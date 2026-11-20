# Technical Specification: Fase 14 — Transactional Mailer Engine & Outbox Reliability Dispatcher

## 1. Executive Summary & Objective

Saat ini, sistem Kinetiq menyimpan email verifikasi, reset password, undangan organisasi, dan laporan weekly intelligence digest ke dalam tabel PostgreSQL `auth_email_outbox` dengan status `stored` (Transactional Outbox Pattern). Namun, saat ini outbox tersebut bertindak sebagai antrean pasif (hanya disimpan di DB tanpa dispatcher asinkron aktif ke SMTP/Resend).

**Tujuan Fase 14**:
1. **Asynchronous Outbox Dispatcher Worker**:
   - Membangun background dispatcher (bisa berbasis Goroutine worker di `apps/api/cmd/worker` atau dedicated runner) yang secara periodik menarik email berstatus `stored` dari `auth_email_outbox`.
   - Mengirimkan email tersebut secara nyata melalui SMTP standar atau penyedia API email transaksional (seperti Resend / Postmark / SendGrid).
   - Menerapkan mekanisme retry eksponensial (*Exponential Backoff with Jitter*) untuk kegagalan jaringan sementara, dengan batas maksimum percobaan (misal 5 kali) sebelum ditandai `failed`.
2. **Outbox Housekeeping & Data Retention Purge**:
   - Membersihkan email usang yang telah sukses terkirim (`delivery_status = 'sent'`) setelah melewati retensi 30 hari.
   - Menyediakan endpoint health/observability metrik outbox queue depth bagi platform ops portal (`/ops`).

---

## 2. Analisis Arsitektur & Perubahan Teknis (To-Be Architecture)

### Komponen 1: Database Schema Migration (`migrations/app/`)
- Tambahkan kolom pelacakan pengiriman pada tabel `auth_email_outbox`:
  ```sql
  ALTER TABLE auth_email_outbox
  ADD COLUMN IF NOT EXISTS retry_count INT NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS max_retries INT NOT NULL DEFAULT 5,
  ADD COLUMN IF NOT EXISTS next_retry_at TIMESTAMPTZ DEFAULT NOW(),
  ADD COLUMN IF NOT EXISTS sent_at TIMESTAMPTZ DEFAULT NULL;

  CREATE INDEX IF NOT EXISTS idx_auth_email_outbox_dispatch 
  ON auth_email_outbox (delivery_status, next_retry_at) 
  WHERE delivery_status IN ('stored', 'retrying');
  ```

---

### Komponen 2: Backend Mailer & Dispatcher Worker (`apps/api/internal/mailer`)
- **Package Baru**: `apps/api/internal/mailer/`
  1. `sender.go`: Interface `EmailSender` yang mendukung mode `SMTP` dan `Console/Mock` (untuk pengujian dev/CI).
  2. `dispatcher.go`:
     - Menjalankan loop ticker (misal setiap 5-10 detik).
     - Menjalankan query dengan locking aman (*row-level locking* untuk mencegah *duplicate delivery* jika multi-instance):
       ```sql
       SELECT id, type, recipient, subject, url, retry_count
       FROM auth_email_outbox
       WHERE delivery_status IN ('stored', 'retrying')
         AND next_retry_at <= NOW()
       ORDER BY created_at ASC
       LIMIT 50
       FOR UPDATE SKIP LOCKED;
       ```
     - Jika pengiriman sukses:
       ```sql
       UPDATE auth_email_outbox
       SET delivery_status = 'sent', sent_at = NOW(), error_message = NULL
       WHERE id = $1;
       ```
     - Jika pengiriman gagal:
       - Naikkan `retry_count = retry_count + 1`.
       - Hitung `next_retry_at = NOW() + (2 ^ retry_count * 30 seconds)`.
       - Jika `retry_count >= max_retries`, set `delivery_status = 'failed'`.
  3. `cleaner.go`:
     - Cron harian untuk menghapus email yang sudah `sent` lebih dari 30 hari:
       ```sql
       DELETE FROM auth_email_outbox
       WHERE delivery_status = 'sent' AND sent_at < NOW() - INTERVAL '30 days';
       ```

---

### Komponen 3: Platform Operations Visibility (`/ops`)
- Integrasi ke endpoint ops backend: `GET /api/v1/ops/mailer/metrics`.
- Mengembalikan ringkasan status outbox:
  - Total `stored` (pending), `retrying`, `sent` (24 jam terakhir), dan `failed`.
  - Kemampuan bagi staf platform untuk menekan tombol **"Retry Failed Email"** pada portal `/ops`.

---

## 3. Acceptance Criteria & Quality Gates

### Backend (`apps/api`):
- [ ] File migrasi database `000017_enhance_auth_email_outbox_dispatcher.up.sql` dan `.down.sql` dibuat dengan benar.
- [ ] Unit test `TestMailerDispatcher_Success` memverifikasi email berstatus `stored` berhasil dikirim dan diubah menjadi `sent` beserta `sent_at`.
- [ ] Unit test `TestMailerDispatcher_ExponentialRetry` memverifikasi perhitungan interval `next_retry_at` dan transisi ke `failed` saat retries habis.
- [ ] Concurrency seam test: `FOR UPDATE SKIP LOCKED` menjamin tidak ada duplikasi email saat dijalankan oleh beberapa worker paralel.
- [ ] Unit test `TestMailerRetention_Purge` memverifikasi email lama terhapus dengan benar.
- [ ] Seluruh unit test Golang lulus: `go test ./internal/mailer/...`.

### Frontend & Ops (`apps/web`):
- [ ] Endpoint metrik mailer outbox dapat diakses dengan benar oleh staf ops di `/ops`.
- [ ] Type check dan validasi build lulus: `bun run check && bun run build`.
