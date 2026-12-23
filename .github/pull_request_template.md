## 📌 Summary / Overview
<!-- Berikan ringkasan singkat perubahan dan tujuan teknis dari PR ini -->

## 🎯 Milestone / Ticket
- Related Issue/Discussion: Refs #

## 🧱 Seams & Architectural Impact
- **Seam Under Test**: <!-- Tentukan boundary yang diuji (misal: HTTP Handler, Queue Consumer, DB Repository) -->
  - *Catches*: <!-- Apa yang berhasil dicegah/ditangkap oleh test di seam ini -->
  - *Misses*: <!-- Batasan luar yang tidak dicakup oleh seam ini -->
- **Database Migrations**: [ ] Yes / [ ] No (Version: `00000X_...`)
- **Breaking Changes / Contract Update**: [ ] Yes / [ ] No

## 🧪 Testing Matrix & Verification
Sesuai standar TDD (*Red-Green Loop*), verifikasi berikut telah dijalankan:

- [ ] **Unit Tests (`make test-unit`)**: Menguji isolated business logic & edge cases.
- [ ] **Component Tests (`make test-component`)**: Menguji HTTP handler, DB persistence, & Redis.
- [ ] **Web Tests (`make test-web`)**: Menguji frontend (`apps/web/tests`).
- [ ] **SDK Tests (`make test-sdk`)**: Menguji client SDK (`packages/sdk/tests`).
- [ ] **Coverage Gate (`make test-coverage`)**: Memenuhi ambang batas minimal coverage (>= 70%).
- [ ] **Linter & Formatting (`make lint`)**: Lolos `go vet`, `gofmt`, dan TypeScript typecheck.

### 📸 Test & Verification Evidence
```bash
# Tempelkan bukti output ringkas 'make test' atau screenshot jika ada
```

## 🔍 Observability & Traceability Checklist
- [ ] Log menggunakan structured logger (`log/slog`) dengan `trace_id` & `request_id`.
- [ ] **Security**: Tidak ada password, Better Auth token/cookie, atau raw API key (`tlk_live_...`) yang tercatat di log.
- [ ] Error response mengikuti format standar: `{"success": false, "error": {...}}`.

## 🧹 Code Quality & Maintainability
- [ ] **Need Check**: Perubahan langsung menjawab scope issue tanpa kode spekulatif, dead code, atau tambal sulam (*band-aid*).
- [ ] **Boy Scout Rule**: <!-- Sebutkan apa yang disederhanakan, dirapikan, atau di-refactor pada file yang disentuh (atau tulis N/A jika file baru) -->
- [ ] **Behavioral Tests**: Logic/helper diuji berdasarkan perilaku (*input -> output / state transitions*), bukan sekadar string matching.
- [ ] **File Size Guard**: Jika menyentuh file >500 LOC, pertimbangkan ekstraksi komponen/modul/helper yang kohesif.

## 🚀 Deployment / Migration Notes (Ops)
<!-- Catatan khusus jika ada env var baru di .env.example atau langkah migrasi -->

## 📌 Branch & PR Conventions (Wajib)
- Branch name: `feat/<issue-num>-<slug>` / `fix/<issue-num>-<slug>` / `docs/<issue-num>-<slug>` / `ci/<issue-num>-<slug>`.
- Satu PR = satu issue. Hindari PR yang menyentuh banyak issue sekaligus.
- PR title mengikuti semantic commit: `feat(scope): ...`, `fix(scope): ...`, `docs(scope): ...`, `ci(scope): ...`.
- PR body WAJIB mereferensikan issue via `Refs #<issue_number>` (bukan `Closes`/`Resolves`, agar issue tetap OPEN untuk QA & Docs).
- Lihat `docs/MULTI_AGENT_STANDARDS.md` (section Branch Naming & PR Conventions) untuk detail.
