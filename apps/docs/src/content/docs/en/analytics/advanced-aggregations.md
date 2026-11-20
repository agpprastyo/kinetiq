---
title: Custom Insights & Advanced Aggregations
description: Create custom analytical widgets powered by mathematical aggregations SUM, AVG, MIN, MAX on event properties.
---

import { Tabs, TabItem, Card, CardGrid } from '@astrojs/starlight/components';

**Custom Insights & Advanced Aggregations** empowers teams to move beyond basic event counts. You can now analyze numeric metrics nested inside JSON payloads, such as total transaction revenues, average checkout latencies, or peak cart values.

---

## 1. Supported Mathematical Aggregations

In addition to standard `COUNT`, Kinetiq supports 4 advanced numerical aggregations:

<CardGrid>
  <Card title="SUM (Total Sum)" icon="seti:calculator">
    Aggregates the sum of all numerical property values (e.g. total revenue from `amount`).
  </Card>
  <Card title="AVG (Average Mean)" icon="chart">
    Computes mathematical mean values (e.g. average order value or `load_time_ms`).
  </Card>
  <Card title="MIN (Minimum Value)" icon="down-caret">
    Retrieves the lowest recorded value for a specific property over the query window.
  </Card>
  <Card title="MAX (Maximum Value)" icon="up-caret">
    Finds the peak recorded value (e.g. highest single transaction).
  </Card>
</CardGrid>

---

## 2. Dashboard Composition Workflow

```mermaid
flowchart LR
    A["Open Project Overview"] --> B["Click 'Create Custom Insight'"]
    B --> C["Select Event (e.g. checkout_completed)"]
    C --> D["Select Aggregation (SUM / AVG / MIN / MAX)"]
    D --> E["Specify Target Numeric Property (e.g. amount)"]
    E --> F["Save & Pin to Bento Dashboard"]
```

1. From the project overview screen, click **Create Custom Insight**.
2. Provide a widget title (e.g. *"Daily Total Revenue"*).
3. Select your target **Event Name** (e.g. `checkout_completed`).
4. In the **Aggregation** dropdown, choose: `COUNT`, `SUM`, `AVG`, `MIN`, or `MAX`.
5. Enter the **Target Property** key existing within your JSON telemetry payloads (e.g. `amount`).
6. Click **Save Widget** to pin the interactive card directly onto your dashboard.

---

## 3. Query Programmatically via REST API

Execute advanced aggregations via API endpoints:

```bash title="Terminal"
curl -X POST http://localhost:8080/api/v1/projects/YOUR_PROJECT_ID/insights/query \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_SESSION_TOKEN" \
  -d '{
    "event_name": "checkout_completed",
    "aggregation": "AVG",
    "property_name": "amount",
    "timeframe": "7d"
  }'
```

#### API Response Payload

```json title="Response 200 OK"
{
  "event_name": "checkout_completed",
  "aggregation": "AVG",
  "property_name": "amount",
  "computed_value": 475200.50,
  "data_points": 1420,
  "unit": "currency"
}
```
