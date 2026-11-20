# PRD Template: API & Platform Capabilities

> **Gunakan template ini untuk:** Endpoint API baru, integrasi webhook eksternal, pembaruan SDK (`@kinetiq/sdk`), protokol ingest baru, atau modifikasi schema kontrak antar-servis.

---

## 1. Overview & Context
- **API / Platform Capability**: [Nama API / Fitur Platform]
- **Target Release / Fase**: [Contoh: Fase 16 / Sprint 5]
- **Owner (PM)**: `project-manager`
- **Target Worktree**: `Core Dev`
- **Priority**: `P1-High` / `P2-Medium`

### Summary & Platform Value
[Penjelasan kapabilitas API atau SDK baru dan nilai yang diberikan bagi developer / sistem pengonsumsi.]

---

## 2. Consumers & Developer Jobs
- **Primary Consumers**: [Frontend SPA, External REST Client, Server-side SDK, Webhook Consumer]
- **Developer Job**: [Apa yang ingin dicapai developer dengan endpoint atau SDK ini]

---

## 3. API Contract & Resource Model
### Endpoint Specification
- **Method & Path**: `POST /api/v1/projects/:projectId/...`
- **Auth Scheme**: `Bearer <token>` / `X-API-Key: <key>` / HMAC Signature
- **Request Headers**:
  - `Content-Type: application/json`
  - `Idempotency-Key: <uuid>` (opsional/wajib jika berlaku)

### Request Payload Example
```json
{
  "key": "value"
}
```

### Response Payload Examples
- **200 OK / 201 Created**:
```json
{
  "success": true,
  "data": {}
}
```
- **400 Bad Request / 422 Unprocessable**:
```json
{
  "success": false,
  "error": "validation_error",
  "message": "field X is required"
}
```

---

## 4. Access Control, Rate Limiting & Idempotency
- **Authentication & RBAC**: [Role minimal yang diizinkan, misal: `owner`, `admin`]
- **Rate Limits**: [Batas kuota, contoh: 1,000 req/minute per API Key]
- **Idempotency Strategy**: [Header Idempotency-Key caching di Redis dengan TTL 24 jam]

---

## 5. Backward Compatibility & Versioning
- **Breaking Change Assessment**: [Apakah ada breaking change? Ya / Tidak]
- **Deprecation / Transition**: [Jika ada perubahan breaking, bagaimana alur transisi atau fallback versioning-nya]

---

## 6. Functional & SDK Requirements
- **REQ-API-001**: [Spesifikasi validasi payload di server]
- **REQ-API-002**: [Spesifikasi client SDK method di packages/sdk]
- **REQ-API-003**: [Penanganan retryable vs non-retryable status codes di SDK]

---

## 7. Acceptance Criteria (Checklist)
- [ ] **Contract Test**: Endpoint memvalidasi seluruh schema payload dengan benar.
- [ ] **Idempotent Execution**: Request berulang dengan `Idempotency-Key` yang sama mengembalikan respon yang sama tanpa duplikasi data.
- [ ] **SDK Parity**: Method SDK menguji timeout, auto-retry pada 5xx, dan immediate drop pada 4xx.
- [ ] **OpenAPI Spec**: Endpoint baru terdokumentasi di Swagger / OpenAPI spec.

---

## 8. Verification Commands
```bash
# SDK Unit & E2E tests
cd packages/sdk && bun test

# API Route & Integration tests
cd apps/api && go test -run TestAPI ./...
```
