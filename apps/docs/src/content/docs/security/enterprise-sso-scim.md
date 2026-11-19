---
title: Enterprise Authentication (SSO SAML/OIDC, LDAP & SCIM 2.0)
description: Fondasi autentikasi enterprise self-hosted untuk SSO (SAML 2.0, OIDC, LDAP), mode SSO-only, dan provisioning pengguna SCIM 2.0.
---

**Enterprise Authentication** (Fase 29) memperkenalkan fondasi plugin autentikasi enterprise pada layanan `apps/auth` bagi deployment self-hosted yang memerlukan integrasi Identity Provider (IdP) terpusat seperti Okta, Microsoft Entra ID (Azure AD), Google Workspace, maupun Active Directory / LDAP.

---

## Konfigurasi SSO (`apps/auth/src/sso-plugins.ts`)

Modul `sso-plugins.ts` menyediakan helper konfigurasi berbasis environment variable untuk mengaktifkan dan menegakkan kebijakan SSO:

| Variabel Environment | Nilai Valid | Default | Keterangan |
| :--- | :--- | :--- | :--- |
| `SSO_ENABLED` | `true` \| `false` | `false` | Mengaktifkan plugin autentikasi enterprise SSO |
| `SSO_PROVIDER` | `saml` \| `oidc` \| `ldap` | `null` | Memilih protokol penyedia identitas aktif |
| `SSO_ONLY` | `true` \| `false` | `false` | Menegakkan mode *SSO-only* (menonaktifkan login kata sandi lokal) |

### API Internal (`sso-plugins.ts`)
- **`getSSOConfig(): SSOConfig`**: Mengembalikan objek `{ enabled: boolean, provider: "saml" | "oidc" | "ldap" | null }`.
- **`enforceSSOOnly(): boolean`**: Mengembalikan `true` apabila `SSO_ONLY="true"`, digunakan oleh lapisan autentikasi untuk memaksa alur login melalui IdP.

---

## Provisioning SCIM 2.0 (`apps/auth/src/scim.ts`)

Modul `scim.ts` menyediakan sub-router Hono standar SCIM 2.0 untuk sinkronisasi direktori pengguna dan grup secara otomatis dari IdP enterprise:

| Method | Endpoint | Keterangan |
| :--- | :--- | :--- |
| `GET` | `/Users` | Mengambil daftar pengguna ter-provision (`totalResults`, `Resources`) |
| `POST` | `/Users` | Membuat entri pengguna baru (`201 Created` dengan UUID) |
| `PATCH` | `/Users/:id` | Memperbarui atribut atau menonaktifkan pengguna berdasarkan `id` |
| `GET` | `/Groups` | Mengambil daftar grup ter-provision (`totalResults`, `Resources`) |

> [!NOTE]
> Implementasi Fase 29 saat ini menyediakan fondasi konfigurasi SSO (`sso-plugins.ts`) dan endpoint stub SCIM 2.0 (`scim.ts`) yang siap diikatkan dengan adapter IdP spesifik organisasi (SAML metadata / OIDC discovery / LDAP bind DN) pada deployment self-hosted enterprise.
