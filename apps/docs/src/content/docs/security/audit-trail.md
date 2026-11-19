---
title: Workspace Audit Trail & Activity Logs
description: Jejak audit append-only tingkat workspace untuk kepatuhan enterprise (SOC2/ISO27001) dengan kontrol akses RBAC ketat.
---

**Workspace Audit Trail** (Fase 18) menyediakan log aktivitas bersifat *append-only* untuk mencatat setiap aksi administratif penting di dalam workspace, seperti pembuatan/penghapusan proyek, rotasi API key, pembersihan event, dan perubahan konfigurasi kritis.

---

## Struktur Data Audit (`workspace_audit_logs`)

Setiap entri audit (`apps/api/internal/compliance/models.go`) merekam metadata forensik lengkap:

| Field | Keterangan |
| :--- | :--- |
| `id` | UUID unik catatan audit |
| `workspace_id` | ID workspace pemilik catatan |
| `project_id` | ID proyek terkait (opsional) |
| `actor_id`, `actor_name`, `actor_email` | Identitas pengguna yang mengeksekusi aksi |
| `action` | Nama aksi yang dijalankan (mis. `project.create`, `api_key.rotate`) |
| `target_type`, `target_id` | Tipe dan ID objek yang terdampak |
| `metadata` | Objek JSON detail perubahan |
| `ip_address`, `user_agent` | Konteks jaringan dan klien pemanggil |
| `created_at` | Timestamp pencatatan (UTC) |

---

## Kontrol Akses (RBAC)

Akses terhadap audit log workspace dibatasi secara ketat pada sisi server (`apps/api/internal/compliance/handler.go`):

- Hanya peran **`owner`**, **`admin`**, **`superadmin`**, atau **platform staff** yang diizinkan membaca audit log.
- Pengguna dengan peran `member` atau `viewer` akan otomatis ditolak dengan status **`403 Forbidden`**.

---

## Dashboard & REST API

Komponen **`WorkspaceAuditSection`** tersedia langsung di halaman pengaturan workspace (`/app/settings`), mendukung filter berdasarkan `action`, `target_type`, pencarian teks (`search`), dan paginasi.

### Query Audit Logs

```http
GET /api/v1/workspace/audit-logs?workspace_id=&project_id=&action=&target_type=&search=&page=1&limit=50
```

| Parameter Query | Default | Keterangan |
| :--- | :--- | :--- |
| `workspace_id` | ID user aktif | ID workspace target |
| `project_id` | — | Filter berdasarkan UUID proyek tertentu |
| `action` | — | Filter berdasarkan nama aksi |
| `target_type` | — | Filter berdasarkan tipe target |
| `search` | — | Pencarian bebas pada entri audit |
| `page` / `limit` | `1` / `50` | Kontrol paginasi hasil |
