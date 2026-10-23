---
title: Environment Variables
description: Complete reference of configuration variables across all Tilik services.
---

Complete reference of environment configuration variables:

## 1. API Server (`apps/api`)

| Variable | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `PORT` | `number` | `8080` | Port for Go Fiber API Gateway |
| `DATABASE_URL` | `string` | `postgres://...` | PostgreSQL connection string |
| `REDIS_URL` | `string` | `redis://localhost:6379` | Redis stream & pub/sub connection |
| `INTERNAL_AUTH_SECRET` | `string` | `secret` | Symmetric secret for internal service auth |

---

## 2. Auth Service (`apps/auth`)

| Variable | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `PORT` | `number` | `3001` | Port for Hono Auth microservice |
| `BETTER_AUTH_SECRET` | `string` | `...` | Secret key for JWT & session cookie signing |
| `BETTER_AUTH_URL` | `string` | `http://localhost:3001` | Base URL for auth callbacks |
