# Technical Specification & PRD: Fase 26 — Plugin & Webhook Extensibility Framework (Ecosystem & Integrations)

**Status**: DRAFT / APPROVED FOR ROADMAP  
**Author**: Project Manager Agent  
**Target Delivery**: Kinetiq Community & Cloud v1.1.0  
**Related Epics**: Fase 23 (Public Release), Fase 25 (Dual-Repo Governance)

---

## 1. Executive Summary & Objective

Setelah Kinetiq memasuki public open-source release (Fase 23 & 25) serta observabilitas enterprise-grade (Fase 24), kebutuhan berikutnya dari komunitas open-source dan pelanggan cloud adalah **Extensibility**:
1. Kemampuan meneruskan event secara *real-time* ke ekosistem pihak ketiga (Slack, Discord, PagerDuty, Datadog, Customer Webhook Endpoints) tanpa membebani throughput ingestion utama.
2. Mekanisme transformasi event kustom (*Event Transformation Pipelines / Plugin Ingestion Filters*) berbasis skrip ringan atau handler sandboxed sebelum data di-persist ke storage.
3. Arsitektur webhook delivery yang andal (*at-least-once*, exponential backoff, circuit breaking, dan dead-letter queue untuk webhook yang gagal).

Tujuan Fase 26 adalah merancang dan menyediakan fondasi extensibility yang aman, modular, dan terisolasi antara edisi **Community (Self-Hosted)** dan **Enterprise/Cloud**.

---

## 2. Core Architectural Pillars

### 2.1 Outbound Webhook Delivery Engine (Reliable Event Dispatcher)
- **Asynchronous Dispatch**: Ingestion worker menerbitkan event yang cocok dengan filter webhook ke Redis Stream / Queue terdedikasi (`stream:webhooks`).
- **Webhook Dispatcher Worker**: Worker terpisah di Go (`apps/api/cmd/webhook-worker` atau goroutine pool di worker) yang mengeksekusi HTTP POST ke target URL.
- **HMAC SHA-256 Signature**: Setiap request webhook menyertakan header `X-Kinetiq-Signature: sha256=...` dan `X-Kinetiq-Timestamp` untuk verifikasi integritas oleh penerima.
- **Retry Policy & Circuit Breaker**:
  - 5x exponential retry (mis. 5s, 30s, 2m, 10m, 30m).
  - Webhook disabled otomatis (status `degraded` / `suspended`) jika failure rate > 90% dalam 24 jam untuk mencegah abuse atau resource exhaustion.
  - Webhook delivery history log (100 log pengiriman terakhir per webhook: timestamp, status code, response time, error body).

### 2.2 Event Transformation & Filter Plugins (Community vs Cloud)
- **Community Edition (Self-Hosted)**:
  - Event Filtering Rule Engine: JSON Path expression filtering (misal: `event.type == "order.completed" && properties.amount > 100`).
  - Pre-built integration templates: Slack Incoming Webhook, Discord Webhook, Generic JSON POST.
- **Cloud/Enterprise Module (Private Overlay)**:
  - Sandboxed JavaScript/Wasm Transformation Plugin (opsional untuk transformasi format event sebelum dikirim ke third-party endpoint).

### 2.3 Security, Isolation & SSRF Protection
- **Strict SSRF Mitigation**:
  - Larangan pengiriman ke private/local IP ranges (127.0.0.1, 10.0.0.0/8, 192.168.0.0/16, 169.254.169.254 AWS metadata, link-local, dll).
  - DNS resolution pre-check sebelum HTTP connection dilakukan.
  - Timeout ketat: connection timeout 3 detik, read timeout 5 detik.
- **Secret Encryption**: Secret key webhook disimpan terenkripsi di PostgreSQL menggunakan AES-GCM (menggunakan master encryption key sistem).

---

## 3. Database Schema Design (migrations/core)

```sql
-- Webhook Endpoints
CREATE TABLE IF NOT EXISTS project_webhooks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    target_url TEXT NOT NULL,
    secret_key_enc TEXT NOT NULL,
    event_filter JSONB NOT NULL DEFAULT '{"all": true}',
    is_active BOOLEAN NOT NULL DEFAULT true,
    status VARCHAR(20) NOT NULL DEFAULT 'healthy', -- healthy, degraded, suspended
    failure_count INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_webhooks_project_id ON project_webhooks(project_id) WHERE is_active = true;

-- Webhook Delivery Deliveries / Logs (TTL partitioned / rolling)
CREATE TABLE IF NOT EXISTS webhook_deliveries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    webhook_id UUID NOT NULL REFERENCES project_webhooks(id) ON DELETE CASCADE,
    event_id VARCHAR(100) NOT NULL,
    event_name VARCHAR(100) NOT NULL,
    status_code INT,
    response_time_ms INT,
    error_message TEXT,
    attempt INT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_webhook_deliveries_created ON webhook_deliveries(webhook_id, created_at DESC);
```

---

## 4. UI & Dashboard Experience (`apps/web`)

1. **Webhook Management Settings (`/app/projects/:id/webhooks`)**:
   - List configured webhooks dengan status badge (Healthy / Degraded / Suspended).
   - Modal Create/Edit Webhook: Name, Target URL, Event Filter selection (All Events vs Specific Events), HMAC Secret generation.
   - Test Webhook Button: Mengirim sample ping event (`kinetiq.ping`) secara langsung ke target URL dan menampilkan status response + payload.
2. **Delivery Log Viewer**:
   - Drawer atau tab untuk inspeksi log delivery terakhir: Payload yang dikirim, headers, status code, response body, latency.
   - Tombol "Retry Delivery" manual untuk event yang gagal.

---

## 5. Non-Goals

- Membangun visual workflow canvas / Zapier-clone penuh di Fase 26 (fokus pada reliable webhook delivery & basic filtering).
- Inbound webhook parser kustom untuk third-party arbitrary formats (fokus Fase 26 adalah outbound webhook & event dispatching).

---

## 6. Acceptance Criteria

- [ ] Schema `project_webhooks` dan `webhook_deliveries` terpasang di migrasi core (`migrations/core`).
- [ ] SSRF validator aktif dan memblokir private/loopback/cloud metadata IP ranges.
- [ ] Webhook dispatching berjalan asinkron via Redis worker tanpa mendegradasi latensi ingestion event HTTP.
- [ ] HMAC SHA-256 header terverifikasi dengan benar pada sample consumer test.
- [ ] Retry dengan exponential backoff dan auto-suspension berjalan jika target URL down berkepanjangan.
- [ ] UI Dashboard Webhooks di `apps/web` mengizinkan pembuatan webhook, trigger test payload, dan inspeksi log pengiriman.
- [ ] Zero regression pada seluruh test suite (`make lint && make test-unit && make test-component`).
