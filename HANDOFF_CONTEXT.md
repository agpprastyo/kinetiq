# StreamPulse — AI Agent Project Handoff & Session Context

> **Dokumen ini dibuat secara otomatis untuk AI Agent / Developer berikutnya.**
> Gunakan dokumen ini sebagai acuan status arsitektur, fitur yang telah diimplementasikan, dependensi, konvensi teknis, dan langkah operasional saat melanjutkan pengembangan di komputer lain.

---

## 1. Ringkasan Eksekutif & Misi Proyek
**StreamPulse** adalah engine *real-time product analytics* berbasis developer-first (mirip PostHog / Mixpanel versi lightweight):
1. Klien / SDK mengirimkan event melalui HTTP POST (`/api/v1/ingest`).
2. API Service (Go Fiber) memverifikasi API Key via Redis Cache, lalu melakukan `XADD` event mentah ke **Redis Streams** (`events:stream`) dengan latensi ingestion sub-milidetik.
3. Background Worker (Go) mengonsumsi stream via Redis Consumer Group, melakukan batch insert idempotent (`ON CONFLICT DO NOTHING`) ke **PostgreSQL 16**.
4. Worker juga mem-publish event ke **Redis Pub/Sub** untuk disiarkan secara real-time via Server-Sent Events (SSE) ke frontend.
5. User menginspeksi metrik analitik (Volume timeline, Top Events, Sequential Funnel, Property Breakdown) dan Live Stream Tail melalui Web Dashboard (**SvelteKit 5**).

---

## 2. Arsitektur Komponen & Port Servis

| Servis / Komponen | Bahasa / Framework | Port Default | Direktori Sumber | Tanggung Jawab Utama |
| :--- | :--- | :--- | :--- | :--- |
| **API Server** | Go 1.23 + Fiber v2 + sqlc | `:8080` | `apps/api/` | Ingestion HTTP, verifikasi API Key, query analytics (Summary, Volume, Top Events, Funnel, Breakdown), Key Rotation, SSE Live Feed, CSV Export. |
| **Auth Service** | Bun + Hono + Better Auth | `:3001` | `apps/auth/` | Manajemen user/session, autentikasi web, dan private endpoint `/internal/session/introspect` (dilindungi secret constant-time `X-Internal-Auth`). |
| **Background Worker** | Go 1.23 Daemon | *Background* | `apps/api/cmd/worker/` | Konsumen Redis Stream, batch persistence ke DB, retry & dead-letter queue, TTL retention cleanup, dan relay event ke Redis Pub/Sub. |
| **Web Dashboard** | SvelteKit 5 (Runes) + Tailwind | `:5173` | `apps/web/` | UI/UX dashboard analitik, project switcher, live stream tail dengan token syntax highlighting, manajemen key, dark/light mode. |
| **TypeScript SDK** | TypeScript + Bun | N/A (lib) | `packages/sdk/` | Client library dengan auto-buffering, periodic batch flushing, retry, dan graceful shutdown. |
| **Database** | PostgreSQL 16 | `:5432` | `migrations/app/` | Penyimpanan relasional user, account, project, API key (SHA-256 hash), dan tabel event terindeks (GIN index pada JSONB payload). |
| **Cache & Broker** | Redis 7 | `:6379` | Infra container | Redis Streams (`events:stream`), Redis Pub/Sub channel per project, Cache-Aside query analytics (TTL 45 detik). |

---

## 3. Fitur Utama yang Telah Diimplementasikan & Lulus Uji

### A. Backend (`apps/api` & `migrations`)
1. **High-Throughput Ingestion & Idempotensi**:
   - Ingest batch / single event dengan SHA-256 API key caching di Redis.
   - Idempotensi menggunakan `event_id` unik dan deduping di level database.
2. **Aggregasi Analitik & Caching**:
   - Total Ingested Events & Distinct User Count (`/analytics/summary`).
   - Top Events Breakdown dengan persentase share (`/analytics/top-events`).
   - Volume Timeline per jam dan per menit (`/analytics/volume` interval `minute` & `hour`).
   - Sequential Conversion Funnel (`/analytics/funnel`).
   - JSONB Dynamic Property Breakdown (`/analytics/breakdown`) terindeks GIN.
   - Cache-Aside pattern via Redis berdurasi 45 detik dengan key invalidation otomatis.
3. **API Key Rotation Transaksional**:
   - Endpoint `POST /api/v1/projects/:projectID/rotate-key`.
   - Menjalankan transaksi SQL untuk mencabut key lama dan menerbitkan key baru secara aman.
4. **Real-time Live Tail & Export**:
   - SSE endpoint `GET /api/v1/projects/:projectID/live` streaming langsung dari Redis Pub/Sub.
   - Streaming CSV export `GET /api/v1/projects/:projectID/export` dengan chunking HTTP.
5. **Worker Reliability & Retention**:
   - Crash recovery (`XCLAIM`) untuk pending messages yang macet.
   - Dead-letter handling untuk event poison/malformed.
   - Retention policy worker untuk purge event kadaluarsa berdasarkan TTL project.

### B. Frontend (`apps/web` - SvelteKit 5)
1. **Design System "Obsidian / Slate"**:
   - Dukungan penuh **Dark Mode & Light Mode** terisolasi menggunakan CSS variables (`app.css`) dan tema persisten di `localStorage`.
   - Standardisasi Button variants: `primary`, `secondary`, `outline`, `ghost`, `danger`.
2. **Dashboard Monolith Decomposition & Anti-Race Condition**:
   - Menggunakan `AbortController` (`AbortSignal`) pada setiap query filter dan range date (`1h`, `24h`, `7d`, `30d`) untuk membatalkan request lama ketika user berpindah tab secara cepat.
   - Komponen [`FunnelVisualizer.svelte`](file:///home/agprastyo/streampulse-mvp/apps/web/src/lib/components/analytics/FunnelVisualizer.svelte): menghitung step conversion rate, overall conversion rate, dan drop-off users per step.
   - Komponen [`PropertyBreakdown.svelte`](file:///home/agprastyo/streampulse-mvp/apps/web/src/lib/components/analytics/PropertyBreakdown.svelte): agregasi property JSON dengan preset tags (`browser`, `os`, `device`, `plan`, `country`).
   - Komponen [`VolumeChart.svelte`](file:///home/agprastyo/streampulse-mvp/apps/web/src/lib/components/ui/VolumeChart.svelte): lightweight SVG area/line chart sesuai standar arsitektur `docs/07-dashboard.md §1`.
3. **Live Stream Tail**:
   - Auto-scroll / Pause / Clear buffer table.
   - Expandable row dengan [`JsonViewer.svelte`](file:///home/agprastyo/streampulse-mvp/apps/web/src/lib/components/ui/JsonViewer.svelte) yang melakukan token-level syntax coloring (keys, string, number, boolean, null).
4. **Project Switcher & Security**:
   - Dropdown switcher project pada global navbar (`apps/web/src/routes/app/+layout.svelte`).
   - Modal konfirmasi interaktif saat Sign Out (`Modal.svelte`).
   - Halaman Project Settings (`/app/projects/[projectId]/settings`) dengan peringatan bahaya rotasi key dan tampilan raw API key sekali lihat.

---

## 4. Konvensi Kualitas, Linter & Git Hooks

Repository ini memiliki **Git Pre-commit Hooks** dan **Pre-push Hooks** yang sangat ketat:
- **Backend Go**:
  - Wajib `go fmt ./...`.
  - Wajib lulus `make lint`.
  - Wajib lulus `go test ./...` dengan **minimum code coverage >= 70.0%** (saat ini berada di kisaran ~74%).
- **Frontend Web**:
  - Wajib lulus `bun run check` (0 error pada SvelteKit / TypeScript).
  - Wajib lulus `bun run build`.

> [!IMPORTANT]
> Setiap perubahan kode harus selalu lolos `bun run check` di `apps/web` dan `go fmt ./... && go test ./...` di `apps/api` sebelum commit.

---

## 5. Cara Menjalankan Project di Mesin Baru

### Langkah 1: Clone & Setup Environment
```bash
git clone git@github.com:agpprastyo/streampulse-mvp.git
cd streampulse-mvp
cp .env.example .env
```

### Langkah 2: Nyalakan Infrastruktur & Migrasi
```bash
# Pastikan Docker sudah berjalan
make infra-up
make migrate-up
```

### Langkah 3: Jalankan 4 Servis Utama (Tab Terpisah)
1. **Auth Service**:
   ```bash
   cd apps/auth && bun install && bun run src/index.ts
   ```
2. **API Backend**:
   ```bash
   cd apps/api && go run cmd/api/main.go
   ```
3. **Background Worker**:
   ```bash
   cd apps/api && go run cmd/worker/main.go
   ```
4. **Web UI**:
   ```bash
   cd apps/web && bun install && bun run dev
   ```

### Langkah 4: Seeding Data Uji (Opsional)
```bash
cd apps/api && go run cmd/seed/main.go
```

---

## 6. Lokasi File & Dokumen Penting
- Spesifikasi Desain UI: `docs/superpowers/specs/2026-10-16-dashboard-ui-revamp-design.md`
- Rencana Remediasi Standards: `docs/superpowers/plans/2026-10-16-standards-and-spec-remediation.md`
- Rencana Perbaikan TDD Multi-phase: `docs/plans/2026-10-15-streampulse-improvements-tdd-plan.md`
- Dokumentasi Aturan Dashboard: `docs/07-dashboard.md`
