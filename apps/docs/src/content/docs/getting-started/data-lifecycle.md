---
title: Siklus Hidup Data (Retensi, GDPR & Migrasi)
description: Kebijakan retensi per proyek, penghapusan/pseudonimisasi data pengguna (GDPR), impor PostHog/Mixpanel, dan optimasi storage TimescaleDB.
---

**Fase 30** (Issue #102) menambahkan manajemen siklus hidup data untuk Kinetiq self-hosted.

## Kebijakan Retensi per Proyek

Setiap proyek memiliki `retention_days` (default `90`; `0` = tanpa batas). Semua endpoint memerlukan sesi login dan akses ke proyek; endpoint tulis (`PUT`, `POST /run`) hanya untuk peran **owner/admin**. Proyek yang tidak dapat diakses mengembalikan `404`.

| Method | Endpoint | Fungsi |
| :--- | :--- | :--- |
| `GET` | `/api/v1/projects/:projectID/retention` | Baca kebijakan (`retention_days`, `enabled`) |
| `PUT` | `/api/v1/projects/:projectID/retention` | Ubah kebijakan, body `{"retention_days": 30}` |
| `GET` | `/api/v1/projects/:projectID/retention/preview` | Pratinjau jumlah event yang akan dihapus (`affected_events`, `cutoff_time`) |
| `POST` | `/api/v1/projects/:projectID/retention/run` | Eksekusi purge (`deleted_events`, `duration_ms`) |

Via CLI (butuh `DATABASE_URL`):

```bash
kinetiq retention preview --project-id <uuid>
kinetiq retention run --project-id <uuid>   # satu proyek
kinetiq retention run                       # sweep semua proyek
```

> [!IMPORTANT]
> Purge tidak berjalan otomatis. Jadwalkan `kinetiq retention run` via cron/systemd timer (mis. harian). Selalu jalankan `preview` terlebih dahulu — penghapusan bersifat permanen.

## Penghapusan Data Pengguna (GDPR)

```http
DELETE /api/v1/projects/:projectID/compliance/users/:distinctID?mode=delete
```

| `mode` | Perilaku |
| :--- | :--- |
| `delete` (default) | Hard delete seluruh event milik `distinct_id` |
| `pseudonymize` | Ganti `distinct_id` dengan pseudonim; agregat analitik tetap utuh (`pseudonym_id` dikembalikan) |

Hanya owner/admin proyek. Setiap eksekusi dicatat di [Audit Trail](/security/audit-trail/) beserta aktor, IP, dan user-agent. Respons memuat `affected_rows`.

## Migrasi dari PostHog / Mixpanel

```bash
kinetiq import posthog events.jsonl --dry-run
kinetiq import mixpanel export.jsonl --project-id <uuid>
```

- Input JSONL (satu event per baris); field dipetakan ke skema standar Kinetiq.
- `--dry-run` hanya mem-parse dan menghitung tanpa koneksi database; tanpa dry-run `--project-id` wajib.
- Insert batch 500 baris dengan `ON CONFLICT (project_id, event_id) DO NOTHING` sehingga impor ulang aman (idempoten). Ringkasan: `Total Read`, `Imported`, `Skipped`, `Errors`.

## Optimasi Storage

- Migrasi Fase 30 mengaktifkan kompresi TimescaleDB pada `events` (segment by `project_id, event_name`) dengan policy kompresi chunk > 30 hari, bila ekstensi `timescaledb` tersedia; serta indeks `idx_events_project_occurred_retention`.
- Vacuum manual:

```bash
kinetiq vacuum            # VACUUM events
kinetiq vacuum --analyze  # VACUUM ANALYZE events
```
