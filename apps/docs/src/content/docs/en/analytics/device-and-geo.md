---
title: Client Fingerprinting & Geo-IP / Device Breakdown
description: Automatic ingestion-time enrichment for device type, OS, browser, and country breakdowns without storing raw client IP addresses.
---

**Ingestion Intelligence** (Phase 16) automatically enriches incoming events at `POST /api/v1/ingest` with device, operating system, browser, and geographic country metadata in a privacy-first manner.

---

## How `FastEnricher` Works

Inside the ingestion pipeline (`apps/api/internal/ingestion/enricher.go`), `FastEnricher` parses incoming HTTP headers with zero external runtime dependencies to produce `ClientMetadata`:

| Field | Example Values | Resolution Source |
| :--- | :--- | :--- |
| `country` | `ID`, `US`, `LOCAL`, `unknown` | Edge/proxy country header (e.g. `CF-IPCountry`), or `LOCAL` for loopback/private IP ranges |
| `city` | `""` (optional) | City metadata when available |
| `device_type` | `desktop`, `mobile`, `tablet`, `bot`, `unknown` | `User-Agent` classification (including bot/crawler detection) |
| `os` | `iOS`, `Android`, `macOS`, `Windows`, `Linux`, `unknown` | `User-Agent` parsing |
| `browser` | `Chrome`, `Edge`, `Firefox`, `Safari`, `other` | Ordered `User-Agent` browser detection |

### Privacy & Bot Classification
- **No Raw IP Persistence**: Client IP addresses are evaluated transiently in memory for local/private network checks and are not persisted as raw PII in analytics properties.
- **Bot Detection**: User-Agents matching crawler signatures (`bot`, `spider`, `crawl`, `slurp`, `mediapartners`) are automatically tagged with `device_type: "bot"`.

---

## Dashboard & REST API

The **`DeviceAndGeoBreakdown`** component is rendered on the project overview page (`/app/projects/[projectId]`) and backed by Redis caching.

### 1. Device, OS & Browser Breakdown

```http
GET /api/v1/projects/:projectID/analytics/breakdown/devices
```

Returns event volume distributions grouped by `device_type`, `os`, and `browser`.

### 2. Geographic Country Breakdown

```http
GET /api/v1/projects/:projectID/analytics/breakdown/geo
```

Returns event distributions grouped by ISO country code (`country`).
