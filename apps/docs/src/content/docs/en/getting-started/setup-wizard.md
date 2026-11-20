---
title: First-Run Setup Wizard (/setup)
description: Initialize a fresh self-hosted instance — first superadmin, default workspace, App URL, and timezone — via the /setup wizard.
---

On a freshly installed instance, Kinetiq shows the **`/setup`** wizard (Issue #144) to create the superadmin account and first workspace without manual seeding.

## Wizard Flow

1. **Welcome & preflight** — checks `GET /api/v1/setup/status` on the Auth service. If Auth is unreachable, the wizard shows a message and a retry button.
2. **Superadmin account** — name, email, password (12–128 characters).
3. **Basic configuration** — workspace name, App URL (http/https; defaults to the browser origin), IANA timezone (defaults to the browser timezone).

On submit, the user is created as platform staff `superadmin` (email verified), the workspace is created with the user as `owner`, and the session is signed in immediately.

## Automatic Redirects

- Instance not set up: visiting `/login` or `/app` redirects to `/setup`.
- Instance set up: visiting `/setup` redirects to `/login`.
- If the status cannot be determined (network error), login is **not** blocked.

## API (Auth Service)

| Method | Endpoint | Response |
| :--- | :--- | :--- |
| `GET` | `/api/v1/setup/status` | `{"initialized": bool, "is_setup_completed": bool}` |
| `POST` | `/api/v1/setup` | `201` success · `400` invalid input · `403` already set up |

`POST` body:

```json
{
  "name": "Admin",
  "email": "admin@example.com",
  "password": "a-long-secure-password",
  "workspaceName": "Acme Inc.",
  "appUrl": "https://analytics.example.com",
  "timezone": "Asia/Jakarta"
}
```

> [!IMPORTANT]
> The instance counts as **set up as soon as any user exists** in the database; from then on `POST /api/v1/setup` always returns `403`. Concurrent setup requests are serialized with a PostgreSQL advisory lock, so only one superadmin can be created. Complete the wizard right after installation, before exposing the instance to a public network.
