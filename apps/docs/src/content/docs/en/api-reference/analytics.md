---
title: Analytics Query API
description: REST API endpoints for querying aggregated metrics, trends, and rankings.
---

The API Server exposes query endpoints supporting dynamic date filtering (`from`, `to`), event targeting, and property breakdown aggregations.

## 1. Summary Metrics
`GET /api/v1/projects/:projectId/summary`
Returns total events, unique active users, and sessions.

## 2. Event Volume Timeline
`GET /api/v1/projects/:projectId/volume?interval=hourly`
Returns timestamped time-series buckets for charting.

## 3. Top Events Breakdown
`GET /api/v1/projects/:projectId/top-events?limit=10`
Returns ranked event occurrences with volume shares.
