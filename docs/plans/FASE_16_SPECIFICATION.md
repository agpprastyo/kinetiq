# Technical Specification: Fase 16 — Ingestion Intelligence: Client Fingerprinting & Geo-IP / Device Breakdown

## 1. Executive Summary & Objective

Saat ini, developer yang mengintegrasikan Kinetiq SDK harus mengirimkan properti kustom secara manual (misal browser, sistem operasi, negara) jika mereka ingin memfilter analitik berdasarkan demografi. Pendekatan manual ini menambah ukuran payload di sisi klien dan rentan tidak konsisten.

**Tujuan Fase 16**:
1. **Server-Side Ingestion Enrichment**:
   - Secara otomatis mendeteksi informasi Geo-IP (Negara dan Kota) berdasarkan IP request klien (dengan tetap menjaga kepatuhan privasi/GDPR: alamat IP mentah tidak disimpan permanen di database).
   - Melakukan parsing otomatis `User-Agent` HTTP header untuk mengekstrak jenis perangkat (*Desktop*, *Mobile*, *Tablet*), Sistem Operasi (*macOS*, *Windows*, *Linux*, *iOS*, *Android*), dan Browser (*Chrome*, *Safari*, *Firefox*, *Edge*).
   - Menginjeksi properti terstandarisasi ke dalam JSON `properties` event:
     - `$geo_country`: Kode negara ISO-2 (misal `"ID"`, `"US"`, `"SG"`).
     - `$geo_city`: Nama kota (misal `"Jakarta"`, `"Singapore"`).
     - `$device_type`: `"desktop" | "mobile" | "tablet" | "bot"`.
     - `$os`: `"macOS" | "Windows" | "Linux" | "iOS" | "Android" | "unknown"`.
     - `$browser`: `"Chrome" | "Safari" | "Firefox" | "Edge" | "other"`.
2. **Demographic & Device Analytics Widgets (`apps/web`)**:
   - Menambahkan visualisasi Donut & Bar Chart distribusi Perangkat (*Device Breakdown*) dan Top Negara (*Geographic Heat/List*) pada dashboard proyek (`/app/projects/[projectId]`).

---

## 2. Analisis Arsitektur & Perubahan Teknis (To-Be Architecture)

### Komponen 1: Enrichment Engine Middleware (`apps/api/internal/ingestion`)
- **Package**: `apps/api/internal/ingestion/`
- **File Baru**:
  - `enricher.go`: Interface `Enricher`
    ```go
    type ClientMetadata struct {
        Country    string
        City       string
        DeviceType string
        OS         string
        Browser    string
    }

    type Enricher interface {
        Enrich(clientIP, userAgent string) ClientMetadata
    }
    ```
  - **Parsing Ringan & Cepat (Zero-CGo / Memory Efficient)**:
    - Geo-IP: Menggunakan lookup database mmdb lokal (GeoLite2-Country/City) atau header edge CDN standar (misal `CF-IPCountry`, `X-Forwarded-For`).
    - User-Agent: Fast string scanner untuk mengenali signature token umum tanpa alokasi regex berat di setiap request.
- **Injeksi ke Event Properties (`handler.go` / `service.go`)**:
  - Sebelum `EnqueueEvents` mengirim payload ke Redis Stream, jika properti `$geo_country` atau `$device_type` belum diisi secara eksplisit oleh klien, enricher akan mengisinya otomatis:
    ```go
    if _, exists := evt.Properties["$geo_country"]; !exists && meta.Country != "" {
        evt.Properties["$geo_country"] = meta.Country
    }
    if _, exists := evt.Properties["$device_type"]; !exists && meta.DeviceType != "" {
        evt.Properties["$device_type"] = meta.DeviceType
    }
    if _, exists := evt.Properties["$os"]; !exists && meta.OS != "" {
        evt.Properties["$os"] = meta.OS
    }
    if _, exists := evt.Properties["$browser"]; !exists && meta.Browser != "" {
        evt.Properties["$browser"] = meta.Browser
    }
    ```

---

### Komponen 2: Backend Aggregation Endpoints (`apps/api/internal/analytics`)
- **Endpoints Baru**:
  1. `GET /api/v1/projects/:projectId/analytics/breakdown/devices`
     - Kueri SQL:
       ```sql
       SELECT 
           COALESCE(properties->>'$device_type', 'unknown') AS device_type,
           COUNT(*) AS count
       FROM events
       WHERE project_id = $1 AND occurred_at >= NOW() - INTERVAL '30 days'
       GROUP BY device_type
       ORDER BY count DESC;
       ```
  2. `GET /api/v1/projects/:projectId/analytics/breakdown/geo`
     - Kueri SQL:
       ```sql
       SELECT 
           COALESCE(properties->>'$geo_country', 'unknown') AS country_code,
           COUNT(*) AS count
       FROM events
       WHERE project_id = $1 AND occurred_at >= NOW() - INTERVAL '30 days'
       GROUP BY country_code
       ORDER BY count DESC
       LIMIT 10;
       ```

---

### Komponen 3: Frontend Dashboard Bento Widgets (`apps/web`)
- **Lokasi**: [`apps/web/src/routes/app/projects/[projectId]/+page.svelte`](file:///home/agprastyo/orca/workspaces/streampulse-mvp/project-manager/apps/web/src/routes/app/projects/[projectId]/+page.svelte)
- **Komponen Visual**:
  1. **Device Breakdown Card**: Visual donat / progress bar persentase Desktop vs Mobile vs Tablet.
  2. **Top Locations Card**: Daftar bendera/negara dengan persentase volume traffic terbesar.

---

## 3. Acceptance Criteria & Quality Gates

### Backend (`apps/api`):
- [ ] Unit test `TestEnricher_ParseUserAgent`:
  - Akurat mendeteksi Desktop (Chrome/macOS, Windows/Edge, Linux/Firefox) dan Mobile (iOS/Safari, Android/Chrome).
- [ ] Unit test `TestEnricher_GeoIPLookup`:
  - Akurat mendeteksi kode negara dari header proxy `CF-IPCountry` atau remote IP lookup.
- [ ] Privasi terjamin: IP mentah remote klien tidak disimpan di kolom database manapun.
- [ ] Integration test: Event yang di-ingest via `POST /api/v1/ingest` otomatis memiliki properti `$device_type`, `$os`, `$browser`, dan `$geo_country`.
- [ ] Seluruh unit test Golang lulus: `go test ./internal/ingestion/... ./internal/analytics/...`.

### Frontend (`apps/web`):
- [ ] Tampilan card Device Breakdown dan Top Countries muncul di dashboard overview proyek.
- [ ] Validasi build dan type check lulus: `bun run check && bun run build`.
