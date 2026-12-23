<script lang="ts">
  import { ArrowUpRight, Users } from "lucide-svelte";
  import type { SummaryData } from "$lib/api";
  import Badge from "$lib/components/ui/Badge.svelte";
  import Card from "$lib/components/ui/Card.svelte";

  let {
    projectId,
    projectName = "Project",
    retentionDays = 90,
    rangeLabel,
    summary,
    primaryKeyPrefix,
    activeKeyCount,
    topEventName = null,
  }: {
    projectId: string;
    projectName?: string;
    retentionDays?: number;
    rangeLabel: string;
    summary: SummaryData | null;
    primaryKeyPrefix: string;
    activeKeyCount: number;
    topEventName?: string | null;
  } = $props();
</script>

<div class="lg:col-span-3 flex flex-col gap-5">
  <!-- 1. Forest Emerald Hero Project Card -->
  <div class="rounded-[24px] bg-gradient-to-br from-[#127852] via-[#106B49] to-[#0C5439] text-white p-6 shadow-[var(--shadow-bento)] flex flex-col justify-between relative overflow-hidden min-h-[260px]">
    <div class="w-36 h-36 rounded-full bg-white/5 absolute -right-10 -top-10 pointer-events-none"></div>
    <div class="w-24 h-24 rounded-full bg-emerald-300/10 absolute -left-8 -bottom-8 pointer-events-none"></div>

    <div class="flex items-center justify-between relative z-10">
      <div>
        <span class="text-xs font-semibold text-emerald-100/90 block">Project Overview</span>
        <span class="text-[11px] text-emerald-100/70">Live Activity Tracker</span>
      </div>
      <a
        href="/app/projects/{projectId}/settings"
        class="w-8 h-8 rounded-full bg-white/15 hover:bg-white/25 flex items-center justify-center text-white transition-colors"
        title="Project Settings"
      >
        <ArrowUpRight class="w-4 h-4" />
      </a>
    </div>

    <!-- Middle Card Inner Surface -->
    <div class="my-5 p-4 rounded-2xl bg-white/10 backdrop-blur-xs border border-white/15 space-y-3 relative z-10">
      <div class="flex items-center justify-between">
        <span class="text-xs font-bold tracking-wide uppercase text-emerald-100 truncate max-w-[140px]">
          {projectName}
        </span>
        <span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] font-mono bg-emerald-400/20 text-emerald-200">
          <span class="w-1.5 h-1.5 rounded-full bg-emerald-300 animate-ping"></span>
          LIVE
        </span>
      </div>

      <div class="min-w-0">
        <div class="text-[11px] text-emerald-100/75 truncate" title={`Total Recorded Activity (${rangeLabel})`}>
          Total Recorded Activity ({rangeLabel})
        </div>
        <div class="flex items-baseline gap-2.5 mt-0.5">
          <div class="text-3xl font-extrabold tracking-tight font-sans">
            {summary ? summary.total_events.toLocaleString() : "..."}
          </div>
          {#if summary?.events_delta_pct !== undefined}
            <span
              class="px-2 py-0.5 rounded-full text-[10px] font-mono font-bold {summary.events_delta_pct >= 0 ? 'bg-emerald-400/20 text-emerald-100' : 'bg-rose-400/25 text-rose-100'}"
              title="vs previous period"
            >
              {summary.events_delta_pct >= 0 ? "+" : ""}{summary.events_delta_pct}%
            </span>
          {/if}
        </div>
      </div>

      <div class="pt-2 border-t border-white/10 flex items-center justify-between text-[11px] text-emerald-100/80">
        <span class="font-mono">{primaryKeyPrefix}••••</span>
        <span>Saved {retentionDays} days</span>
      </div>
    </div>

    <!-- Bottom Action Pills -->
    <div class="flex items-center gap-2 relative z-10">
      <a
        href="/app/projects/{projectId}/live"
        class="flex-1 py-2 px-3 rounded-full bg-white text-[#127852] text-xs font-bold text-center hover:bg-emerald-50 transition-colors flex items-center justify-center gap-1"
      >
        <span>Live Feed</span>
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

  <!-- 2. Active Visitors Card -->
  <Card class="flex flex-col justify-between space-y-3">
    <div class="flex items-center justify-between">
      <div>
        <span class="text-xs font-semibold text-[var(--text-secondary)] block">Active People</span>
        <span class="text-[11px] text-[var(--text-muted)]">Unique visitors ({rangeLabel})</span>
      </div>
      <div class="w-9 h-9 rounded-full bg-[var(--brand-soft)] text-[var(--brand-primary)] flex items-center justify-center">
        <Users class="w-4 h-4" />
      </div>
    </div>

    <div class="flex items-baseline justify-between pt-1">
      <span class="text-3xl font-extrabold tracking-tight text-[var(--text-primary)]">
        {summary ? summary.unique_distinct_ids.toLocaleString() : "..."}
      </span>
      {#if summary?.users_delta_pct !== undefined}
        <Badge variant={summary.users_delta_pct >= 0 ? "emerald" : "rose"}>
          {summary.users_delta_pct >= 0 ? "+" : ""}{summary.users_delta_pct}%
        </Badge>
      {:else}
        <Badge variant="emerald">Active</Badge>
      {/if}
    </div>

    <div class="pt-2 border-t border-[var(--border-subtle)] flex items-center justify-between text-[11px] text-[var(--text-muted)]">
      <span>Most Popular Action</span>
      <span class="font-semibold text-[var(--text-primary)]">
        {topEventName || "No activity yet"}
      </span>
    </div>
  </Card>
</div>
