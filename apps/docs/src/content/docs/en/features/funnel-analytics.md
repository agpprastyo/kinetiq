---
title: Analytics & Sequential Funnels
description: Track multi-step conversion funnels and pinpoint user drop-offs.
---

**Sequential Funnels** empower product teams to map the exact user journey from initial discovery to successful conversion.

## How Funnels Work

Funnels are evaluated using strict chronological ordering:
- A user only counts toward **Step 2** if they performed **Step 1** before Step 2 within the specified conversion window.
- Windows can be configured from 1 hour to 30 days.

### Visual Metrics

The dashboard displays:
1. **Overall Conversion Rate (%)**: Percentage of users reaching the final goal.
2. **Step Drop-off Rate**: Highlights friction points in the conversion workflow.
3. **Median Duration**: Time required to move between steps.

---

## API Query Endpoint

```http
POST /api/v1/analytics/funnel
Content-Type: application/json
Authorization: Bearer <session_or_key>

{
  "steps": [
    { "event_name": "view_product" },
    { "event_name": "add_to_cart" },
    { "event_name": "checkout_started" },
    { "event_name": "payment_completed" }
  ],
  "timeframe_days": 14
}
```
