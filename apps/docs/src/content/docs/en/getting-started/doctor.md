---
title: Preflight Diagnostics (kinetiq doctor)
description: Check environment, host resources, ports, PostgreSQL, Redis, Auth, and TLS of a self-hosted instance with one command.
---

The **`kinetiq doctor`** command (Issue #146) runs a suite of preflight and health checks and prints `PASS` / `WARN` / `FAIL` statuses with remediation hints.

```bash
kinetiq doctor          # colored table output
kinetiq doctor --json   # JSON for logs / support tickets
```

Exit code is `1` if at least one check is `FAIL`, otherwise `0` — suitable for CI or deploy scripts. Set `NO_COLOR=1` to disable colors. All checks share a 60-second timeout.

## Checks

| Category | Check | Criteria |
| :--- | :--- | :--- |
| `env` | `DATABASE_URL`, `REDIS_URL`, `AUTH_BASE_URL`, `AUTH_INTERNAL_SECRET`, `PUBLIC_APP_URL` | Must be set (FAIL if empty) |
| `system` | RAM | ≥ 2GB |
| `system` | Disk | ≥ 20GB free in the working directory |
| `system` | Container engine | Docker or Podman installed |
| `ports` | 80, 443, 3000, 8080 | WARN if already in use (ignore if it is Kinetiq itself) |
| `database` | Connection, Version, TimescaleDB, Migrations | Connection latency, PostgreSQL 15+, `timescaledb` extension, `schema_migrations` not `dirty` |
| `redis` | Connection, Stream trimming | `PING` + latency; `events:stream` length ≤ 2× cap (1,000,000) |
| `auth` | Health | `GET $AUTH_BASE_URL/health` = 200 |
| `network` | Public URL, TLS certificate | `PUBLIC_APP_URL` reachable; valid HTTPS certificate (WARN < 14 days, FAIL if expired) |

## Sample Output

```text
[PASS] database  Connection         latency 3ms
[FAIL] database  Migrations         dirty at version 22
       fix: Fix the failed migration, then: migrate force <version>
[WARN] ports     Port 80            in use
       fix: Stop the process bound to port 80 (ss -ltnp | grep :80) unless it is Kinetiq itself

18 passed, 1 warnings, 1 failed
```

JSON format:

```json
{
  "results": [
    { "category": "database", "name": "Connection", "status": "PASS", "detail": "latency 3ms" }
  ],
  "pass": 18, "warn": 1, "fail": 1
}
```

> [!TIP]
> Run `kinetiq doctor` after [installation](/en/getting-started/installer-and-airgap/), before [`kinetiq upgrade`](/en/getting-started/upgrade/), and attach the `--json` output when opening a support ticket (secret values are not included).
