<script lang="ts">
  import { onMount, onDestroy } from "svelte";
  import { page } from "$app/state";
  import { authClient } from "$lib/auth-client";
  import {
    api,
    type Project,
    type SummaryData,
    type TopEventItem,
    type VolumeData,
    type FunnelData,
    type BreakdownItem,
    type ProjectApiKey,
  } from "$lib/api";
  import Button from "$lib/components/ui/Button.svelte";
  import Badge from "$lib/components/ui/Badge.svelte";
  import Card from "$lib/components/ui/Card.svelte";
  import Tabs from "$lib/components/ui/Tabs.svelte";
  import VolumeChart from "$lib/components/ui/VolumeChart.svelte";
  import FunnelVisualizer from "$lib/components/analytics/FunnelVisualizer.svelte";
  import PropertyBreakdown from "$lib/components/analytics/PropertyBreakdown.svelte";
  import { copyToClipboard } from "$lib/utils";
  import {
    Activity,
    Radio,
    RefreshCw,
    Download,
    Copy,
    Check,
    Users,
    Zap,
    TrendingUp,
    BarChart3,
    Layers,
    ArrowUpRight,
    ArrowDownLeft,
    Calendar,
    Plus,
    KeyRound,
    ShieldCheck,
    Settings
  } from "lucide-svelte";

  const projectId = $derived(page.params.projectId as string);

  let userName = $state("Developer");
  let project = $state<Project | null>(null);
  let apiKeys = $state<ProjectApiKey[]>([]);
  let summary = $state<SummaryData | null>(null);
  let topEvents = $state<TopEventItem[]>([]);
  let volume = $state<VolumeData | null>(null);
  let funnel = $state<FunnelData | null>(null);
  let breakdown = $state<BreakdownItem[]>([]);

  let selectedRange = $state("24h");
  let funnelStep1 = $state("page_view");
  let funnelStep2 = $state("signup");
  let funnelStep3 = $state("");

  let breakdownEvent = $state("page_view");
  let breakdownProp = $state("browser");

  let loading = $state(true);
  let refreshing = $state(false);
  let funnelLoading = $state(false);
  let breakdownLoading = $state(false);
  let exporting = $state(false);
  let copied = $state(false);
  let error = $state("");

  let currentAbortController: AbortController | null = null;

  const timeRanges = [
    { id: "1h", label: "1h" },
    { id: "24h", label: "24h" },
    { id: "7d", label: "7d" },
    { id: "30d", label: "30d" }
  ];

  function getDateRange(range: string): { from: string; to: string } {
    const to = new Date();
    const from = new Date();
    if (range === "1h") {
      from.setHours(to.getHours() - 1);
    } else if (range === "24h") {
      from.setHours(to.getHours() - 24);
    } else if (range === "7d") {
      from.setDate(to.getDate() - 7);
    } else if (range === "30d") {
      from.setDate(to.getDate() - 30);
    }
    return {
      from: from.toISOString(),
      to: to.toISOString(),
    };
  }

  async function loadData(isRefresh = false) {
    if (currentAbortController) {
      currentAbortController.abort();
    }
    currentAbortController = new AbortController();
    const signal = currentAbortController.signal;

    if (isRefresh) {
      refreshing = true;
    } else {
      loading = true;
    }
    error = "";
    const { from, to } = getDateRange(selectedRange);

    try {
      const [projData, keysData, sumData, topData, volData] = await Promise.all([
        api.getProject(projectId, signal),
        api.listApiKeys(projectId, signal).catch(() => []),
        api.getSummary(projectId, from, to, signal).catch(() => ({ total_events: 0, unique_distinct_ids: 0 })),
        api.getTopEvents(projectId, from, to, 10, signal).catch(() => []),
        api.getVolume(projectId, from, to, selectedRange === "1h" ? "minute" : "hour", signal).catch(() => ({ interval: "hour", points: [] })),
      ]);

      if (signal.aborted) return;

      project = projData;
      apiKeys = keysData || [];
      summary = sumData;
      topEvents = Array.isArray(topData)
        ? topData
        : topData && Array.isArray((topData as any).items)
          ? (topData as any).items
          : [];
      volume = volData;

      if (topEvents.length > 0 && breakdownEvent === "page_view") {
        breakdownEvent = topEvents[0].event_name;
      }

      await Promise.all([
        loadFunnel(signal),
        loadBreakdown(breakdownEvent, breakdownProp, signal),
      ]);
    } catch (err: any) {
      if (err.name === "AbortError") return;
      error = err.message || "Failed to load project analytics.";
    } finally {
      if (!signal.aborted) {
        loading = false;
        refreshing = false;
      }
    }
  }

  async function loadFunnel(signal?: AbortSignal) {
    const steps = [funnelStep1.trim(), funnelStep2.trim()];
    if (funnelStep3.trim()) {
      steps.push(funnelStep3.trim());
    }
    if (steps.filter(Boolean).length >= 2) {
      funnelLoading = true;
      const { from, to } = getDateRange(selectedRange);
      try {
        funnel = await api.getFunnel(projectId, from, to, steps, signal).catch(() => null);
      } finally {
        funnelLoading = false;
      }
    } else {
      funnel = null;
    }
  }

  async function loadBreakdown(evName: string, propName: string, signal?: AbortSignal) {
    if (!evName || !propName) return;
    breakdownLoading = true;
    const { from, to } = getDateRange(selectedRange);
    try {
      breakdown = await api
        .getPropertyBreakdown(projectId, evName, propName, from, to, 10, signal)
        .catch(() => []);
    } finally {
      breakdownLoading = false;
    }
  }

  function handleRangeChange(rangeId: string) {
    selectedRange = rangeId;
    loadData();
  }

  async function copyProjectId() {
    const success = await copyToClipboard(projectId);
    if (success) {
      copied = true;
      setTimeout(() => {
        copied = false;
      }, 2000);
    }
  }

  async function handleExportCsv() {
    exporting = true;
    const { from, to } = getDateRange(selectedRange);
    try {
      const blob = await api.exportEventsCsv(projectId, from, to);
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = `tilik-${projectId}-${selectedRange}.csv`;
      document.body.appendChild(a);
      a.click();
      window.URL.revokeObjectURL(url);
      document.body.removeChild(a);
    } catch (err: any) {
      alert("Export failed: " + (err.message || "Network error"));
    } finally {
      exporting = false;
    }
  }

  onMount(async () => {
    try {
      const session = await authClient.getSession();
      if (session?.data?.user?.name) {
        userName = session.data.user.name.split(" ")[0];
      } else if (session?.data?.user?.email) {
        userName = session.data.user.email.split("@")[0];
      }
    } catch {
      // ignore
    }
    loadData();
  });

  // Reload if route projectId changes via Project Switcher
  $effect(() => {
    const _id = projectId;
    if (_id) {
      loadData();
    }
  });

  onDestroy(() => {
    if (currentAbortController) {
      currentAbortController.abort();
    }
  });

  const funnelRate = $derived.by(() => {
    if (!funnel || !funnel.steps || funnel.steps.length === 0) return "0.0%";
    const lastStep = funnel.steps[funnel.steps.length - 1];
    return `${lastStep.conversion_rate.toFixed(1)}%`;
  });

  const activeKeyCount = $derived(apiKeys.filter((k) => !k.revoked_at).length);
  const primaryKeyPrefix = $derived(
    apiKeys.find((k) => !k.revoked_at)?.key_prefix || "tlk_live_••••"
  );

  const totalTopEventsCount = $derived(
    topEvents.reduce((acc, curr) => acc + curr.count, 0) || 1
  );
</script>

<div class="space-y-6">
  <!-- Quixotic Greeting & Pill Filter Bar -->
  <div class="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
    <div>
      <div class="flex items-center gap-2.5 flex-wrap">
        <h1 class="text-2xl sm:text-3xl font-extrabold tracking-tight text-[var(--text-primary)]">
          Welcome Back, <span class="text-[var(--text-secondary)] font-semibold">{userName}</span>
        </h1>
        {#if project}
          <Badge variant={project.status === "active" ? "emerald" : "amber"} pulse={project.status === "active"}>
            {project.name} · {project.status}
          </Badge>
        {/if}
      </div>
      <p class="text-xs text-[var(--text-muted)] mt-1 flex items-center gap-2">
        <span>Real-time telemetry overview for workspace</span>
        <button
          onclick={copyProjectId}
          class="inline-flex items-center gap-1 font-mono text-[11px] px-2 py-0.5 rounded-full bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-[var(--text-secondary)] hover:text-[var(--brand-primary)] transition-colors cursor-pointer"
          title="Copy Workspace ID"
        >
          <span>{projectId.slice(0, 8)}...</span>
          {#if copied}
            <Check class="w-3 h-3 text-[var(--brand-primary)]" />
          {:else}
            <Copy class="w-3 h-3" />
          {/if}
        </button>
      </p>
    </div>

    <!-- Right Pill Controls (Date Range Pill + Action Pills) -->
    <div class="flex flex-wrap items-center gap-2.5">
      <div class="inline-flex items-center gap-2 pl-3 pr-1 py-1 rounded-full bg-[var(--bg-surface)] border border-[var(--border-subtle)] shadow-[var(--shadow-pill)]">
        <Calendar class="w-3.5 h-3.5 text-[var(--brand-primary)]" />
        <Tabs items={timeRanges} selected={selectedRange} onSelect={handleRangeChange} />
      </div>

      <a href="/app/projects/new">
        <Button variant="primary" size="md">
          <Plus class="w-4 h-4" />
          Add New Project
        </Button>
      </a>

      <Button
        variant="secondary"
        size="md"
        onclick={() => loadData(true)}
        loading={refreshing}
        title="Refresh analytics"
      >
        <RefreshCw class="w-3.5 h-3.5 text-[var(--text-secondary)] {refreshing ? 'animate-spin' : ''}" />
      </Button>
    </div>
  </div>

  {#if error}
    <div class="rounded-2xl border border-rose-500/30 bg-rose-500/10 p-4 text-xs font-mono text-rose-600 dark:text-rose-400 flex items-center justify-between">
      <span>{error}</span>
      <Button variant="danger" size="sm" onclick={() => loadData(true)}>Retry</Button>
    </div>
  {/if}

  <!-- 12-Column Quixotic Soft-Emerald Bento Grid -->
  <div class="grid grid-cols-1 lg:grid-cols-12 gap-5 items-stretch">
    <!-- LEFT COLUMN (3 cols): Forest Emerald Hero Project Card + Distinct Users Card -->
    <div class="lg:col-span-3 flex flex-col gap-5">
      <!-- 1. Forest Emerald Hero Workspace Card (Matches green Visa/Payment Goal card in reference) -->
      <div class="rounded-[24px] bg-gradient-to-br from-[#127852] via-[#106B49] to-[#0C5439] text-white p-6 shadow-[var(--shadow-bento)] flex flex-col justify-between relative overflow-hidden min-h-[260px]">
        <!-- Subtle decorative ambient circles -->
        <div class="w-36 h-36 rounded-full bg-white/5 absolute -right-10 -top-10 pointer-events-none"></div>
        <div class="w-24 h-24 rounded-full bg-emerald-300/10 absolute -left-8 -bottom-8 pointer-events-none"></div>

        <div class="flex items-center justify-between relative z-10">
          <div>
            <span class="text-xs font-semibold text-emerald-100/90 block">Active Telemetry Goal</span>
            <span class="text-[11px] text-emerald-100/70">Workspace Ingestion Stream</span>
          </div>
          <a
            href="/app/projects/{projectId}/settings"
            class="w-8 h-8 rounded-full bg-white/15 hover:bg-white/25 flex items-center justify-center text-white transition-colors"
            title="Workspace Settings"
          >
            <ArrowUpRight class="w-4 h-4" />
          </a>
        </div>

        <!-- Middle Card Inner Surface -->
        <div class="my-5 p-4 rounded-2xl bg-white/10 backdrop-blur-xs border border-white/15 space-y-3 relative z-10">
          <div class="flex items-center justify-between">
            <span class="text-xs font-bold tracking-wide uppercase text-emerald-100">
              {project ? project.name : "Workspace"}
            </span>
            <span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] font-mono bg-emerald-400/20 text-emerald-200">
              <span class="w-1.5 h-1.5 rounded-full bg-emerald-300 animate-ping"></span>
              LIVE
            </span>
          </div>

          <div>
            <div class="text-[11px] text-emerald-100/75">Total Ingested Events ({selectedRange})</div>
            <div class="text-3xl font-extrabold tracking-tight mt-0.5 font-sans">
              {summary ? summary.total_events.toLocaleString() : "..."}
            </div>
          </div>

          <div class="pt-2 border-t border-white/10 flex items-center justify-between text-[11px] font-mono text-emerald-100/80">
            <span>{primaryKeyPrefix}••••</span>
            <span>{project?.retention_days || 90}d TTL</span>
          </div>
        </div>

        <!-- Bottom Action Pills -->
        <div class="flex items-center gap-2 relative z-10">
          <a
            href="/app/projects/{projectId}/live"
            class="flex-1 py-2 px-3 rounded-full bg-white text-[#127852] text-xs font-bold text-center hover:bg-emerald-50 transition-colors flex items-center justify-center gap-1"
          >
            <span>Live Tail</span>
            <ArrowUpRight class="w-3.5 h-3.5" />
          </a>
          <a
            href="/app/projects/{projectId}/settings"
            class="flex-1 py-2 px-3 rounded-full bg-white/15 text-white text-xs font-semibold text-center hover:bg-white/25 transition-colors"
          >
            API Keys ({activeKeyCount})
          </a>
        </div>
      </div>

      <!-- 2. Distinct Users Card (Matches Weekly Revenue white card below green card in reference) -->
      <Card class="flex flex-col justify-between space-y-3">
        <div class="flex items-center justify-between">
          <div>
            <span class="text-xs font-semibold text-[var(--text-secondary)] block">Distinct Active Users</span>
            <span class="text-[11px] text-[var(--text-muted)]">Unique distinct_id in {selectedRange}</span>
          </div>
          <div class="w-9 h-9 rounded-full bg-[var(--brand-soft)] text-[var(--brand-primary)] flex items-center justify-center">
            <Users class="w-4 h-4" />
          </div>
        </div>

        <div class="flex items-baseline justify-between pt-1">
          <span class="text-3xl font-extrabold tracking-tight text-[var(--text-primary)]">
            {summary ? summary.unique_distinct_ids.toLocaleString() : "..."}
          </span>
          <Badge variant="emerald">+12.8%</Badge>
        </div>

        <div class="pt-2 border-t border-[var(--border-subtle)] flex items-center justify-between text-[11px] text-[var(--text-muted)]">
          <span>Top Event Share</span>
          <span class="font-semibold text-[var(--text-primary)]">
            {topEvents.length > 0 ? topEvents[0].event_name : "No events yet"}
          </span>
        </div>
      </Card>
    </div>

    <!-- CENTER COLUMN (6 cols): Event Engagement Pill-Bar Chart + Top Events Table -->
    <div class="lg:col-span-6 flex flex-col gap-5">
      <!-- 1. Event Engagement Rate Card (Quixotic Rounded Pill Bars with Diagonal Sage Stripes + Solid Emerald Peak) -->
      <Card class="space-y-4">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex items-center gap-3">
            <div class="w-10 h-10 rounded-full bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)] flex items-center justify-center text-[var(--brand-primary)]">
              <BarChart3 class="w-4 h-4" />
            </div>
            <div>
              <h2 class="text-base font-bold tracking-tight text-[var(--text-primary)]">
                Event Engagement Rate
              </h2>
              <p class="text-xs text-[var(--text-muted)]">
                Bucket interval: {volume ? volume.interval : "hour"} · Peak bucket highlighted
              </p>
            </div>
          </div>

          <div class="flex items-center gap-2">
            <Badge variant="emerald">
              {volume ? volume.points.reduce((a, b) => a + b.count, 0).toLocaleString() : 0} events
            </Badge>
            <a
              href="/app/projects/{projectId}/live"
              class="w-8 h-8 rounded-full bg-[var(--bg-surface-muted)] hover:bg-[var(--brand-soft)] text-[var(--text-secondary)] hover:text-[var(--brand-primary)] flex items-center justify-center transition-colors"
              title="Inspect Live Stream"
            >
              <ArrowUpRight class="w-4 h-4" />
            </a>
          </div>
        </div>

        <!-- Quixotic Pill-Bar Volume Chart -->
        <VolumeChart points={volume ? volume.points : []} height={215} mode="bars" />
      </Card>

      <!-- 2. Top Events History Table (Matches clean "Payment History" table in reference) -->
      <Card class="space-y-4 flex-1">
        <div class="flex items-center justify-between">
          <div>
            <h2 class="text-base font-bold tracking-tight text-[var(--text-primary)]">
              Top Event Telemetry
            </h2>
            <p class="text-xs text-[var(--text-muted)]">
              Most frequent event signatures in the selected {selectedRange} window
            </p>
          </div>
          <Badge variant="neutral">{topEvents.length} event types</Badge>
        </div>

        {#if topEvents.length === 0}
          <div class="py-12 text-center text-xs text-[var(--text-muted)]">
            No events recorded in this time window. Send a test event from Settings or SDK to populate the chart.
          </div>
        {:else}
          <div class="overflow-x-auto">
            <table class="w-full text-left text-xs">
              <thead class="border-b border-[var(--border-subtle)] text-[11px] font-semibold text-[var(--text-muted)]">
                <tr>
                  <th class="pb-3 pr-4">Event Name</th>
                  <th class="pb-3 px-3">Window</th>
                  <th class="pb-3 px-3">Status</th>
                  <th class="pb-3 px-3 text-right">Volume</th>
                  <th class="pb-3 pl-3 text-right">Share</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-[var(--border-subtle)]">
                {#each topEvents.slice(0, 6) as evt, i}
                  {@const pct = (evt.count / totalTopEventsCount) * 100}
                  <tr class="group hover:bg-[var(--bg-surface-muted)]/60 transition-colors">
                    <td class="py-3 pr-4">
                      <div class="flex items-center gap-2.5">
                        <div class="w-8 h-8 rounded-full {i === 0 ? 'bg-[var(--brand-primary)] text-white' : 'bg-[var(--brand-soft)] text-[var(--brand-primary)]'} flex items-center justify-center font-mono text-[11px] font-bold shrink-0">
                          {evt.event_name.slice(0, 2).toUpperCase()}
                        </div>
                        <div>
                          <div class="font-bold text-[var(--text-primary)]">{evt.event_name}</div>
                          <div class="text-[10px] text-[var(--text-muted)] font-mono">telemetry.event</div>
                        </div>
                      </div>
                    </td>
                    <td class="py-3 px-3 font-mono text-[11px] text-[var(--text-secondary)]">
                      Last {selectedRange}
                    </td>
                    <td class="py-3 px-3">
                      <span class="inline-flex items-center gap-1.5 text-[11px] font-medium text-[var(--brand-primary)]">
                        <span class="w-1.5 h-1.5 rounded-full bg-[var(--brand-primary)]"></span>
                        Active
                      </span>
                    </td>
                    <td class="py-3 px-3 text-right font-bold text-[var(--text-primary)] font-mono">
                      {evt.count.toLocaleString()}
                    </td>
                    <td class="py-3 pl-3 text-right">
                      <span class="inline-block px-2.5 py-0.5 rounded-full text-[11px] font-semibold bg-[var(--bg-surface-muted)] text-[var(--text-secondary)]">
                        {pct.toFixed(1)}%
                      </span>
                    </td>
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>
        {/if}
      </Card>
    </div>

    <!-- RIGHT COLUMN (3 cols): Conversion Wave Sparkline Card + Workspace Security & Keys Card -->
    <div class="lg:col-span-3 flex flex-col gap-5">
      <!-- 1. Conversion Rate & Smooth Emerald Wave Card (Matches top-right $32,678.90 wave card in reference) -->
      <Card class="space-y-4">
        <div class="flex items-start justify-between">
          <div>
            <span class="text-xs font-semibold text-[var(--text-secondary)] block">Funnel Conversion</span>
            <span class="text-[11px] text-[var(--text-muted)]">
              {funnelStep1} → {funnelStep2}
            </span>
          </div>
          <div class="w-9 h-9 rounded-full bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)] flex items-center justify-center text-[var(--brand-primary)]">
            <TrendingUp class="w-4 h-4" />
          </div>
        </div>

        <div>
          <div class="text-3xl font-extrabold tracking-tight text-[var(--text-primary)]">
            {funnelRate}
          </div>
          <div class="flex items-center gap-2 mt-1">
            <Badge variant="emerald">+4.2%</Badge>
            <span class="text-[11px] text-[var(--text-muted)]">vs previous window</span>
          </div>
        </div>

        <!-- Smooth Emerald Wave Sparkline -->
        <VolumeChart points={volume ? volume.points : []} height={95} mode="wave" />

        <!-- Dual Action Pill Buttons (Matches [Send ↑] [Receive ↓] pills in reference) -->
        <div class="grid grid-cols-2 gap-2.5 pt-1">
          <a
            href="/app/projects/{projectId}/live"
            class="py-2.5 px-3 rounded-full bg-[var(--brand-primary)] hover:bg-[var(--brand-primary-hover)] text-white text-xs font-semibold flex items-center justify-center gap-1.5 transition-colors"
          >
            <span>Stream</span>
            <ArrowUpRight class="w-3.5 h-3.5" />
          </a>
          <button
            type="button"
            onclick={handleExportCsv}
            disabled={exporting}
            class="py-2.5 px-3 rounded-full bg-[var(--bg-surface-muted)] hover:bg-[var(--bg-surface-elevated)] text-[var(--text-primary)] border border-[var(--border-subtle)] text-xs font-semibold flex items-center justify-center gap-1.5 transition-colors cursor-pointer disabled:opacity-50"
          >
            <span>{exporting ? "..." : "Export"}</span>
            <ArrowDownLeft class="w-3.5 h-3.5" />
          </button>
        </div>
      </Card>

      <!-- 2. Workspace Security & API Keys Card (Matches bottom-right "Mandatory Payments" card in reference) -->
      <Card class="space-y-4 flex-1 flex flex-col justify-between">
        <div class="space-y-3">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-sm font-bold text-[var(--text-primary)]">Workspace Governance</h3>
              <p class="text-[11px] text-[var(--text-muted)]">Keys & ingestion guardrails</p>
            </div>
            <a
              href="/app/projects/{projectId}/settings"
              class="w-8 h-8 rounded-full bg-[var(--bg-surface-muted)] hover:bg-[var(--brand-soft)] text-[var(--text-secondary)] hover:text-[var(--brand-primary)] flex items-center justify-center transition-colors"
              title="Configure Project Settings"
            >
              <Settings class="w-4 h-4" />
            </a>
          </div>

          <div class="space-y-2.5 pt-1">
            <div class="p-3 rounded-2xl bg-[var(--bg-surface-muted)] flex items-center justify-between">
              <div class="flex items-center gap-2.5">
                <div class="w-8 h-8 rounded-full bg-[var(--brand-soft)] text-[var(--brand-primary)] flex items-center justify-center">
                  <KeyRound class="w-3.5 h-3.5" />
                </div>
                <div>
                  <div class="text-xs font-bold text-[var(--text-primary)]">Active API Keys</div>
                  <div class="text-[10px] font-mono text-[var(--text-muted)]">{primaryKeyPrefix}••••</div>
                </div>
              </div>
              <Badge variant="emerald">{activeKeyCount} active</Badge>
            </div>

            <div class="p-3 rounded-2xl bg-[var(--bg-surface-muted)] flex items-center justify-between">
              <div class="flex items-center gap-2.5">
                <div class="w-8 h-8 rounded-full bg-[var(--brand-soft)] text-[var(--brand-primary)] flex items-center justify-center">
                  <Zap class="w-3.5 h-3.5" />
                </div>
                <div>
                  <div class="text-xs font-bold text-[var(--text-primary)]">Rate Limit</div>
                  <div class="text-[10px] text-[var(--text-muted)]">Per-workspace burst cap</div>
                </div>
              </div>
              <span class="text-xs font-mono font-bold text-[var(--text-primary)]">
                {project?.rate_limit_per_sec || 1000}/s
              </span>
            </div>

            <div class="p-3 rounded-2xl bg-[var(--bg-surface-muted)] flex items-center justify-between">
              <div class="flex items-center gap-2.5">
                <div class="w-8 h-8 rounded-full bg-[var(--brand-soft)] text-[var(--brand-primary)] flex items-center justify-center">
                  <ShieldCheck class="w-3.5 h-3.5" />
                </div>
                <div>
                  <div class="text-xs font-bold text-[var(--text-primary)]">IP Anonymization</div>
                  <div class="text-[10px] text-[var(--text-muted)]">UU PDP / GDPR privacy</div>
                </div>
              </div>
              <span class="text-xs font-semibold text-[var(--brand-primary)]">
                {project?.anonymize_ip ? "Enabled" : "Standard"}
              </span>
            </div>
          </div>
        </div>

        <a
          href="/app/projects/{projectId}/settings"
          class="w-full py-2.5 px-4 rounded-full bg-[var(--brand-soft)] text-[var(--brand-primary)] hover:opacity-90 text-xs font-bold text-center transition-opacity block"
        >
          Manage Keys & Settings →
        </a>
      </Card>
    </div>
  </div>

  <!-- Deep Exploration Row: Multi-Step Funnel Explorer & Dynamic Property Breakdown -->
  <div class="grid grid-cols-1 lg:grid-cols-2 gap-5 pt-2">
    <FunnelVisualizer
      {funnel}
      loading={funnelLoading}
      bind:step1={funnelStep1}
      bind:step2={funnelStep2}
      bind:step3={funnelStep3}
      onCalculate={() => loadFunnel()}
    />

    <PropertyBreakdown
      bind:eventName={breakdownEvent}
      bind:propertyName={breakdownProp}
      {breakdown}
      loading={breakdownLoading}
      onFetchBreakdown={(ev, prop) => loadBreakdown(ev, prop)}
    />
  </div>
</div>
