<script lang="ts">
  import { onMount, onDestroy } from "svelte";
  import { page } from "$app/state";
  import {
    api,
    type Project,
    type SummaryData,
    type TopEventItem,
    type VolumeData,
    type FunnelData,
    type BreakdownItem,
  } from "$lib/api";
  import Button from "$lib/components/ui/Button.svelte";
  import Badge from "$lib/components/ui/Badge.svelte";
  import Card from "$lib/components/ui/Card.svelte";
  import MetricCard from "$lib/components/ui/MetricCard.svelte";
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
    Clock
  } from "lucide-svelte";

  const projectId = page.params.projectId as string;

  let project = $state<Project | null>(null);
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
    // Abort previous in-flight requests to eliminate race conditions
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
      const [projData, sumData, topData, volData] = await Promise.all([
        project ? Promise.resolve(project) : api.getProject(projectId),
        api.getSummary(projectId, from, to, signal).catch(() => ({ total_events: 0, unique_distinct_ids: 0 })),
        api.getTopEvents(projectId, from, to, 10, signal).catch(() => []),
        api.getVolume(projectId, from, to, selectedRange === "1h" ? "minute" : "hour", signal).catch(() => ({ interval: "hour", points: [] })),
      ]);

      if (signal.aborted) return;

      project = projData;
      summary = sumData;
      topEvents = Array.isArray(topData) ? topData : (topData && Array.isArray((topData as any).items) ? (topData as any).items : []);
      volume = volData;

      // Auto-set breakdown event to top event if available
      if (topEvents.length > 0 && breakdownEvent === "page_view") {
        breakdownEvent = topEvents[0].event_name;
      }

      // Load Funnel and Breakdown concurrently
      await Promise.all([
        loadFunnel(signal),
        loadBreakdown(breakdownEvent, breakdownProp, signal)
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
      breakdown = await api.getPropertyBreakdown(projectId, evName, propName, from, to, 10, signal).catch(() => []);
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
      a.download = `streampulse-${projectId}-${selectedRange}.csv`;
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

  onMount(() => {
    loadData();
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

  const topEventShare = $derived.by(() => {
    if (topEvents.length === 0 || !summary || summary.total_events === 0) return "0%";
    const pct = ((topEvents[0].count / summary.total_events) * 100).toFixed(1);
    return `${pct}%`;
  });

  const totalTopEventsCount = $derived(
    topEvents.reduce((acc, curr) => acc + curr.count, 0) || 1
  );
</script>

<div class="space-y-6">
  <!-- Sticky Toolbar -->
  <div class="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between pb-2 border-b border-[var(--border-subtle)]">
    <div>
      <div class="flex items-center gap-3">
        <h1 class="text-xl font-bold tracking-tight text-[var(--text-primary)] flex items-center gap-2">
          {project ? project.name : "Loading project..."}
        </h1>
        {#if project}
          <Badge variant={project.status === "active" ? "emerald" : "neutral"} pulse={project.status === "active"}>
            {project.status}
          </Badge>
        {/if}
      </div>

      <div class="mt-1 flex items-center gap-2 text-xs font-mono text-[var(--text-muted)]">
        <span>ID: {projectId}</span>
        <button
          onclick={copyProjectId}
          class="inline-flex items-center gap-1 hover:text-[var(--text-primary)] transition-colors cursor-pointer"
          title="Copy Project ID"
        >
          {#if copied}
            <Check class="w-3 h-3 text-emerald-500" />
            <span class="text-emerald-500 text-[11px]">Copied</span>
          {:else}
            <Copy class="w-3 h-3" />
          {/if}
        </button>
      </div>
    </div>

    <!-- Actions / Range Filter Toolbar -->
    <div class="flex flex-wrap items-center gap-2.5">
      <!-- Time Range Switcher -->
      <Tabs items={timeRanges} selected={selectedRange} onSelect={handleRangeChange} />

      <div class="h-4 w-[1px] bg-[var(--border-subtle)] hidden sm:block"></div>

      <!-- Action Buttons -->
      <a href="/app/projects/{projectId}/live">
        <Button variant="secondary" size="md">
          <Radio class="w-3.5 h-3.5 text-emerald-500 animate-pulse" />
          Live Stream
        </Button>
      </a>

      <Button
        variant="secondary"
        size="md"
        onclick={handleExportCsv}
        loading={exporting}
        title="Export CSV"
      >
        <Download class="w-3.5 h-3.5 text-[var(--text-muted)]" />
        Export
      </Button>

      <Button
        variant="secondary"
        size="md"
        onclick={() => loadData(true)}
        loading={refreshing}
        title="Refresh data"
      >
        <RefreshCw class="w-3.5 h-3.5 text-[var(--text-muted)] {refreshing ? 'animate-spin' : ''}" />
      </Button>
    </div>
  </div>

  {#if error}
    <div class="rounded-xl border border-rose-500/30 bg-rose-500/10 p-4 text-xs font-mono text-rose-500 flex items-center justify-between">
      <span>{error}</span>
      <Button variant="danger" size="sm" onclick={() => loadData(true)}>Retry</Button>
    </div>
  {/if}

  <!-- Cache Status Banner -->
  <div class="flex items-center gap-2 text-xs font-mono text-[var(--text-muted)] px-1">
    <Clock class="w-3.5 h-3.5 text-indigo-500" />
    <span>Queries cached for up to 45s via Redis high-speed cache. Stale requests aborted via AbortController.</span>
  </div>

  <!-- 4-Column KPI Metrics Grid -->
  <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
    <!-- Total Events -->
    <MetricCard
      title="Total Ingested"
      value={summary ? summary.total_events : "..."}
      subtext={`Within ${selectedRange} window`}
    >
      {#snippet icon()}
        <Activity class="w-4 h-4" />
      {/snippet}
    </MetricCard>

    <!-- Unique Users -->
    <MetricCard
      title="Distinct Users"
      value={summary ? summary.unique_distinct_ids : "..."}
      subtext="Unique distinct_id count"
    >
      {#snippet icon()}
        <Users class="w-4 h-4" />
      {/snippet}
    </MetricCard>

    <!-- Top Event Occurrence & Share -->
    <MetricCard
      title="Top Event Name"
      value={topEvents.length > 0 ? topEvents[0].event_name : "None"}
      subtext={topEvents.length > 0 ? `${topEvents[0].count.toLocaleString()} (${topEventShare})` : "No events"}
    >
      {#snippet icon()}
        <Zap class="w-4 h-4" />
      {/snippet}
    </MetricCard>

    <!-- Funnel Conversion -->
    <MetricCard
      title="Funnel Conversion"
      value={funnelRate}
      subtext={funnel && funnel.steps.length >= 2 ? `${funnel.steps[0].event_name} → ${funnel.steps[funnel.steps.length - 1].event_name}` : "Step 1 to final step"}
      trend={funnel && funnel.steps.length > 0 && funnel.steps[funnel.steps.length - 1].conversion_rate > 50 ? "up" : "neutral"}
    >
      {#snippet icon()}
        <TrendingUp class="w-4 h-4" />
      {/snippet}
    </MetricCard>
  </div>

  <!-- Event Volume Chart Section -->
  <Card class="space-y-4">
    <div class="flex items-center justify-between">
      <div>
        <h2 class="text-sm font-semibold tracking-wide text-[var(--text-primary)] flex items-center gap-2">
          <BarChart3 class="w-4 h-4 text-indigo-500" />
          Event Volume Timeline
        </h2>
        <p class="text-xs text-[var(--text-muted)] font-mono mt-0.5">
          Bucket interval: {volume ? volume.interval : "loading..."}
        </p>
      </div>

      {#if volume && volume.points.length > 0}
        <Badge variant="indigo">
          {volume.points.reduce((acc, p) => acc + p.count, 0).toLocaleString()} total points
        </Badge>
      {/if}
    </div>

    <VolumeChart points={volume ? volume.points : []} height={190} />
  </Card>

  <!-- Deep Analytics Split: Top Events & Funnel Conversion -->
  <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
    <!-- Top Events Leaderboard -->
    <Card class="space-y-4">
      <div class="flex items-center justify-between pb-3 border-b border-[var(--border-subtle)]">
        <div>
          <h2 class="text-sm font-semibold text-[var(--text-primary)] flex items-center gap-2">
            <Layers class="w-4 h-4 text-indigo-500" />
            Top Event Distribution
          </h2>
          <p class="text-xs text-[var(--text-muted)] font-mono mt-0.5">Relative volume per event name</p>
        </div>
        <Badge variant="neutral">{topEvents.length} types</Badge>
      </div>

      {#if topEvents.length === 0}
        <div class="py-12 text-center text-xs text-[var(--text-muted)] font-mono">
          No events recorded in this time range.
        </div>
      {:else}
        <div class="space-y-3">
          {#each topEvents as evt}
            {@const pct = (evt.count / totalTopEventsCount) * 100}
            <div class="space-y-1 group">
              <div class="flex items-center justify-between text-xs font-mono">
                <span class="font-medium text-[var(--text-secondary)] group-hover:text-indigo-500 transition-colors truncate max-w-[240px]">
                  {evt.event_name}
                </span>
                <div class="flex items-center gap-2">
                  <span class="text-[var(--text-primary)] font-bold">{evt.count.toLocaleString()}</span>
                  <span class="text-[var(--text-muted)] text-[11px] w-12 text-right">{pct.toFixed(1)}%</span>
                </div>
              </div>
              <div class="w-full h-1.5 rounded-full bg-[var(--bg-surface-elevated)] overflow-hidden">
                <div
                  class="h-full rounded-full bg-gradient-to-r from-indigo-600 to-indigo-400 transition-all duration-300"
                  style="width: {pct}%;"
                ></div>
              </div>
            </div>
          {/each}
        </div>
      {/if}
    </Card>

    <!-- Conversion Funnel Analysis -->
    <FunnelVisualizer
      {funnel}
      loading={funnelLoading}
      bind:step1={funnelStep1}
      bind:step2={funnelStep2}
      bind:step3={funnelStep3}
      onCalculate={() => loadFunnel()}
    />
  </div>

  <!-- Dynamic Property Breakdown Section -->
  <div class="grid grid-cols-1 gap-6">
    <PropertyBreakdown
      bind:eventName={breakdownEvent}
      bind:propertyName={breakdownProp}
      {breakdown}
      loading={breakdownLoading}
      onFetchBreakdown={(ev, prop) => loadBreakdown(ev, prop)}
    />
  </div>
</div>
