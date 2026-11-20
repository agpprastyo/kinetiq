# Kinetiq — Dashboard Redesign & Core UX Remediation System Design

Dokumen ini merinci **System Design (UI/UX, Skema Database, dan Kontrak API)** untuk merombak dashboard **Kinetiq** mengikuti referensi desain *Soft-Emerald Bento UI ("Quixotic" style)* serta menyelesaikan 6 poin perbaikan fundamental sebelum rilis publik.

---

## 1. Bedah Visual & Design System Baru ("Kinetiq Emerald Bento")

Kita beralih dari gaya *Dark Cyberpunk/Heavy Border* ke gaya **Clean Bento Soft-Emerald** yang terasa jauh lebih ringan, modern, dan kelas bisnis (B2B SaaS).

### A. Palet Warna & Token CSS (`apps/web/src/app.css`)

| Token | Light Mode (Default Sesuai Referensi) | Dark Mode (Harmonis) | Kegunaan |
| :--- | :--- | :--- | :--- |
| `--bg-canvas` | `#EEF1F4` *(Soft Cool Alabaster)* | `#0B110E` *(Deep Obsidian Forest)* | Latar belakang utama halaman di luar kartu |
| `--bg-surface` | `#FFFFFF` *(Pure Crisp White)* | `#121A16` *(Elevated Dark Pine)* | Permukaan kartu Bento, Topbar pill, dan Sidebar dock |
| `--bg-surface-muted` | `#F5F7F9` *(Subtle Pill Background)* | `#18231E` *(Muted Surface)* | Background tab kapsul, input field, dan bar tabel |
| `--primary-brand` | `#127852` *(Rich Forest Emerald)* | `#10B981` *(Vibrant Emerald)* | Kartu utama (Hero Card), bar aktif, tombol utama, dot aktif |
| `--primary-sage` | `#94C2AF` *(Soft Sage Green)* | `#2D5A47` *(Muted Sage)* | Bar chart non-aktif (dengan tekstur garis diagonal halus) |
| `--primary-tint` | `#E6F4EE` *(Mint Tint)* | `rgba(16, 185, 129, 0.12)` | Badge persentase naik (`+12.8%`), latar ikon |
| `--text-primary` | `#111827` *(Charcoal Black)* | `#F8FAFC` | Angka metrik utama, judul kartu, sapaan `"Welcome Back,"` |
| `--text-secondary` | `#6B7280` *(Neutral Slate)* | `#94A3B8` | Nama user di sapaan, label tabel, navigasi non-aktif |
| `--border-subtle` | `rgba(15, 23, 42, 0.05)` | `rgba(255, 255, 255, 0.06)` | Border ekstra tipis (mengandalkan kontras surface) |

### B. Reformasi Shadow (Mengatasi Masalah #3: Shadow Terlalu Tebal)
Seluruh class `shadow-xl`, `shadow-lg`, dan neon glow `shadow-[0_0_20px_...]` di `Button.svelte`, `+layout.svelte`, dan `+page.svelte` dihapus dan diganti dengan 3 level **Ambient Diffused Shadow** yang sangat lembut:
- `--shadow-bento`: `0 2px 10px -2px rgba(15, 23, 42, 0.03), 0 1px 3px -1px rgba(15, 23, 42, 0.02)` (untuk semua kartu Bento).
- `--shadow-pill`: `0 1px 4px rgba(15, 23, 42, 0.04)` (untuk tombol kapsul & nav bar).
- `--shadow-dropdown`: `0 10px 25px -4px rgba(15, 23, 42, 0.07)` (hanya untuk modal & menu dropdown).

---

## 2. Arsitektur Tata Letak Dashboard Baru (Shell & Bento Grid)

```mermaid
flowchart TB
    subgraph TopShell["1. Floating Top Pill Bar (rounded-full bg-white px-6 py-3)"]
        Brand["Logo Kinetiq (Emerald Mark)"]
        CenterNav["Center Pill Tabs: Dashboard | Live Stream | Funnels | Breakdown | Settings"]
        RightActions["Search (⌘K) | Alerts Bell | Project Switcher | User Avatar Dropdown"]
    end

    subgraph HeroRow["2. Greeting & Global Controls Row"]
        Greeting["'Welcome Back, ' (Bold) + User Name (Light Gray)"]
        Controls["📅 Range Pill (1h / 24h / 7d / 30d) + '+ New Project / Export' Pill"]
    end

    subgraph MainWorkspace["3. Main Workspace Area"]
        direction LR
        subgraph LeftDock["Floating Left Icon Dock\n(3 Vertical White Pills)"]
            Dock1["🟢 Grid Overview\n📊 Analytics\n⚡ Live Tail\n🔀 Funnels"]
            Dock2["🔑 API Keys\n🔔 Webhooks"]
            Dock3["⚙️ Settings\n🚪 Sign Out"]
        end

        subgraph BentoGrid["12-Column Asymmetric Bento Grid (gap-5)"]
            direction TB
            ColLeft["Col 1-3 (Left Stack):\n1. Emerald Hero Card (Active Project, Total Events, Masked Key)\n2. Distinct Users Card (+% Badge)"]
            ColCenter["Col 4-8 (Center Wide):\n3. Event Volume Pill-Bar Chart (Hourly/Daily Toggle, Striped Sage Bars + Highlighted Peak Bar)\n4. Recent / Top Events Table (Clean Row List with Status Dot & Share)"]
            ColRight["Col 9-12 (Right Stack):\n5. Conversion Rate Wave Card (Area Sparkline + Quick 'Live ↑' / 'Export ↓' Pills)\n6. Property Breakdown & Active Keys Stack (+N Badges)"]
        end
    end

    TopShell --> HeroRow --> MainWorkspace
```

---

## 3. Spesifikasi Teknis untuk 5 Perbaikan Inti Lainnya

### Perbaikan #1: Profile & Account Management (`/app/profile`)
1. **Informasi Profil & Foto (Avatar)**:
   - Ubah **Nama Lengkap** (`user.name`) dan **Foto Profil** (`user.image` — mendukung upload gambar terkompresi data-URI/URL atau pilihan avatar gradien bawaan) melalui `authClient.updateUser({ name, image })`.
2. **Keamanan & Ganti Password**:
   - Form **Ubah Password** (`Current Password`, `New Password`, `Confirm New Password`) menggunakan `authClient.changePassword({ currentPassword, newPassword, revokeOtherSessions })`.
3. **Manajemen Sesi Perangkat (Active Sessions)**:
   - Menampilkan daftar sesi login aktif (Browser, IP Address, waktu login terakhir) dengan tombol **"Cabut Sesi (Revoke)"**.

### Perbaikan #2: Larangan Nama Project Kembar (`Unique Project Name`)
- **Database Migration (`000006_project_settings_and_multi_keys.up.sql`)**:
  ```sql
  CREATE UNIQUE INDEX idx_projects_owner_unique_name 
  ON projects (owner_user_id, LOWER(TRIM(name)));
  ```
- **Backend Go API (`apps/api/internal/project`)**:
  - Pada `CreateProject` dan `UpdateProject`, cek duplikasi nama dan kembalikan HTTP `409 Conflict`.
- **Frontend UI (`/app/projects/new` & `/settings`)**:
  - Validasi instan terhadap daftar project yang sudah ada sebelum form dikirim.

### Perbaikan #4: Pembersihan "Slop" di `/app/projects/new`
- Menghapus seluruh warna hardcoded (`text-white`, `bg-[#090a0f]`, `border-[#222736]`) yang merusak Light Mode.
- Menghapus HTML entities mentah (`&#123;`) dan menggantinya dengan multi-tab snippet (`@kinetiq/sdk`, `cURL`, `Fetch`) + tombol **"Send Test Event"** interaktif.

### Perbaikan #5: Overhaul Halaman Project Settings (`/app/projects/[projectId]/settings`)
1. **Rename Project & Status Toggle**: Ubah nama project (dengan validasi unik) dan status (`Active` vs `Paused/Archived`).
2. **Multi-API Key Management**:
   - Menghapus constraint lama `idx_project_api_keys_one_active` agar 1 project bisa memiliki **banyak API Key aktif** (misal: `Web Prod`, `Mobile iOS`, `Backend Worker`).
   - Tabel daftar seluruh API Key lengkap dengan `Name/Label`, `Key Prefix` (`tlk_live_...`), `Created At`, `Last Used At`, `Expires At`, serta aksi **Create Key**, **Rotate**, dan **Revoke**.
3. **Additional Project Settings**:
   - **Data Retention Policy (TTL)**: Pilihan retensi event (`30 hari`, `90 hari`, `180 hari`, `365 hari`).
   - **CORS Allowed Origins**: Daftar domain whitelist untuk keamanan Browser SDK.
   - **Ingestion Rate Limit & IP Anonymization**: Batas event/detik dan toggle penyamaran IP.
   - **Danger Zone**: **Purge All Events** (kosongkan event tanpa hapus project) & **Delete Project Permanently** (konfirmasi ketik nama project).
