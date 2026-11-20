---
title: Live Inspector & Smart Snooze
description: Developer experience tooling covering Live Payload Inspector and Smart Snooze resilience for active alert rules.
---

import { Tabs, TabItem, Steps, Card } from '@astrojs/starlight/components';

**Live Payload Inspector & Smart Snooze** introduces essential tooling to diagnose telemetry payloads and mitigate alert fatigue during active incidents.

---

## 1. Live Payload Inspector

Inspect raw incoming telemetry directly from your browser:
- Click on any telemetry row within the **Live Stream Tail** view.
- An interactive drawer displays structured JSON metadata with quick copy utilities.
- Instant filtering by event name, distinct user ID, or property values.

```mermaid
sequenceDiagram
    autonumber
    participant Client as Web / Mobile Client
    participant Dashboard as Kinetiq Live Tail
    participant Dev as Developer / QA

    Client->>Dashboard: Telemetry Event Stream (SSE)
    Dashboard->>Dashboard: Render Live Tile
    Dev->>Dashboard: Click Event Tile
    Dashboard->>Dev: Open Drawer & Display Formatted JSON
```

---

## 2. Smart Snooze & Recovery Mechanics

When on-call engineers are actively fixing an outage, repetitive notifications create alert fatigue.

### Smart Snooze Capabilities

Silence recurring alert triggers directly from the dashboard:

1. Click **Snooze Alert** on the target rule.
2. Select duration: **30 Minutes**, **1 Hour**, **4 Hours**, or **24 Hours**.
3. During the snooze window:
   - Metric evaluations continue in the background.
   - Outbound webhooks and email dispatches are suppressed.
   - Visual badges reflect <span style="color:#eab308;font-weight:bold;">SNOOZED</span> status.

---

## 3. Snooze via REST API

```bash title="Terminal"
curl -X POST http://localhost:8080/api/v1/projects/YOUR_PROJECT_ID/alerts/rules/RULE_ID/snooze \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_SESSION_TOKEN" \
  -d '{
    "duration_minutes": 60,
    "reason": "Scheduled database maintenance and hotfix rollout"
  }'
```

#### API Confirmation Response

```json title="Response 200 OK"
{
  "rule_id": "rule_err_spike_01",
  "status": "snoozed",
  "snoozed_until": "2026-10-23T21:30:00Z",
  "message": "Alert rule successfully silenced for 60 minutes."
}
```
