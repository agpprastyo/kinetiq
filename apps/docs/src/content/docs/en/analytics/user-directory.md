---
title: User Directory Explorer & Activity Timeline
description: Explore project user profiles by distinct_id and inspect chronological user activity timelines.
---

The **User Directory Explorer** (Phase 15) enables product and engineering teams to browse active users (`distinct_id`) within a project and inspect each user's chronological event timeline.

---

## Key Capabilities

1. **Paginated User Directory**: Fast search by `distinct_id` with per-user event totals, first-seen timestamps, and last-seen activity timestamps.
2. **Chronological Activity Timeline**: Drill down into every event triggered by a specific `distinct_id`, including full JSON `properties` inspection for debugging user journeys.
3. **Database Indexing & Caching**: Backed by a dedicated `distinct_id` index on `events` (migration `000018_add_distinct_id_indexing`) and Redis query caching for responsive lookups.

---

## Dashboard Access

Navigate to the user explorer from your project sidebar:

```text
/app/projects/[projectId]/users
```

From this view you can:
- Filter and search users by `distinct_id`.
- Click any user to inspect their **Activity Timeline**.
- Expand raw event properties for individual events.

---

## REST API Reference

### 1. List Project Users

```http
GET /api/v1/projects/:projectID/analytics/users?search=&page=1&limit=20
```

Returns unique users (`distinct_id`) with aggregate event counts and activity timestamps as `{ items, pagination }` (offset pagination, see [Pagination](/api-reference/pagination/)).

### 2. Get User Activity Timeline

```http
GET /api/v1/projects/:projectID/analytics/users/:distinctId/timeline?limit=50&cursor=
```

Returns events (newest first) for `distinctId` inside `:projectID` as `{ items, pagination }` using cursor pagination (`next_cursor`, `has_more`).
