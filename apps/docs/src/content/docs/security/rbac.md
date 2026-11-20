---
title: Multi-Tenant RBAC & Peran
description: Matriks hak akses berbasis peran (RBAC) pada tingkat Workspace dan Proyek.
---

Kinetiq menerapkan kontrol akses bertingkat:

| Peran (*Role*) | Akses Analitik | Buat/Edit Project | Kelola Anggota Tim | Rotasi API Key | Hapus Workspace |
| :--- | :---: | :---: | :---: | :---: | :---: |
| **Owner** | ✅ | ✅ | ✅ | ✅ | ✅ |
| **Admin** | ✅ | ✅ | ✅ | ✅ | ❌ |
| **Member** | ✅ | ✅ | ❌ | ❌ | ❌ |
| **Viewer** | ✅ | ❌ | ❌ | ❌ | ❌ |
