---
title: Internal Session Introspect API
description: Backend-to-backend session validation using constant-time symmetric secrets.
---

Internal endpoint used by the Go API Server to introspect user session cookies against the Auth Service.

## `GET /internal/session/introspect`

### Required Headers
- `X-Internal-Auth`: Shared symmetric secret matching `INTERNAL_AUTH_SECRET`.
- `Cookie` / `Authorization`: User session token.
