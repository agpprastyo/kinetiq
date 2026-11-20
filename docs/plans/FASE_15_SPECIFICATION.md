# Technical Specification: Fase 15 — Deep Product Analytics: User Explorer & Activity Timeline View

## 1. Executive Summary & Objective

Saat ini, Kinetiq menyediakan agregasi tingkat makro (Total Events, Top Events, Funnel Conversion, Cohort Retention Heatmap, dan Custom Insights). Namun, tim produk, customer success, dan tim support memerlukan visibilitas tingkat mikro (360-degree user level view) untuk:
1. Memahami alur perjalanan spesifik dari seorang pengguna (*user journey*).
2. Melakukan audit bug atau komplain pelanggan (*"Mengapa transaksi user X gagal kemarin?"*).
3. Mengidentifikasi akun bernilai tinggi (*Power Users*) berdasarkan aktivitas dan atribut profil.

**Tujuan Fase 15**:
- **User Directory Explorer (`/app/projects/[projectId]/users`)**:
  - Daftar seluruh pengunjung/pengguna yang teridentifikasi via `distinct_id`.
  - Pencarian instan berdasarkan `distinct_id`, email, atau properti identitas.
  - Ringkasan metrik per-user: Total Events, First Seen (tanggal pertama), Last Active (tanggal terakhir).
- **Vertical Interactive Activity Timeline**:
  - Tampilan kronologis vertikal dari semua event yang dilakukan oleh user terpilih.
  - Drawer inspeksi JSON payload properties lengkap untuk setiap event.

---

## 2. Analisis Arsitektur & Perubahan Teknis (To-Be Architecture)

### Komponen 1: Database Optimization & Indexing (`migrations/app/`)
Untuk memastikan query direktori user cepat pada tabel `events` yang besar:
```sql
-- Migration: 000018_add_distinct_id_indexing.up.sql
CREATE INDEX IF NOT EXISTS idx_events_project_distinct_occurred
ON events (project_id, distinct_id, occurred_at DESC)
WHERE distinct_id IS NOT NULL;
```

---

### Komponen 2: Backend User Analytics Engine (`apps/api/internal/analytics`)
- **Package**: `apps/api/internal/analytics/`
- **Model Baru** (`models.go`):
  ```go
  type UserSummary struct {
      DistinctID  string                 `json:"distinct_id"`
      TotalEvents int64                  `json:"total_events"`
      FirstSeen   time.Time              `json:"first_seen"`
      LastActive  time.Time              `json:"last_active"`
      Properties  map[string]interface{} `json:"properties,omitempty"` // aggregated latest user properties
  }

  type UserActivityEvent struct {
      EventID    string                 `json:"event_id"`
      EventName  string                 `json:"event_name"`
      OccurredAt time.Time              `json:"occurred_at"`
      Properties map[string]interface{} `json:"properties"`
  }
  ```

- **Endpoints REST API Baru**:
  1. `GET /api/v1/projects/:projectId/analytics/users`
     - Query params: `search` (string), `limit` (default 50), `offset` (default 0).
     - Query SQL (efisien dengan pagination):
       ```sql
       SELECT 
           distinct_id,
           COUNT(*) AS total_events,
           MIN(occurred_at) AS first_seen,
           MAX(occurred_at) AS last_active
       FROM events
       WHERE project_id = $1 AND distinct_id IS NOT NULL
         AND ($2 = '' OR distinct_id ILIKE '%' || $2 || '%')
       GROUP BY distinct_id
       ORDER BY MAX(occurred_at) DESC
       LIMIT $3 OFFSET $4;
       ```
  2. `GET /api/v1/projects/:projectId/analytics/users/:distinctId/timeline`
     - Query params: `limit` (default 100), `before` (cursor pagination opsional).
     - Query SQL:
       ```sql
       SELECT event_id, event_name, occurred_at, properties
       FROM events
       WHERE project_id = $1 AND distinct_id = $2
       ORDER BY occurred_at DESC
       LIMIT $3;
       ```

---

### Komponen 3: Frontend User Explorer UI (`apps/web`)
- **Rute Baru**:
  - `apps/web/src/routes/app/projects/[projectId]/users/+page.svelte`
- **Fitur UI**:
  1. **User Table Directory**:
     - Kolom: Distinct ID / User Identifier, Total Events (pill badge), First Seen (relative time), Last Active (relative time).
     - Search bar dengan *debounced input* untuk mencari user tertentu.
  2. **Slide-over Drawer / Timeline View**:
     - Saat baris user diklik, buka side drawer atau sub-view yang menampilkan **Activity Timeline**.
     - Desain visual: Garis vertikal dengan dot berwarna sesuai event (misal `signup` = hijau, `purchase` = amber, `pageview` = biru).
     - Kemampuan klik event pada timeline untuk membuka payload JSON viewer.

---

## 3. Acceptance Criteria & Quality Gates

### Backend (`apps/api`):
- [ ] File migrasi database `000018_add_distinct_id_indexing.up.sql` dan `.down.sql` dibuat dengan benar.
- [ ] Unit & Seam test `TestAnalytics_ListUsers`:
  - Mengembalikan daftar user unik dengan agregasi `total_events`, `first_seen`, dan `last_active` yang akurat.
  - Mendukung filter pencarian substring `distinct_id`.
- [ ] Unit & Seam test `TestAnalytics_UserTimeline`:
  - Mengembalikan riwayat aktivitas event kronologis terurut dari yang terbaru untuk user tertentu.
- [ ] Seluruh unit test Golang lulus: `go test ./internal/analytics/...`.

### Frontend (`apps/web`):
- [ ] Rute `/app/projects/[projectId]/users` berfungsi dan terhubung dengan API backend.
- [ ] Timeline vertikal menampilkan event terurut dengan drawer JSON viewer payload properties.
- [ ] Navigasi "Users" ditambahkan ke sub-navigasi proyek dashboard.
- [ ] Validasi build dan type check lulus: `bun run check && bun run build`.
