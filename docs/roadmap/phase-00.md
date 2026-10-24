## ✅ Fase 0: Core UX Remediation, Bento Dashboard Redesign & Project Settings Overhaul *(100% SELESAI)*



- [x] **1. Redesign Dashboard Bergaya "Quixotic" Soft-Emerald Bento UI** (`apps/web/src/routes/app/+layout.svelte`, `apps/web/src/routes/app/projects/[projectId]/+page.svelte`) + Glassmorphism Topbar saat di-scroll + Bahasa UI ramah pengguna umum.
- [x] **2. Reformasi Shadow & Keseimbangan Layout 12-Kolom (Anti-Bolong di Kanan)** (`apps/web/src/app.css`)
- [x] **3. Arsitektur Navigasi & Settings 3-Tier (Workspace vs Project vs Personal Account)**
- [x] **4. Reactive Profile Store, Default Profile Picture & Interactive Pre-Upload Image Cropper** (`apps/web/src/lib/user.svelte.ts`, `apps/web/src/routes/app/profile/+page.svelte`)
- [x] **5. Validasi Nama Project Unik & Perbaikan `/app/projects/new`** (`migrations/app/000006_phase0_project_settings_and_multi_keys.up.sql`)
- [x] **6. Overhaul Project Settings (`/app/projects/[projectId]/settings`) & Sanitasi Error Server** (`apps/web/src/lib/api.ts`, `apps/api/internal/project/handler.go`)
- [x] **7. Redesign Halaman Autentikasi Anti-AI-Slop** (`apps/web/src/lib/components/ui/AuthShell.svelte`, `/login`, `/signup`, `/forgot-password`) dengan SVG resmi Google/GitHub dan *syntax highlighting* ala Carbon.sh yang mengikuti tema Terang & Gelap.

---

