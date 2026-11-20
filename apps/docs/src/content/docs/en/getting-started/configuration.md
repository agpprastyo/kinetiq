---
title: Environment Variables
description: Complete reference of configuration variables across all Kinetiq services.
---

Complete reference of environment configuration variables:

## 1. API Server (`apps/api`)

| Variable | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `PORT` | `number` | `8080` | Port for Go Fiber API Gateway |
| `DATABASE_URL` | `string` | `postgres://...` | Primary PostgreSQL connection string (Writer) |
| `DATABASE_READ_REPLICA_URL` | `string` | `""` | Optional PostgreSQL Read Replica connection string (auto-failover to Primary) |
| `DB_MAX_OPEN_CONNS` | `number` | `25` | Maximum open connections per database pool |
| `DB_MAX_IDLE_CONNS` | `number` | `10` | Minimum idle connections retained per database pool |
| `DB_SLOW_QUERY_THRESHOLD_MS` | `number` | `200` | Slow query warning threshold in milliseconds |
| `REDIS_URL` | `string` | `redis://localhost:6379` | Redis stream & pub/sub connection |
| `INTERNAL_AUTH_SECRET` | `string` | `secret` | Symmetric secret for internal service auth |

---

## 2. Auth Service (`apps/auth`)

| Variable | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `PORT` | `number` | `3001` | Port for Hono Auth microservice |
| `BETTER_AUTH_SECRET` | `string` | `...` | Secret key for JWT & session cookie signing |
| `BETTER_AUTH_URL` | `string` | `http://localhost:3001` | Base URL for auth callbacks |
| `SSO_ENABLED` | `boolean` | `false` | Enables enterprise SSO authentication (Phase 29) |
| `SSO_PROVIDER` | `string` | `null` | Active SSO provider protocol (`saml`, `oidc`, or `ldap`) |
| `SSO_ONLY` | `boolean` | `false` | Enforces SSO-only authentication and disables local password login |
