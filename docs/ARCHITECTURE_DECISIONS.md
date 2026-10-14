# Architectural Decisions & Technical Updates

Dokumen ini mencatat keputusan arsitektur dan perubahan teknis yang telah diterapkan pada StreamPulse MVP.

## 1. Database Migrations (golang-migrate)
- **Keputusan**: Migrasi skema database aplikasi dikelola menggunakan `golang-migrate` dengan file berpasangan `.up.sql` dan `.down.sql` di `migrations/app/`.
- **Status Recording**: State versi migrasi tercatat secara persisten di tabel `schema_migrations` pada PostgreSQL (`version`, `dirty`).
- **Commands**:
  - `make migrate-up`: Menjalankan semua migrasi pending.
  - `make migrate-down`: Me-rollback migrasi terakhir.

## 2. Type-Safe SQL (sqlc)
- **Keputusan**: Menggunakan `sqlc` v2 dengan engine PostgreSQL (`pgx/v5`).
- **Direktori**:
  - SQL Source queries: `apps/api/db/query/`
  - Generated Go code: `apps/api/db/sqlc/`
- **Aturan**: Query tidak lagi ditulis sebagai string SQL manual di Go repository, melainkan di-generate langsung oleh `sqlc` (`make generate`).

## 3. Dependency Injection di Go API
- **Keputusan**: Mengadopsi arsitektur berbasis Dependency Injection / Clean Seams:
  - `Repository` Interface (`internal/project/repository.go`) mengabstraksi queries `sqlc`.
  - `Service` Interface (`internal/project/service.go`) menangani validasi business rule (misal: batas panjang nama project, validasi whitespace).
  - `Handler` (`internal/project/handler.go`) menangani HTTP parsing & response Fiber.
  - `Container` (`internal/app/container.go`) memusatkan inisialisasi koneksi database, HTTP clients, services, dan handlers.

## 4. Auth Service: Drizzle ORM
- **Keputusan**: `apps/auth` menggunakan `@better-auth/drizzle-adapter` dan `drizzle-orm` (PostgreSQL driver).
- **Skema**: Skema TypeScript terdefinisi di `apps/auth/src/db/schema.ts` (`user`, `session`, `account`, `verification`).

## 5. API Documentation & Swagger (OpenAPI)
- **Go API**:
  - Menggunakan `swaggo/swag` dan `@gofiber/swagger`.
  - Anotasi Swagger ditambahkan pada handler.
  - Swagger UI dapat diakses di: `http://localhost:8080/swagger/index.html`.
- **Hono Auth Service**:
  - Menggunakan `@hono/swagger-ui`.
  - Endpoint OpenAPI JSON tersedia di `/swagger.json`.
  - Swagger UI dapat diakses di: `http://localhost:3001/docs`.

## 6. Test Strategy & Coverage Expansion
- **Unit Tests**:
  - Validasi business logic: batas karakter nama project, empty name rejection, entropi & hashing raw API key.
- **Component Tests**:
  - In-process HTTP testing (Fiber `app.Test()` & Bun `app.request()`).
  - Menangani error cases: duplicate email signup conflict (`400/422`), login dengan password salah (`400/401`), malformed JSON body (`400`), swagger endpoint availability.
  - Cross-user data isolation (User A vs User B) mengembalikan `404 Not Found` untuk mencegah existence leakage.
