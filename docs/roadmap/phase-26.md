## 📋 Fase 26: Plugin & Webhook Extensibility Framework *(Ecosystem & Integrations)*



Menyediakan integrasi ekosistem pihak ketiga dan pengiriman event *real-time* yang andal untuk **Community** dan **Cloud**:

- [ ] **1. Outbound Webhook Delivery Engine (Reliable Event Dispatcher)**:
  - Antrean terpisah via Redis Stream / Worker goroutine pool di Go untuk dispatching HTTP POST asinkron tanpa membebani throughput ingestion.
  - HMAC SHA-256 Signature verification (`X-Kinetiq-Signature`) dan timestamp untuk verifikasi integritas target endpoint.
  - Exponential retry backoff (5x retries) dan circuit breaking otomatis (status `degraded`/`suspended`) untuk webhook yang gagal berkelanjutan.
  - Webhook delivery history logger (100 log pengiriman terakhir per webhook: status code, latency ms, error message).
- [ ] **2. SSRF Protection & Security Guardrails**:
  - DNS pre-resolution & private IP filter (memblokir loopback `127.0.0.1`, RFC1918 internal subnets, dan link-local/cloud metadata `169.254.169.254`).
  - Strict network timeout (connect: 3s, read: 5s).
- [ ] **3. Webhooks & Integrations UI (`apps/web`)**:
  - Manajemen webhook di dashboard (`/app/projects/:id/webhooks`): Create/Edit webhook modal, HMAC secret key viewer, dan Event Filter selector.
  - Live test delivery button (`kinetiq.ping`) dengan modal preview payload & status response.
  - Log viewer & drawer untuk inspeksi detail payload, response headers, dan tombol retry manual.



---

