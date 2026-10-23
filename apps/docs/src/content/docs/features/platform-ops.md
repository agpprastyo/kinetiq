---
title: Platform Operations & Support (/ops)
description: Portal operasional terisolasi untuk staf internal, live impersonation, dan emergency 2FA recovery.
---

Sejak commit isolasi platform dan penyelesaian Fase 6 & 7, seluruh operasi staf internal dipindahkan ke portal mandiri **/ops**.

---

## 1. Arsitektur Portal /ops

Portal `/ops` dirancang khusus untuk staf teknis dan support Tilik dengan otorisasi khusus (`role = 'superadmin'` atau `isPlatformStaff = true`):
- **Isolasi Penuh**: Endpoint dan rute UI terpisah 100% dari ruang kerja tenant biasa (`/app/*`).
- **Zero Cross-Tenant Leakage**: Menjamin pengguna biasa di satu workspace tidak dapat melihat outbox email atau data user tenant lain (mematuhi remediate Issue #45).

---

## 2. Fitur Dukungan & Pemulihan (Fase 7)

### A. Live Session Impersonation
Staf platform dapat melakukan delegasi sesi (*impersonate*) ke akun pengguna tenant untuk mereproduksi bug UI/UX:
- Setiap sesi impersonation mencatat jejak audit permanen (`audit_logs`) mencakup identitas staf yang meminta, waktu mulai, dan waktu selesai.
- Banner merah menyala akan muncul di atas layar untuk menandakan sesi sedang berada di bawah delegasi staf.

### B. Emergency 2FA Recovery
Jika pengguna kehilangan kunci authenticator TOTP, staf internal dapat memicu reset 2FA darurat dengan syarat **wajib mengisi alasan justifikasi tertulis** untuk audit kepatuhan ISO/SOC2.
