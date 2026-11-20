---
title: Upgrade In-Place (kinetiq upgrade)
description: Menjalankan upgrade self-hosted yang aman dengan snapshot pra-migrasi, dry-run, verifikasi kesehatan, dan rollback otomatis.
---

Perintah **`kinetiq upgrade`** menerapkan migrasi database tertunda (`migrations/app/*.up.sql`) secara aman pada instalasi self-hosted yang sudah berjalan (Issue #145).

```bash
kinetiq upgrade [--dry-run] [--skip-health]
```

Jalankan dari **root repositori** (path migrasi `migrations/app`, `CHANGELOG.md`, dan `kinetiq-snapshots/` bersifat tetap relatif terhadap direktori kerja).

| Flag / Env | Keterangan |
| :--- | :--- |
| `--dry-run` | Hanya menampilkan versi saat ini, target, release notes, dan migrasi yang akan dijalankan. **Tidak** membuat snapshot dan tidak mengubah apa pun |
| `--skip-health` | Lewati verifikasi `/healthz` dan `/readyz` setelah migrasi |
| `DATABASE_URL` | Wajib. Database yang di-upgrade |
| `API_BASE_URL` | URL API untuk health check (default `http://localhost:8080`) |

---

## Alur Eksekusi

1. **Baca versi** skema saat ini dari `schema_migrations`. Jika `dirty`, proses berhenti dan meminta perbaikan manual (`migrate force <version>`). Jika versi database lebih baru dari target, upgrade ditolak (tanpa downgrade).
2. **Tampilkan** versi saat ini vs target (jumlah migrasi tertunda) dan potongan release notes terbaru dari `CHANGELOG.md`. Bila tidak ada migrasi tertunda: `Already up to date.`
3. **Dry-run** berhenti di sini dengan daftar migrasi yang akan diterapkan.
4. **Snapshot pra-migrasi**: `pg_dump -Fc` ke `kinetiq-snapshots/pre-upgrade-<YYYYMMDD-HHMMSS>/db.dump` plus salinan `.env` (izin `0600`; direktori `0700`). Jika snapshot gagal, upgrade dibatalkan sebelum ada perubahan. `pg_dump` dicari pada path sistem tetap (`/usr/bin`, `/usr/local/bin`, `/opt/homebrew/bin`, `/usr/lib/postgresql/15|16/bin`), bukan `PATH`.
5. **Terapkan migrasi** berurutan; setiap migrasi menandai `dirty` lalu bersih setelah sukses.
6. **Verifikasi kesehatan**: polling `/healthz` dan `/readyz` hingga HTTP `200` (10 percobaan, jeda 3 detik).
7. Sukses: `Upgrade complete: schema <lama> -> <baru>.`

## Rollback

Jika migrasi atau health check gagal, runner otomatis menjalankan file `*.down.sql` untuk migrasi yang sudah diterapkan (urutan terbalik) dan mengembalikan versi skema. Jika sebuah migrasi tidak punya file down, rollback otomatis berhenti dan Anda diminta restore dari snapshot. Perintah restore penuh selalu dicetak:

```bash
pg_restore --clean --if-exists -d "$DATABASE_URL" kinetiq-snapshots/pre-upgrade-<timestamp>/db.dump
```

> [!CAUTION]
> `pg_restore --clean` menghapus objek yang ada sebelum memulihkan. Pastikan target benar dan hentikan API/worker terlebih dahulu.

> [!TIP]
> Selalu jalankan `kinetiq upgrade --dry-run` dahulu. Simpan `kinetiq-snapshots/` di luar repositori git (berisi dump database dan `.env`).
