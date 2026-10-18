# StreamPulse Dashboard UI Revamp Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Revamp the StreamPulse web dashboard into a dark obsidian developer analytics platform (ala Linear/Vercel) using Tailwind CSS, Lucide icons, and reusable Svelte 5 component primitives.

**Architecture:** Integrate Tailwind CSS into `apps/web` with modern obsidian theme tokens, build reusable Svelte 5 primitives in `src/lib/components/ui/`, build an SVG area chart component with bezier curves, and restructure the layout shell and project analytics/live tail views.

**Tech Stack:** SvelteKit (Svelte 5 runes), Tailwind CSS, `lucide-svelte`, `clsx`, `tailwind-merge`, TypeScript.

## Global Constraints
- Target workspace: `apps/web`
- Styling theme: Dark obsidian base (`#090a0f`), elevated surface (`#11141d`), border (`#222736`), electric indigo (`#6366f1`), emerald (`#10b981`)
- Svelte version: Svelte 5 runes (`$state`, `$derived`, `$props`)
- Verification: Must pass `bun run check && bun run build` in `apps/web`
- Existing backend API contracts (`getProject`, `getSummary`, `getTopEvents`, `getVolume`, `getFunnel`, `connectLiveStream`, `exportEventsCsv`) must not be broken

---

### Task 1: Setup Tailwind CSS & Styling Dependencies

**Files:**
- Modify: `apps/web/package.json`
- Modify: `apps/web/vite.config.ts`
- Modify: `apps/web/src/app.css`

**Interfaces:**
- Consumes: Bun package manager
- Produces: Tailwind CSS utilities and obsidian CSS variables ready for `@import "tailwindcss";` or `@tailwindcss/vite`

- [ ] **Step 1: Install dependencies**

Install `@tailwindcss/vite`, `tailwindcss`, `lucide-svelte`, `clsx`, and `tailwind-merge` in `apps/web`:
```bash
cd apps/web && bun add -D @tailwindcss/vite tailwindcss && bun add lucide-svelte clsx tailwind-merge
```

- [ ] **Step 2: Configure Vite plugin for Tailwind CSS**

Update `apps/web/vite.config.ts` to include `@tailwindcss/vite`:
```typescript
import adapter from '@sveltejs/adapter-auto';
import { sveltekit } from '@sveltejs/kit/vite';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'vite';

export default defineConfig({
	plugins: [
		tailwindcss(),
		sveltekit({
			compilerOptions: {
				runes: ({ filename }) =>
					filename.split(/[/\\]/).includes('node_modules') ? undefined : true
			},
			adapter: adapter(),
			alias: {
				$lib: 'src/lib',
				'$lib/*': 'src/lib/*'
			}
		})
	]
});
```

- [ ] **Step 3: Update `apps/web/src/app.css` with Tailwind import and custom theme variables**

Configure `apps/web/src/app.css`:
```css
@import "tailwindcss";

@layer base {
  :root {
    --bg-canvas: #090a0f;
    --bg-surface: #11141d;
    --bg-surface-elevated: #181c28;
    --bg-surface-hover: #1f2434;
    --border-subtle: #222736;
    --border-hover: #31374a;
    --text-primary: #f8fafc;
    --text-secondary: #94a3b8;
    --text-muted: #64748b;
    --primary-indigo: #6366f1;
    --primary-indigo-glow: rgba(99, 102, 241, 0.25);
    --status-emerald: #10b981;
    --status-amber: #f59e0b;
    --status-rose: #ef4444;
  }

  body {
    background-color: var(--bg-canvas);
    color: var(--text-primary);
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif;
    min-height: 100vh;
    overflow-x: hidden;
  }
}
```

- [ ] **Step 4: Verify build works with Tailwind**

Run: `cd apps/web && bun run check && bun run build`
Expected: Svelte-check and build complete with 0 errors.

- [ ] **Step 5: Commit**

```bash
git add apps/web/package.json apps/web/vite.config.ts apps/web/src/app.css bun.lockb
git commit -m "chore(web): setup tailwind css and lucide icons"
```

---

### Task 2: Create Utility Helper & UI Primitives (`Button`, `Badge`, `Card`)

**Files:**
- Create: `apps/web/src/lib/utils.ts`
- Create: `apps/web/src/lib/components/ui/Button.svelte`
- Create: `apps/web/src/lib/components/ui/Badge.svelte`
- Create: `apps/web/src/lib/components/ui/Card.svelte`

**Interfaces:**
- Consumes: `clsx`, `tailwind-merge`
- Produces:
  - `cn(...inputs)` utility in `apps/web/src/lib/utils.ts`
  - `Button` component with variants (`primary`, `secondary`, `outline`, `ghost`, `danger`) and size props
  - `Badge` component with variants (`emerald`, `indigo`, `amber`, `rose`, `neutral`) and pulsing status dot
  - `Card` component with dark obsidian surface and subtle border glow

- [ ] **Step 1: Create `src/lib/utils.ts`**

Create `apps/web/src/lib/utils.ts`:
```typescript
import { clsx, type ClassValue } from "clsx";
import { twMerge } from "tailwind-merge";

export function cn(...inputs: ClassValue[]): string {
  return twMerge(clsx(inputs));
}
```

- [ ] **Step 2: Create `Button.svelte`**

Create `apps/web/src/lib/components/ui/Button.svelte`:
```svelte
<script lang="ts">
  import type { Snippet } from "svelte";
  import type { HTMLButtonAttributes } from "svelte/elements";
  import { cn } from "$lib/utils";

  interface Props extends HTMLButtonAttributes {
    variant?: "primary" | "secondary" | "outline" | "ghost" | "danger";
    size?: "sm" | "md" | "lg";
    loading?: boolean;
    children?: Snippet;
  }

  let {
    variant = "secondary",
    size = "md",
    loading = false,
    disabled = false,
    class: className = "",
    children,
    ...rest
  }: Props = $props();

  const variantStyles = {
    primary: "bg-indigo-600 text-white hover:bg-indigo-500 shadow-[0_0_15px_rgba(99,102,241,0.3)] border-transparent active:scale-[0.98]",
    secondary: "bg-[#181c28] text-slate-200 border-[#222736] hover:bg-[#1f2434] hover:border-[#31374a] active:scale-[0.98]",
    outline: "bg-transparent text-slate-300 border-[#222736] hover:bg-[#181c28] hover:border-[#31374a]",
    ghost: "bg-transparent text-slate-400 hover:text-slate-200 hover:bg-[#181c28] border-transparent",
    danger: "bg-rose-500/10 text-rose-400 border-rose-500/20 hover:bg-rose-500/20 active:scale-[0.98]"
  };

  const sizeStyles = {
    sm: "px-2.5 py-1 text-xs gap-1.5 h-7",
    md: "px-3.5 py-1.5 text-xs font-medium gap-2 h-9",
    lg: "px-4 py-2 text-sm font-medium gap-2.5 h-10"
  };
</script>

<button
  class={cn(
    "inline-flex items-center justify-center rounded-lg border font-medium transition-all duration-150 disabled:opacity-50 disabled:pointer-events-none select-none",
    variantStyles[variant],
    sizeStyles[size],
    className
  )}
  disabled={disabled || loading}
  {...rest}
>
  {#if loading}
    <svg class="animate-spin -ml-0.5 mr-1.5 h-3.5 w-3.5 text-current" fill="none" viewBox="0 0 24 24">
      <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
      <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8v8H4z"></path>
    </svg>
  {/if}
  {#if children}
    {@render children()}
  {/if}
</button>
```

- [ ] **Step 3: Create `Badge.svelte`**

Create `apps/web/src/lib/components/ui/Badge.svelte`:
```svelte
<script lang="ts">
  import type { Snippet } from "svelte";
  import { cn } from "$lib/utils";

  interface Props {
    variant?: "emerald" | "indigo" | "amber" | "rose" | "neutral";
    pulse?: boolean;
    class?: string;
    children?: Snippet;
  }

  let {
    variant = "neutral",
    pulse = false,
    class: className = "",
    children
  }: Props = $props();

  const variantStyles = {
    emerald: "bg-emerald-950/60 text-emerald-400 border-emerald-500/30",
    indigo: "bg-indigo-950/60 text-indigo-400 border-indigo-500/30",
    amber: "bg-amber-950/60 text-amber-400 border-amber-500/30",
    rose: "bg-rose-950/60 text-rose-400 border-rose-500/30",
    neutral: "bg-[#181c28] text-slate-300 border-[#222736]"
  };

  const dotStyles = {
    emerald: "bg-emerald-400",
    indigo: "bg-indigo-400",
    amber: "bg-amber-400",
    rose: "bg-rose-400",
    neutral: "bg-slate-400"
  };
</script>

<span
  class={cn(
    "inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-[11px] font-mono font-medium border tracking-wide select-none",
    variantStyles[variant],
    className
  )}
>
  {#if pulse}
    <span class="relative flex h-2 w-2">
      <span class={cn("animate-ping absolute inline-flex h-full w-full rounded-full opacity-75", dotStyles[variant])}></span>
      <span class={cn("relative inline-flex rounded-full h-2 w-2", dotStyles[variant])}></span>
    </span>
  {/if}
  {#if children}
    {@render children()}
  {/if}
</span>
```

- [ ] **Step 4: Create `Card.svelte`**

Create `apps/web/src/lib/components/ui/Card.svelte`:
```svelte
<script lang="ts">
  import type { Snippet } from "svelte";
  import { cn } from "$lib/utils";

  interface Props {
    hoverable?: boolean;
    class?: string;
    children?: Snippet;
  }

  let {
    hoverable = false,
    class: className = "",
    children
  }: Props = $props();
</script>

<div
  class={cn(
    "rounded-xl border border-[#222736] bg-[#11141d] p-5 shadow-sm text-slate-200 transition-all duration-150",
    hoverable && "hover:border-[#31374a] hover:bg-[#141824]",
    className
  )}
>
  {#if children}
    {@render children()}
  {/if}
</div>
```

- [ ] **Step 5: Verify types and compilation**

Run: `cd apps/web && bun run check`
Expected: 0 errors.

- [ ] **Step 6: Commit**

```bash
git add apps/web/src/lib/utils.ts apps/web/src/lib/components/ui/Button.svelte apps/web/src/lib/components/ui/Badge.svelte apps/web/src/lib/components/ui/Card.svelte
git commit -m "feat(ui): add core UI primitives (Button, Badge, Card, utils)"
```

---

### Task 3: Create Complex Analytics Primitives (`MetricCard`, `Tabs`, `VolumeChart`)

**Files:**
- Create: `apps/web/src/lib/components/ui/MetricCard.svelte`
- Create: `apps/web/src/lib/components/ui/Tabs.svelte`
- Create: `apps/web/src/lib/components/ui/VolumeChart.svelte`

**Interfaces:**
- Consumes: `Card`, `Badge`, `VolumePoint`
- Produces:
  - `MetricCard`: KPI display card with title, formatted tabular number, subtitle/trend, and optional icon snippet
  - `Tabs`: Segmented switcher buttons
  - `VolumeChart`: SVG area chart rendering smooth bezier curve with gradient fill and interactive hover tooltips

- [ ] **Step 1: Create `MetricCard.svelte`**

Create `apps/web/src/lib/components/ui/MetricCard.svelte`:
```svelte
<script lang="ts">
  import type { Snippet } from "svelte";
  import Card from "./Card.svelte";
  import { cn } from "$lib/utils";

  interface Props {
    title: string;
    value: string | number;
    subtext?: string;
    trend?: "up" | "down" | "neutral";
    trendValue?: string;
    icon?: Snippet;
    class?: string;
  }

  let {
    title,
    value,
    subtext,
    trend,
    trendValue,
    icon,
    class: className = ""
  }: Props = $props();
</script>

<Card class={cn("relative overflow-hidden group", className)}>
  <div class="flex items-start justify-between">
    <span class="text-xs font-medium uppercase tracking-wider text-slate-400">{title}</span>
    {#if icon}
      <div class="p-1.5 rounded-lg bg-[#181c28] border border-[#222736] text-slate-400 group-hover:text-indigo-400 transition-colors">
        {@render icon()}
      </div>
    {/if}
  </div>

  <div class="mt-3 flex items-baseline gap-2">
    <div class="text-2xl font-bold tracking-tight text-white font-mono">
      {typeof value === "number" ? value.toLocaleString() : value}
    </div>
    {#if trendValue}
      <span class={cn(
        "text-xs font-mono font-medium",
        trend === "up" && "text-emerald-400",
        trend === "down" && "text-rose-400",
        trend === "neutral" && "text-slate-400"
      )}>
        {trendValue}
      </span>
    {/if}
  </div>

  {#if subtext}
    <p class="mt-1 text-xs text-slate-400 font-mono truncate">{subtext}</p>
  {/if}
</Card>
```

- [ ] **Step 2: Create `Tabs.svelte`**

Create `apps/web/src/lib/components/ui/Tabs.svelte`:
```svelte
<script lang="ts">
  import { cn } from "$lib/utils";

  interface TabItem {
    id: string;
    label: string;
  }

  interface Props {
    items: TabItem[];
    selected: string;
    onSelect: (id: string) => void;
    class?: string;
  }

  let { items, selected, onSelect, class: className = "" }: Props = $props();
</script>

<div class={cn("inline-flex items-center gap-1 p-1 rounded-lg bg-[#11141d] border border-[#222736]", className)}>
  {#each items as item}
    <button
      type="button"
      onclick={() => onSelect(item.id)}
      class={cn(
        "px-3 py-1 rounded-md text-xs font-medium transition-all duration-150 select-none",
        selected === item.id
          ? "bg-[#1f2434] text-white shadow-sm font-semibold border border-[#31374a]"
          : "text-slate-400 hover:text-slate-200 hover:bg-[#181c28] border border-transparent"
      )}
    >
      {item.label}
    </button>
  {/each}
</div>
```

- [ ] **Step 3: Create `VolumeChart.svelte`**

Create `apps/web/src/lib/components/ui/VolumeChart.svelte`:
Renders an SVG responsive time-series area chart with cubic bezier curve, linear gradient area fill, bucket labels, and hover tooltip:
```svelte
<script lang="ts">
  import type { VolumePoint } from "$lib/api";

  interface Props {
    points: VolumePoint[];
    height?: number;
  }

  let { points = [], height = 180 }: Props = $props();

  let hoveredPoint = $state<VolumePoint | null>(null);
  let hoveredIndex = $state<number | null>(null);

  let maxCount = $derived(Math.max(...points.map((p) => p.count), 1));
  let width = 800; // SVG viewBox coordinate width

  let pathData = $derived(() => {
    if (points.length < 2) return { area: "", line: "" };
    const step = width / (points.length - 1);
    const coords = points.map((p, i) => {
      const x = i * step;
      const y = height - (p.count / maxCount) * (height - 24) - 12;
      return { x, y };
    });

    let linePath = `M ${coords[0].x} ${coords[0].y}`;
    for (let i = 0; i < coords.length - 1; i++) {
      const curr = coords[i];
      const next = coords[i + 1];
      const mx = (curr.x + next.x) / 2;
      linePath += ` C ${mx} ${curr.y}, ${mx} ${next.y}, ${next.x} ${next.y}`;
    }

    const areaPath = `${linePath} L ${coords[coords.length - 1].x} ${height} L ${coords[0].x} ${height} Z`;
    return { area: areaPath, line: linePath, coords };
  });

  function formatTime(iso: string): string {
    try {
      const d = new Date(iso);
      return d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
    } catch {
      return iso;
    }
  }
</script>

<div class="relative w-full overflow-hidden select-none">
  {#if points.length === 0}
    <div class="flex flex-col items-center justify-center h-44 text-slate-500 text-xs font-mono">
      No event volume recorded in this window
    </div>
  {:else}
    <svg
      viewBox="0 0 {width} {height}"
      class="w-full overflow-visible"
      style="height: {height}px;"
      preserveAspectRatio="none"
    >
      <defs>
        <linearGradient id="areaGradient" x1="0%" y1="0%" x2="0%" y2="100%">
          <stop offset="0%" stop-color="#6366f1" stop-opacity="0.35" />
          <stop offset="100%" stop-color="#6366f1" stop-opacity="0.0" />
        </linearGradient>
      </defs>

      <!-- Background Grid lines -->
      <line x1="0" y1="12" x2={width} y2="12" stroke="#222736" stroke-dasharray="3 3" />
      <line x1="0" y1={height / 2} x2={width} y2={height / 2} stroke="#222736" stroke-dasharray="3 3" />
      <line x1="0" y1={height - 12} x2={width} y2={height - 12} stroke="#222736" />

      <!-- Area fill -->
      <path d={pathData().area} fill="url(#areaGradient)" />

      <!-- Smooth curve stroke -->
      <path d={pathData().line} fill="none" stroke="#6366f1" stroke-width="2.5" stroke-linecap="round" />

      <!-- Interactive Points -->
      {#if pathData().coords}
        {#each pathData().coords as c, i}
          <!-- Invisible wide hover target -->
          <!-- svelte-ignore a11y_no_static_element_interactions -->
          <rect
            x={c.x - width / points.length / 2}
            y={0}
            width={width / points.length}
            height={height}
            fill="transparent"
            class="cursor-pointer"
            onmouseenter={() => {
              hoveredPoint = points[i];
              hoveredIndex = i;
            }}
            onmouseleave={() => {
              hoveredPoint = null;
              hoveredIndex = null;
            }}
          />
          {#if hoveredIndex === i}
            <line x1={c.x} y1={0} x2={c.x} y2={height} stroke="#6366f1" stroke-width="1" stroke-dasharray="2 2" />
            <circle cx={c.x} cy={c.y} r="5" fill="#6366f1" stroke="#ffffff" stroke-width="2" />
          {/if}
        {/each}
      {/if}
    </svg>

    <!-- Tooltip Overlay -->
    {#if hoveredPoint && hoveredIndex !== null && pathData().coords}
      {@const c = pathData().coords[hoveredIndex]}
      <div
        class="absolute pointer-events-none -top-2 z-10 px-2.5 py-1 rounded bg-[#181c28] border border-[#31374a] text-[11px] shadow-lg font-mono text-slate-200 transform -translate-x-1/2 -translate-y-full whitespace-nowrap"
        style="left: {(c.x / width) * 100}%;"
      >
        <span class="text-indigo-400 font-bold">{hoveredPoint.count.toLocaleString()}</span> events
        <span class="text-slate-400 ml-1">({formatTime(hoveredPoint.timestamp || (hoveredPoint as any).bucket)})</span>
      </div>
    {/if}

    <!-- Time range axis labels -->
    <div class="flex justify-between items-center mt-2 px-1 text-[11px] font-mono text-slate-500">
      <span>{formatTime(points[0].timestamp || (points[0] as any).bucket)}</span>
      {#if points.length > 2}
        <span>{formatTime(points[Math.floor(points.length / 2)].timestamp || (points[Math.floor(points.length / 2)] as any).bucket)}</span>
      {/if}
      <span>{formatTime(points[points.length - 1].timestamp || (points[points.length - 1] as any).bucket)}</span>
    </div>
  {/if}
</div>
```

- [ ] **Step 4: Verify typecheck**

Run: `cd apps/web && bun run check`
Expected: 0 errors.

- [ ] **Step 5: Commit**

```bash
git add apps/web/src/lib/components/ui/MetricCard.svelte apps/web/src/lib/components/ui/Tabs.svelte apps/web/src/lib/components/ui/VolumeChart.svelte
git commit -m "feat(ui): add MetricCard, Tabs, and interactive VolumeChart components"
```

---

### Task 4: Revamp App Layout Shell (`apps/web/src/routes/app/+layout.svelte`)

**Files:**
- Modify: `apps/web/src/routes/app/+layout.svelte`

**Interfaces:**
- Consumes: `authClient`, `lucide-svelte` icons (`Activity`, `FolderKanban`, `LogOut`, `Radio`, `Plus`, `ChevronRight`)
- Produces: Dark obsidian navbar with StreamPulse pulse logo, Project switcher breadcrumb, navigation links, and styled user session area

- [ ] **Step 1: Update `apps/web/src/routes/app/+layout.svelte`**

Replace `apps/web/src/routes/app/+layout.svelte` with modern obsidian layout:
```svelte
<script lang="ts">
  import { onMount } from "svelte";
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { authClient } from "$lib/auth-client";
  import type { LayoutProps } from "./$types";
  import Button from "$lib/components/ui/Button.svelte";
  import Badge from "$lib/components/ui/Badge.svelte";
  import { Activity, FolderKanban, Plus, LogOut, Radio } from "lucide-svelte";

  let { children }: LayoutProps = $props();

  let user = $state<any>(null);
  let loading = $state(true);

  onMount(async () => {
    try {
      const session = await authClient.getSession();
      if (!session?.data?.user) {
        goto("/login");
      } else {
        user = session.data.user;
      }
    } catch {
      goto("/login");
    } finally {
      loading = false;
    }
  });

  async function handleSignOut() {
    try {
      await authClient.signOut();
      goto("/login");
    } catch (e) {
      console.error("Sign out error", e);
      goto("/login");
    }
  }

  const currentProjectId = $derived(page.params.projectId);
  const isLiveActive = $derived(page.url.pathname.endsWith("/live"));
</script>

{#if loading}
  <div class="flex flex-col items-center justify-center min-h-screen gap-3 text-slate-400 bg-[#090a0f]">
    <div class="w-8 h-8 rounded-full border-2 border-indigo-500/20 border-t-indigo-500 animate-spin"></div>
    <span class="text-xs font-mono tracking-wider text-slate-500">AUTHENTICATING...</span>
  </div>
{:else if user}
  <div class="min-h-screen flex flex-col bg-[#090a0f] text-slate-100 font-sans selection:bg-indigo-600/30">
    <!-- Obsidian Topbar Navigation -->
    <header class="sticky top-0 z-40 w-full border-b border-[#222736] bg-[#090a0f]/80 backdrop-blur-md px-6 py-2.5">
      <div class="max-w-7xl mx-auto flex items-center justify-between">
        <!-- Left: Brand & Navigation -->
        <div class="flex items-center gap-6">
          <a href="/app" class="flex items-center gap-2.5 group">
            <div class="w-7 h-7 rounded-lg bg-gradient-to-tr from-indigo-600 to-indigo-400 flex items-center justify-center shadow-[0_0_12px_rgba(99,102,241,0.4)] transition-transform group-hover:scale-105">
              <Activity class="w-4 h-4 text-white" />
            </div>
            <span class="font-bold text-sm tracking-tight text-white group-hover:text-indigo-300 transition-colors">StreamPulse</span>
          </a>

          <div class="h-4 w-[1px] bg-[#222736]"></div>

          <nav class="flex items-center gap-1">
            <a
              href="/app"
              class="flex items-center gap-1.5 px-3 py-1 rounded-md text-xs font-medium transition-colors text-slate-300 hover:text-white hover:bg-[#181c28]"
            >
              <FolderKanban class="w-3.5 h-3.5" />
              Projects
            </a>

            {#if currentProjectId}
              <div class="flex items-center gap-1 text-slate-600">/</div>
              <a
                href="/app/projects/{currentProjectId}"
                class="flex items-center gap-1.5 px-3 py-1 rounded-md text-xs font-medium transition-colors {page.url.pathname === `/app/projects/${currentProjectId}` ? 'text-indigo-400 bg-indigo-950/40 border border-indigo-500/20' : 'text-slate-300 hover:text-white hover:bg-[#181c28]'}"
              >
                Analytics
              </a>
              <a
                href="/app/projects/{currentProjectId}/live"
                class="flex items-center gap-1.5 px-3 py-1 rounded-md text-xs font-medium transition-colors {isLiveActive ? 'text-emerald-400 bg-emerald-950/40 border border-emerald-500/20' : 'text-slate-300 hover:text-white hover:bg-[#181c28]'}"
              >
                <Radio class="w-3.5 h-3.5 {isLiveActive ? 'text-emerald-400 animate-pulse' : ''}" />
                Live Feed
              </a>
            {/if}
          </nav>
        </div>

        <!-- Right: Actions & User Info -->
        <div class="flex items-center gap-3">
          <a href="/app/projects/new">
            <Button variant="secondary" size="sm">
              <Plus class="w-3.5 h-3.5 text-indigo-400" />
              New Project
            </Button>
          </a>

          <div class="h-4 w-[1px] bg-[#222736]"></div>

          <div class="flex items-center gap-2 pl-1">
            <div class="w-7 h-7 rounded-full bg-gradient-to-tr from-slate-700 to-slate-800 border border-[#222736] flex items-center justify-center text-[11px] font-mono font-bold text-slate-300 uppercase">
              {user.name ? user.name.slice(0, 2) : user.email.slice(0, 2)}
            </div>
            <div class="hidden sm:flex flex-col">
              <span class="text-xs font-medium text-slate-200 leading-none">{user.name || user.email.split("@")[0]}</span>
              <span class="text-[10px] font-mono text-slate-500 leading-none mt-1 truncate max-w-[140px]">{user.email}</span>
            </div>
          </div>

          <Button variant="ghost" size="sm" onclick={handleSignOut} title="Sign Out">
            <LogOut class="w-3.5 h-3.5 text-slate-400 hover:text-rose-400" />
          </Button>
        </div>
      </div>
    </header>

    <!-- Main Container -->
    <main class="flex-1 max-w-7xl mx-auto w-full p-6 sm:p-8">
      {@render children()}
    </main>
  </div>
{/if}
```

- [ ] **Step 2: Verify compilation**

Run: `cd apps/web && bun run check`
Expected: 0 errors.

- [ ] **Step 3: Commit**

```bash
git add apps/web/src/routes/app/+layout.svelte
git commit -m "feat(ui): revamp app layout shell with obsidian topbar and breadcrumbs"
```

---

### Task 5: Revamp Project Analytics Page (`apps/web/src/routes/app/projects/[projectId]/+page.svelte`)

**Files:**
- Modify: `apps/web/src/routes/app/projects/[projectId]/+page.svelte`

**Interfaces:**
- Consumes:
  - `api` methods (`getProject`, `getSummary`, `getTopEvents`, `getVolume`, `getFunnel`, `exportEventsCsv`)
  - UI Components: `Button`, `Badge`, `Card`, `MetricCard`, `Tabs`, `VolumeChart`
  - Lucide icons: `Activity`, `ArrowUpRight`, `Download`, `RefreshCw`, `Copy`, `Check`, `Zap`, `Users`, `BarChart3`, `Filter`
- Produces: Polished Developer Analytics Dashboard with:
  - Sticky project control bar (time-range tabs, quick copy project ID, Live Feed trigger, CSV Export, Refresh)
  - 4-card metric grid (Total Events, Unique Users, Top Event, Funnel Conversion)
  - VolumeChart card with peak count and time buckets
  - 2-column deep analytics (Top Events Leaderboard with percentage progress bar, Conversion Funnel with step progress)

- [ ] **Step 1: Revamp `+page.svelte`**

Replace `apps/web/src/routes/app/projects/[projectId]/+page.svelte` with modern Svelte 5 implementation integrating all components and export functionality cleanly.

- [ ] **Step 2: Verify typecheck and build**

Run: `cd apps/web && bun run check && bun run build`
Expected: 0 errors and production build succeeds.

- [ ] **Step 3: Commit**

```bash
git add apps/web/src/routes/app/projects/[projectId]/+page.svelte
git commit -m "feat(ui): revamp project analytics dashboard with obsidian design system"
```

---

### Task 6: Modernize Live Tail & Export Views

**Files:**
- Modify: `apps/web/src/routes/app/projects/[projectId]/live/+page.svelte`

**Interfaces:**
- Consumes: `connectLiveStream`, `Button`, `Badge`, `Card`, Lucide icons (`Radio`, `Pause`, `Play`, `Trash2`, `Search`, `Copy`)
- Produces: Obsidian-styled real-time live event tail with monospace JSON viewer and search filters

- [ ] **Step 1: Update `live/+page.svelte`**

Update `apps/web/src/routes/app/projects/[projectId]/live/+page.svelte` using the new design system components (`Button`, `Badge`, `Card`) and obsidian tokens.

- [ ] **Step 2: Verify typecheck and build**

Run: `cd apps/web && bun run check && bun run build`
Expected: Clean pass.

- [ ] **Step 3: Commit**

```bash
git add apps/web/src/routes/app/projects/[projectId]/live/+page.svelte
git commit -m "feat(ui): modernize live tail stream view with obsidian design system"
```

---

### Task 7: Full Verification & E2E Validation

**Files:**
- None (verification run)

**Interfaces:**
- Test suite: `bun run check && bun run build` in `apps/web`, `go test ./...` in `apps/api`

- [ ] **Step 1: Run frontend check and build**

Run: `cd apps/web && bun run check && bun run build`
Expected: PASS

- [ ] **Step 2: Run backend tests to verify no regressions**

Run: `cd apps/api && go test -v ./...`
Expected: PASS

- [ ] **Step 3: Test local web app response**

Run: `curl -s -I http://localhost:5173/ | head -n 5`
Expected: 200 OK or 302 Redirect

- [ ] **Step 4: Push to branch**

```bash
git push origin feature/post-mvp-improvements
```
