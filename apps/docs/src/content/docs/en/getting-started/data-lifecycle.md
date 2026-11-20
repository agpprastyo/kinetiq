---
title: Data Lifecycle (Retention, GDPR & Migration)
description: Per-project retention policies, user data deletion/pseudonymization (GDPR), PostHog/Mixpanel import, and TimescaleDB storage optimization.
---

**Phase 30** (Issue #102) adds data lifecycle management to self-hosted Kinetiq.

## Per-Project Retention Policy

Each project has `retention_days` (default `90`; `0` = unlimited). All endpoints require a signed-in session with project access; write endpoints (`PUT`, `POST /run`) are restricted to **owner/admin**. Inaccessible projects return `404`.

| Method | Endpoint | Purpose |
| :--- | :--- | :--- |
| `GET` | `/api/v1/projects/:projectID/retention` | Read policy (`retention_days`, `enabled`) |
| `PUT` | `/api/v1/projects/:projectID/retention` | Update policy, body `{"retention_days": 30}` |
| `GET` | `/api/v1/projects/:projectID/retention/preview` | Preview events that would be deleted (`affected_events`, `cutoff_time`) |
| `POST` | `/api/v1/projects/:projectID/retention/run` | Execute purge (`deleted_events`, `duration_ms`) |

Via CLI (requires `DATABASE_URL`):

```bash
kinetiq retention preview --project-id <uuid>
kinetiq retention run --project-id <uuid>   # single project
kinetiq retention run                       # sweep all projects
```

> [!IMPORTANT]
> Purges do not run automatically. Schedule `kinetiq retention run` via cron/systemd timer (e.g. daily). Always run `preview` first — deletion is permanent.

## User Data Deletion (GDPR)

```http
DELETE /api/v1/projects/:projectID/compliance/users/:distinctID?mode=delete
```

| `mode` | Behavior |
| :--- | :--- |
| `delete` (default) | Hard-delete all events for the `distinct_id` |
| `pseudonymize` | Replace `distinct_id` with a pseudonym; analytics aggregates stay intact (`pseudonym_id` returned) |

Project owner/admin only. Every execution is recorded in the [Audit Trail](/en/security/audit-trail/) with actor, IP, and user agent. The response includes `affected_rows`.

## Migrating from PostHog / Mixpanel

```bash
kinetiq import posthog events.jsonl --dry-run
kinetiq import mixpanel export.jsonl --project-id <uuid>
```

- JSONL input (one event per line); fields are mapped to Kinetiq's standard schema.
- `--dry-run` only parses and counts without a database connection; otherwise `--project-id` is required.
- Inserts in batches of 500 with `ON CONFLICT (project_id, event_id) DO NOTHING`, so re-imports are safe (idempotent). Summary: `Total Read`, `Imported`, `Skipped`, `Errors`.

## Storage Optimization

- The Phase 30 migration enables TimescaleDB compression on `events` (segment by `project_id, event_name`) with a compression policy for chunks older than 30 days when the `timescaledb` extension is present, plus the `idx_events_project_occurred_retention` index.
- Manual vacuum:

```bash
kinetiq vacuum            # VACUUM events
kinetiq vacuum --analyze  # VACUUM ANALYZE events
```
