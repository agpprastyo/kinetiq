<script lang="ts">
  import type { PlatformOverview } from "$lib/api";
  import { Zap, Activity, Building2, AlertOctagon, Database, Server } from "lucide-svelte";

  interface Props {
    overview: PlatformOverview | null;
    loading: boolean;
  }

  let { overview, loading }: Props = $props();
</script>

<div class="space-y-6">
  {#if loading}
    <div class="grid grid-cols-1 md:grid-cols-4 gap-4">
      {#each Array(4) as _}
        <div class="h-32 rounded-2xl bg-zinc-900/60 border border-zinc-800 animate-pulse"></div>
      {/each}
    </div>
  {:else if overview}
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
      <div class="p-5 rounded-2xl bg-zinc-950 border border-zinc-800 space-y-2">
        <div class="flex items-center justify-between text-xs font-mono text-zinc-400">
          <span>Total Events Ingested</span>
          <Zap class="w-4 h-4 text-amber-400" />
        </div>
        <div class="text-3xl font-extrabold text-white font-mono">{overview.total_events.toLocaleString()}</div>
        <div class="text-[11px] text-zinc-500 font-mono">Postgres Permanent Store</div>
      </div>

      <div class="p-5 rounded-2xl bg-zinc-950 border border-zinc-800 space-y-2">
        <div class="flex items-center justify-between text-xs font-mono text-zinc-400">
          <span>Redis Stream Lag</span>
          <Activity class="w-4 h-4 text-emerald-400" />
        </div>
        <div class="text-3xl font-extrabold text-white font-mono">{overview.live_stream_lag.toLocaleString()}</div>
        <div class="text-[11px] text-zinc-500 font-mono">Stream: events:stream</div>
      </div>

      <div class="p-5 rounded-2xl bg-zinc-950 border border-zinc-800 space-y-2">
        <div class="flex items-center justify-between text-xs font-mono text-zinc-400">
          <span>Active Organizations</span>
          <Building2 class="w-4 h-4 text-blue-400" />
        </div>
        <div class="text-3xl font-extrabold text-white font-mono">{overview.total_organizations}</div>
        <div class="text-[11px] text-zinc-500 font-mono">{overview.total_projects} Projects • {overview.total_users} Users</div>
      </div>

      <div class="p-5 rounded-2xl bg-zinc-950 border border-zinc-800 space-y-2">
        <div class="flex items-center justify-between text-xs font-mono text-zinc-400">
          <span>Dead Letter Count</span>
          <AlertOctagon class="w-4 h-4 text-rose-400" />
        </div>
        <div class="text-3xl font-extrabold text-rose-400 font-mono">{overview.total_dead_letters}</div>
        <div class="text-[11px] text-zinc-500 font-mono">Poison messages in DLQ</div>
      </div>
    </div>

    <!-- Infrastructure Panels -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <div class="p-6 rounded-2xl bg-zinc-950 border border-zinc-800 space-y-4">
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-2">
            <Database class="w-4 h-4 text-blue-400" />
            <h3 class="text-sm font-bold text-white font-mono">PostgreSQL Pgxpool Health</h3>
          </div>
          <span class="px-2 py-0.5 rounded text-[10px] font-mono font-bold bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 uppercase">
            {overview.system_health}
          </span>
        </div>

        <div class="grid grid-cols-4 gap-2 pt-2 text-center font-mono">
          <div class="p-3 rounded-xl bg-zinc-900 border border-zinc-800/80">
            <div class="text-[10px] text-zinc-400">Acquired</div>
            <div class="text-base font-bold text-white">{overview.database_stats.acquired_conns}</div>
          </div>
          <div class="p-3 rounded-xl bg-zinc-900 border border-zinc-800/80">
            <div class="text-[10px] text-zinc-400">Idle</div>
            <div class="text-base font-bold text-white">{overview.database_stats.idle_conns}</div>
          </div>
          <div class="p-3 rounded-xl bg-zinc-900 border border-zinc-800/80">
            <div class="text-[10px] text-zinc-400">Total</div>
            <div class="text-base font-bold text-white">{overview.database_stats.total_conns}</div>
          </div>
          <div class="p-3 rounded-xl bg-zinc-900 border border-zinc-800/80">
            <div class="text-[10px] text-zinc-400">Max Limit</div>
            <div class="text-base font-bold text-white">{overview.database_stats.max_conns}</div>
          </div>
        </div>
      </div>

      <div class="p-6 rounded-2xl bg-zinc-950 border border-zinc-800 space-y-4">
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-2">
            <Server class="w-4 h-4 text-emerald-400" />
            <h3 class="text-sm font-bold text-white font-mono">Worker Consumers</h3>
          </div>
          <span class="px-2 py-0.5 rounded text-[10px] font-mono font-bold bg-blue-500/15 text-blue-400 border border-blue-500/30">
            Consumer Groups
          </span>
        </div>

        <div class="space-y-3 pt-2 font-mono">
          <div class="flex items-center justify-between p-3.5 rounded-xl bg-zinc-900 border border-zinc-800/80">
            <span class="text-xs text-zinc-300">Active Consumer Threads</span>
            <span class="text-base font-bold text-emerald-400">{overview.active_workers_count}</span>
          </div>
          <div class="flex items-center justify-between p-3.5 rounded-xl bg-zinc-900 border border-zinc-800/80">
            <span class="text-xs text-zinc-300">Last Telemetry Snapshot</span>
            <span class="text-xs text-zinc-400">{new Date(overview.timestamp).toLocaleTimeString()}</span>
          </div>
        </div>
      </div>
    </div>
  {/if}
</div>
