---
title: Dokumentasi Tilik Analytics
description: Engine analitik produk real-time developer-first, scalable, dan open source.
template: splash
hero:
  tagline: Platform analitik produk real-time berlatensi sub-milidetik, didukung Redis Streams, Go, Better-Auth, dan SvelteKit 5.
  image:
    file: ../../assets/tilik-logo.svg
  actions:
    - text: Panduan Mulai Cepat (101)
      link: /101/quickstart/
      icon: right-arrow
      variant: primary
    - text: Jelajahi Katalog Fitur
      link: /features/ingestion/
      icon: rocket
      variant: secondary
    - text: Repositori GitHub
      link: https://github.com/agpprastyo/streampulse-mvp
      icon: external
---

import { Card, CardGrid } from '@astrojs/starlight/components';

## Arsitektur & Keunggulan Tilik

<CardGrid stagger>
	<Card title="⚡ Ingestion Sub-Milidetik" icon="zap">
		Menerima puluhan ribu event/detik melalui buffer in-memory **Redis Streams**, diproses secara batch dan idempotent ke PostgreSQL.
	</Card>
	<Card title="📊 Analitik & Funnels Lengkap" icon="chart">
		Eksplorasi funnel berurutan, retensi pengguna per kohort, visualisasi volume event, hingga custom widget builder.
	</Card>
	<Card title="🔐 Keamanan & Multi-Tenant RBAC" icon="lock">
		Otorisasi tingkat enterprise dengan Better-Auth, role Workspace (Owner, Admin, Member, Viewer), dan token key rotation instan.
	</Card>
	<Card title="🤖 Automated Intelligence" icon="puzzle">
		Pendeteksi anomali lonjakan/penurunan trafik otomatis, live feed tail, dan email digest berkala.
	</Card>
</CardGrid>
