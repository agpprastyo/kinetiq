---
title: Internal Session Introspect API
description: Validasi sesi backend-to-backend dengan rahasia konstan.
---

Endpoint internal digunakan oleh layanan backend lain (misal Go API Server) untuk memvalidasi token sesi pengguna ke Auth Service.

## `GET /internal/session/introspect`

### Headers Wajib
- `X-Internal-Auth`: Secret key simetris yang cocok dengan konfigurasi lingkungan `INTERNAL_AUTH_SECRET`.
- `Cookie` / `Authorization`: Token sesi pengguna.
