---
title: Alerting Engine & Onboarding Detector
description: Multi-condition alerting triggers, real-time webhook dispatch, and onboarding telemetry.
---

import { Tabs, TabItem } from '@astrojs/starlight/components';

The **Alerting Engine** (Phase 3) provides automated real-time rule evaluation and instant webhook notifications when anomalies exceed predefined thresholds.

---

## 1. Alert Rule Types

Tilik continuously evaluates active project telemetry:
1. **Event Spike / Drop Rules**: Alerts if an event count surges above or drops below expected thresholds (e.g., `error_occurred > 50 in 5 minutes`).
2. **Unique User Trajectory**: Tracks sudden influxes of active distinct identities.
3. **Real-Time Onboarding Detector**: Emits instantaneous success signals when a project registers its very first incoming telemetry event (`first_event_received`).

---

## 2. Webhook Notification Payloads

Alerts are dispatched over HTTP POST to target endpoints (Slack, Discord, PagerDuty, or custom receivers):

```json
{
  "event": "alert.triggered",
  "project_id": "9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d",
  "rule_id": "rule_err_spike_01",
  "severity": "critical",
  "title": "Error Spike Detected",
  "description": "Event error_occurred reached 74 (threshold: 50) within the last 5 minutes.",
  "occurred_at": "2026-10-23T12:30:00Z"
}
```
