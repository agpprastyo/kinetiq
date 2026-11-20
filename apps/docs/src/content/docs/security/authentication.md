---
title: Autentikasi & Session (Better-Auth)
description: Arsitektur autentikasi terdistribusi, enkripsi session, dan verifikasi internal.
---

Layanan Autentikasi Kinetiq dibangun di atas **Better-Auth** dan Hono:
- **Cookie Session HttpOnly**: Aman dari serangan Cross-Site Scripting (XSS).
- **Two-Factor Authentication (2FA)**: Mendukung TOTP authenticator app.
- **Internal Introspect**: Endpoint internal `/internal/session/introspect` dilindungi secret key `X-Internal-Auth` untuk validasi sesi backend-to-backend.
