---
title: Workspace Audit Trail & Activity Logs
description: Append-only workspace-level audit trail for enterprise compliance (SOC2/ISO27001) with strict RBAC enforcement.
---

**Workspace Audit Trail** (Phase 18) provides an immutable, append-only activity log capturing critical administrative actions within a workspace — including project lifecycle changes, API key creation/rotation/revocation, and event purges.

---

## Audit Record Schema (`workspace_audit_logs`)

Each audit record (`apps/api/internal/compliance/models.go`) captures complete forensic context:

| Field | Description |
| :--- | :--- |
| `id` | Unique audit entry UUID |
| `workspace_id` | Owning workspace identifier |
| `project_id` | Associated project UUID (optional) |
| `actor_id`, `actor_name`, `actor_email` | Identity of the user performing the action |
| `action` | Action identifier (e.g., `project.create`, `api_key.rotate`) |
| `target_type`, `target_id` | Resource type and identifier affected |
| `metadata` | Structured JSON metadata payload |
| `ip_address`, `user_agent` | Caller network and client context |
| `created_at` | UTC creation timestamp |

---

## Role-Based Access Control (RBAC)

Server-side authorization (`apps/api/internal/compliance/handler.go`) strictly restricts audit log visibility:

- Only workspace **`owner`**, **`admin`**, **`superadmin`**, or **platform staff** roles may query audit logs.
- Regular `member` and `viewer` accounts receive **`403 Forbidden`**.

---

## Dashboard & REST API

The **`WorkspaceAuditSection`** UI is available inside Workspace Settings (`/app/settings`) with filtering by `action`, `target_type`, free-text `search`, and pagination.

### Query Audit Logs

```http
GET /api/v1/workspace/audit-logs?workspace_id=&project_id=&action=&target_type=&search=&page=1&limit=50
```

| Query Parameter | Default | Description |
| :--- | :--- | :--- |
| `workspace_id` | Active user ID | Target workspace identifier |
| `project_id` | — | Filter by specific project UUID |
| `action` | — | Filter by action name |
| `target_type` | — | Filter by target resource type |
| `search` | — | Free-text search across audit entries |
| `page` / `limit` | `1` / `50` | Pagination controls |
