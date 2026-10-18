# StreamPulse UI Revamp & Design System Specification

## 1. Overview & Vision
Transform StreamPulse Web Dashboard from basic vanilla CSS into a developer-first analytics platform inspired by the visual precision of Linear, Vercel, and Raycast. The design system prioritizes dark-mode clarity, high information density, smooth micro-interactions, responsive grids, and accessible components.

---

## 2. Design Foundation & Tokens

### 2.1 Color Palette (Obsidian Theme)
- **Backgrounds**:
  - Base canvas: `#090a0f`
  - Surface default: `#11141d`
  - Surface elevated / hover: `#181c28`
  - Card active / selected: `#1f2434`
- **Borders & Dividers**:
  - Subtle border: `#222736`
  - Card border hover: `#31374a`
  - Focus ring: `#6366f1` (Indigo 500)
- **Text & Typography**:
  - Primary text: `#f8fafc` (Slate 50)
  - Secondary text: `#94a3b8` (Slate 400)
  - Muted / captions: `#64748b` (Slate 500)
  - Font families: `Inter`, system-ui for headings/body; `JetBrains Mono` / `ui-monospace` for metrics, IDs, timestamps, and JSON payloads.
- **Accents & Semantic Status**:
  - Primary brand: `#6366f1` (Indigo 500) with glow `#4f46e5`
  - Success / Live: `#10b981` (Emerald 500)
  - Warning: `#f59e0b` (Amber 500)
  - Danger / Error: `#ef4444` (Rose 500)

---

## 3. UI Component Architecture (`apps/web/src/lib/components/ui/`)

### 3.1 Primitives
1. **`Button.svelte`**
   - Props: `variant` (`primary` | `secondary` | `outline` | `ghost` | `danger`), `size` (`sm` | `md` | `lg`), `loading` (boolean), `disabled` (boolean).
   - Features: Spinner on loading, smooth scale transform on active press, icon slot support.
2. **`Card.svelte`**
   - Props: `class`, `hoverable` (boolean).
   - Features: Subtle border gradient, rounded-xl, backdrop blur for floating headers.
3. **`Badge.svelte`**
   - Props: `variant` (`default` | `emerald` | `indigo` | `amber` | `rose` | `neutral`), `pulse` (boolean).
   - Features: Subtle translucent backgrounds with matching borders; pulsating indicator for live statuses.
4. **`MetricCard.svelte`**
   - Props: `label` (string), `value` (string | number), `subtext` (string), `icon` (any component), `trend` (`up` | `down` | `neutral`), `trendValue` (string).
   - Features: High-contrast tabular numbers, iconography, and subtle accent pill.
5. **`Tabs.svelte`**
   - Props: `items` (`{ id: string; label: string; icon?: any }[]`), `selected` (string), `onSelect` ((id: string) => void).
   - Features: Pill switcher with smooth background transitions.
6. **`VolumeChart.svelte`**
   - Custom lightweight SVG time-series chart with gradient area fill, bucket timestamps, dynamic SVG bezier curves, and interactive hover tooltips.

---

## 4. Layout & Navigation Revamp (`apps/web/src/routes/app/+layout.svelte`)

### 4.1 Header Bar
- **Logo**: StreamPulse pulse icon with electric indigo accent.
- **Project Switcher Dropdown**: Fast selector displaying current project name, ID prefix, and status dot.
- **Global Navigation Bar**:
  - 📊 **Analytics** (`/app/projects/[id]`)
  - ⚡ **Live Tail** (`/app/projects/[id]/live`)
  - 📥 **Export CSV** (Direct trigger or modal)
  - ⚙️ **Settings & API Keys**
- **User Profile Area**:
  - User name & email badge.
  - Sign Out button with confirmation.

---

## 5. Screen Specifications

### 5.1 Project Analytics View (`/app/projects/[projectId]/+page.svelte`)
1. **Sticky Top Toolbar**:
   - Current project header with quick copy project ID button.
   - Time-range selector pill (`1h`, `24h`, `7d`, `30d`).
   - Action buttons: Quick Refresh (with spinning icon), Live Feed shortcut, and Export CSV.
2. **KPI Metrics Grid (4 columns on desktop, 2 on tablet, 1 on mobile)**:
   - Total Events Ingested
   - Unique Users / Distinct IDs
   - Top Event Name & Share
   - Conversion Funnel Rate
3. **Event Volume Area Chart**:
   - Time-bucketed volume with peak indicator, total sum, and date range label.
4. **Interactive Deep Analytics Split**:
   - **Left column (Top Events Leaderboard)**: Clean horizontal progress bars showing event frequencies and relative percentage.
   - **Right column (Conversion Funnel)**: Visual step sequence showing step completion counts, drop-offs, and step-to-step conversion percentages.
   - **Bottom column (Property Breakdown)**: Dynamic distribution table queryable by property key (`browser`, `os`, `plan`, etc.).

### 5.2 Real-time Live Tail View (`/app/projects/[projectId]/live/+page.svelte`)
- Stream state indicator pill (`🟢 LIVE STREAMING` vs `⏸️ PAUSED`).
- Real-time search filter by event name or distinct ID.
- Clean monospace event stream table with expandable JSON syntax-highlighted properties.

---

## 6. Dependencies & Tooling
- `lucide-svelte`: Icons for developers (BarChart2, Zap, Download, RefreshCw, Settings, User, LogOut, Copy, ExternalLink, etc.).
- `clsx` & `tailwind-merge`: Class name composition.
- `@tailwindcss/vite` & `tailwindcss`: Tailwind CSS integration for modern styling without bloated runtime.
