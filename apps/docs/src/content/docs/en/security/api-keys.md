---
title: API Key Management & Rotation
description: Zero-downtime API key rotation with dual-validity grace periods.
---

Project API keys (`sp_live_...`) authenticate ingestion traffic from client SDKs to the API Gateway.

## Zero-Downtime Key Rotation

When rotating a project key:
1. The engine generates a new active key immediately.
2. The legacy key remains valid during a configurable grace period.
3. Deploying updated client configs occurs smoothly without losing telemetry events.
