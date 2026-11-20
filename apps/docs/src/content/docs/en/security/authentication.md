---
title: Authentication & Session Architecture
description: Distributed session validation, HttpOnly cookie security, and internal introspection.
---

Kinetiq Authentication is powered by **Better-Auth** and Hono:
- **HttpOnly Secure Session Cookies**: Immune to client-side XSS tampering.
- **Two-Factor Authentication (2FA)**: Native TOTP authenticator app enforcement.
- **Internal Introspection**: Backend-to-backend token validation at `/internal/session/introspect` guarded by symmetric secrets.
