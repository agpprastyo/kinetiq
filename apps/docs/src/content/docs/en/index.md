---
title: Tilik Analytics Documentation
description: Developer-first, scalable, real-time product analytics engine.
template: splash
hero:
  tagline: Sub-millisecond real-time product analytics platform powered by Redis Streams, Go, Better-Auth, and SvelteKit 5.
  image:
    file: ../../../assets/tilik-logo.svg
  actions:
    - text: Quickstart Guide (101)
      link: /en/101/quickstart/
      icon: right-arrow
      variant: primary
    - text: Explore Feature Catalog
      link: /en/features/ingestion/
      icon: rocket
      variant: secondary
    - text: GitHub Repository
      link: https://github.com/agpprastyo/streampulse-mvp
      icon: external
---

import { Card, CardGrid } from '@astrojs/starlight/components';

## Why Tilik Analytics?

<CardGrid stagger>
	<Card title="⚡ Sub-Millisecond Ingestion" icon="zap">
		Accepts tens of thousands of events/sec via memory-buffered **Redis Streams**, persisted idempotently in batches to PostgreSQL.
	</Card>
	<Card title="📊 Comprehensive Analytics & Funnels" icon="chart">
		Explore sequential funnels, cohort retention heatmaps, event timeline distributions, and customizable insight widgets.
	</Card>
	<Card title="🔐 Enterprise Multi-Tenant RBAC" icon="lock">
		Enterprise-grade authorization powered by Better-Auth, granular Workspace roles (Owner, Admin, Member, Viewer), and instant key rotation.
	</Card>
	<Card title="🤖 Automated Intelligence" icon="puzzle">
		Automatic anomaly traffic drop detectors, live tail streaming, and automated weekly email digests.
	</Card>
</CardGrid>
