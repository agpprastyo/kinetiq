import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';
import mermaid from 'astro-mermaid';

export default defineConfig({
  server: {
    port: 4321,
    host: true,
  },
  integrations: [
    mermaid(),
    starlight({
      title: 'Kinetiq Documentation',
      description: 'Open-Source Real-Time Event Telemetry & Product Analytics Engine',
      defaultLocale: 'root',
      locales: {
        root: {
          label: 'Bahasa Indonesia',
          lang: 'id',
        },
        en: {
          label: 'English',
          lang: 'en',
        },
      },
      social: [
        {
          icon: 'github',
          label: 'GitHub',
          href: 'https://github.com/agpprastyo/kinetiq',
        },
      ],
      sidebar: [
        {
          label: '🚀 Memulai (Getting Started)',
          translations: {
            en: '🚀 Getting Started',
          },
          items: [
            { label: 'Ringkasan & Arsitektur', translations: { en: 'Overview & Architecture' }, slug: 'getting-started/overview' },
            { label: 'Panduan Cepat (Quickstart)', translations: { en: 'Quickstart Guide' }, slug: 'getting-started/quickstart' },
            { label: 'Instalasi & Self-Hosting', translations: { en: 'Self-Hosting & Deployment' }, slug: 'getting-started/self-hosting' },
            { label: 'Konfigurasi Environment', translations: { en: 'Environment Variables' }, slug: 'getting-started/configuration' },
            { label: 'Database Scaling & Read Replica', translations: { en: 'Database Scaling & Read Replicas' }, slug: 'getting-started/database-scaling' },
            { label: 'High Availability (Sentinel, HA & Helm)', translations: { en: 'High Availability (Sentinel, HA & Helm)' }, slug: 'getting-started/high-availability' },
            { label: 'Monitoring, Backup & DR', translations: { en: 'Monitoring, Backup & DR' }, slug: 'getting-started/observability-and-dr' },
            { label: 'Upgrade In-Place (kinetiq upgrade)', translations: { en: 'In-Place Upgrade (kinetiq upgrade)' }, slug: 'getting-started/upgrade' },
            { label: 'Installer 1-Klik & Air-Gapped', translations: { en: '1-Click Installer & Air-Gapped' }, slug: 'getting-started/installer-and-airgap' },
            { label: 'Setup Wizard Pertama (/setup)', translations: { en: 'First-Run Setup Wizard (/setup)' }, slug: 'getting-started/setup-wizard' },
            { label: 'Diagnostik (kinetiq doctor)', translations: { en: 'Diagnostics (kinetiq doctor)' }, slug: 'getting-started/doctor' },
            { label: 'OpenTelemetry & Metrik', translations: { en: 'OpenTelemetry & Metrics' }, slug: 'getting-started/opentelemetry' },
            { label: 'Siklus Hidup Data (Retensi & GDPR)', translations: { en: 'Data Lifecycle (Retention & GDPR)' }, slug: 'getting-started/data-lifecycle' },
          ],
        },
        {
          label: '📦 SDKs & Client Libraries',
          translations: {
            en: '📦 SDKs & Client Libraries',
          },
          items: [
            { label: 'JavaScript / TypeScript SDK', translations: { en: 'JavaScript / TypeScript SDK' }, slug: 'sdks/javascript' },
            { label: 'Node.js & Server SDK', translations: { en: 'Node.js & Server SDK' }, slug: 'sdks/node' },
          ],
        },
        {
          label: '💡 Konsep Inti (Core Concepts)',
          translations: {
            en: '💡 Core Concepts',
          },
          items: [
            { label: 'Pipeline Ingestion & Redis Streams', translations: { en: 'Ingestion Pipeline & Redis Streams' }, slug: 'core-concepts/ingestion-pipeline' },
            { label: 'Idempotensi & Pemrosesan Batch', translations: { en: 'Idempotency & Batch Processing' }, slug: 'core-concepts/idempotency' },
            { label: 'Live Tail Streaming (SSE & Pub/Sub)', translations: { en: 'Live Tail Streaming (SSE & Pub/Sub)' }, slug: 'core-concepts/live-streaming' },
          ],
        },
        {
          label: '📊 Analitik & Insights',
          translations: {
            en: '📊 Analytics & Insights',
          },
          items: [
            { label: 'Metrik Tren & Volume', translations: { en: 'Trend & Volume Metrics' }, slug: 'analytics/trends-and-volume' },
            { label: 'Sequential Funnels', translations: { en: 'Sequential Conversion Funnels' }, slug: 'analytics/funnels' },
            { label: 'Retention & Cohort Heatmap', translations: { en: 'Cohort Retention Heatmap' }, slug: 'analytics/retention' },
            { label: 'Custom Widget Builder', translations: { en: 'Custom Insights Widget Builder' }, slug: 'analytics/widget-builder' },
            { label: 'Agregasi Properti Lanjutan', translations: { en: 'Advanced Property Aggregations' }, slug: 'analytics/advanced-aggregations' },
            { label: 'User Directory & Activity Timeline', translations: { en: 'User Directory & Activity Timeline' }, slug: 'analytics/user-directory' },
            { label: 'Device, OS & Geo-IP Breakdown', translations: { en: 'Device, OS & Geo-IP Breakdown' }, slug: 'analytics/device-and-geo' },
            { label: 'Automated Intelligence & Anomaly', translations: { en: 'Automated Intelligence & Anomaly' }, slug: 'analytics/automated-intelligence' },
            { label: 'Alerting Engine & Webhook', translations: { en: 'Alerting Engine & Webhooks' }, slug: 'features/alerting-engine' },
            { label: 'Live Inspector & Smart Snooze', translations: { en: 'Live Inspector & Smart Snooze' }, slug: 'features/dx-alerting-smart-snooze' },
            { label: 'Transactional Mailer & Outbox', translations: { en: 'Transactional Mailer & Outbox' }, slug: 'features/mailer-outbox' },
            { label: 'Automated Cloud Storage Sync', translations: { en: 'Automated Cloud Storage Sync' }, slug: 'features/cloud-storage-sync' },
            { label: 'Plugin & Webhook Extensibility', translations: { en: 'Plugin & Webhook Extensibility' }, slug: 'features/webhooks-extensibility' },
            { label: 'Billing, Paket & Kuota', translations: { en: 'Billing & Quotas' }, slug: 'features/billing-and-quotas' },
          ],
        },
        {
          label: '🛡️ Keamanan & Tata Kelola',
          translations: {
            en: '🛡️ Security & Governance',
          },
          items: [
            { label: 'Autentikasi & Session (Better-Auth)', translations: { en: 'Authentication & Session Architecture' }, slug: 'security/authentication' },
            { label: 'Enterprise SSO (SAML/OIDC/LDAP) & SCIM', translations: { en: 'Enterprise SSO (SAML/OIDC/LDAP) & SCIM' }, slug: 'security/enterprise-sso-scim' },
            { label: 'Multi-Tenant RBAC & Peran', translations: { en: 'Multi-Tenant RBAC & Permissions' }, slug: 'security/rbac' },
            { label: 'Manajemen & Rotasi API Key', translations: { en: 'API Key Management & Rotation' }, slug: 'security/api-keys' },
            { label: 'Workspace Audit Trail & Compliance', translations: { en: 'Workspace Audit Trail & Compliance' }, slug: 'security/audit-trail' },
            { label: 'Dead-Letter Queue (DLQ) & Resilience', translations: { en: 'Dead-Letter Queue & Resilience' }, slug: 'security/dlq-resilience' },
            { label: 'Platform Operations & Support (/ops)', translations: { en: 'Platform Operations & Support (/ops)' }, slug: 'features/platform-ops' },
          ],
        },
        {
          label: '📡 Referensi API (REST)',
          translations: {
            en: '📡 REST API Reference',
          },
          items: [
            { label: 'Ingestion API', translations: { en: 'Ingestion API' }, slug: 'api-reference/ingest' },
            { label: 'Analytics Query API', translations: { en: 'Analytics Query API' }, slug: 'api-reference/analytics' },
            { label: 'Pagination', translations: { en: 'Pagination' }, slug: 'api-reference/pagination' },
            { label: 'Internal Session Introspect', translations: { en: 'Internal Session Introspect' }, slug: 'api-reference/internal-auth' },
          ],
        },
        {
          label: '📜 Rilis & Catatan Versi',
          translations: {
            en: '📜 Releases & Changelog',
          },
          items: [
            { label: 'Riwayat Versi (Changelog)', translations: { en: 'Release Changelog' }, slug: 'releases/changelog' },
          ],
        },
      ],
    }),
  ],
});
