## ✅ Fase 4: Cloud Monetization — Payment Gateway (Midtrans/Stripe) & Quota Enforcement *(100% SELESAI)*



- [x] **1. UI Pemilihan Plan & Billing Provider (`midtrans` IDR / `stripe` USD)** di `/app/settings` + 1-Click Upgrade Checkout & Invoices Table.
- [x] **2. Backend Polymorphic Payment Engine (`apps/api/internal/billing`)**:
  - Checkout session creator untuk Midtrans Snap (QRIS/VA) & Stripe Checkout (USD Card).
  - Signed webhook handlers: verifikasi SHA-512 signature Midtrans & HMAC Stripe-Signature, auto-upgrade plan dan kuota event bulanan saat status pembayaran `settled`/`paid`.
  - Database schema & migration: tabel `payment_transactions`.
- [x] **3. Real-Time Monthly Event Quota Enforcement (`apps/api/internal/ingestion`)**:
  - Redis sliding-window event usage tracking `quota:usage:<projectID>:<YYYY-MM>`.
  - HTTP rate limit headers: `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset`.
  - HTTP `429 Too Many Requests` (`code: "QUOTA_EXCEEDED"`) dengan header `Retry-After` saat kuota 100% habis.
  - Warning header `Warning: 299 - "Monthly event quota usage exceeded 80%"` serta banner peringatan kuota interaktif di dashboard overview.

---

