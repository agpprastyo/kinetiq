---
title: Setup Wizard Pertama (/setup)
description: Inisialisasi instance self-hosted baru — superadmin pertama, workspace default, App URL, dan timezone — lewat wizard /setup.
---

Pada instance yang baru dipasang, Kinetiq menampilkan wizard **`/setup`** (Issue #144) untuk membuat akun superadmin dan workspace pertama tanpa seed manual.

## Alur Wizard

1. **Welcome & preflight** — memeriksa `GET /api/v1/setup/status` di Auth service. Jika Auth tidak dapat dihubungi, wizard menampilkan pesan dan tombol coba lagi.
2. **Akun Superadmin** — nama, email, password (12–128 karakter).
3. **Konfigurasi dasar** — nama workspace, App URL (http/https; default origin browser), timezone IANA (default timezone browser).

Setelah submit, user dibuat sebagai platform staff `superadmin` (email terverifikasi), workspace dibuat dengan user sebagai `owner`, dan sesi login langsung aktif.

## Redirect Otomatis

- Instance belum di-setup: akses `/login` atau `/app` dialihkan ke `/setup`.
- Instance sudah di-setup: akses `/setup` dialihkan ke `/login`.
- Jika status tidak dapat ditentukan (error jaringan), login **tidak** diblokir.

## API (Auth Service)

| Method | Endpoint | Respons |
| :--- | :--- | :--- |
| `GET` | `/api/v1/setup/status` | `{"initialized": bool, "is_setup_completed": bool}` |
| `POST` | `/api/v1/setup` | `201` sukses · `400` input tidak valid · `403` sudah di-setup |

Body `POST`:

```json
{
  "name": "Admin",
  "email": "admin@example.com",
  "password": "a-long-secure-password",
  "workspaceName": "Acme Inc.",
  "appUrl": "https://analytics.example.com",
  "timezone": "Asia/Jakarta"
}
```

> [!IMPORTANT]
> Instance dianggap **sudah di-setup segera setelah ada satu user** di database; sejak itu `POST /api/v1/setup` selalu `403`. Permintaan setup bersamaan diserialisasi dengan PostgreSQL advisory lock sehingga hanya satu superadmin yang dapat dibuat. Selesaikan wizard segera setelah instalasi, sebelum instance diekspos ke jaringan publik.
