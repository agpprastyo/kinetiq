<script lang="ts">
  import Card from "$lib/components/ui/Card.svelte";
  import Badge from "$lib/components/ui/Badge.svelte";
  import Button from "$lib/components/ui/Button.svelte";
  import { PieChart, RefreshCw } from "lucide-svelte";
  import type { BreakdownItem } from "$lib/api";

  interface Props {
    eventName: string;
    propertyName: string;
    breakdown: BreakdownItem[];
    loading?: boolean;
    onFetchBreakdown: (eventName: string, propertyName: string) => void;
  }

  let {
    eventName = $bindable("page_view"),
    propertyName = $bindable("browser"),
    breakdown = [],
    loading = false,
    onFetchBreakdown
  }: Props = $props();

  function handleSubmit(e: SubmitEvent) {
    e.preventDefault();
    onFetchBreakdown(eventName.trim(), propertyName.trim());
  }

  const totalCount = $derived(
    breakdown.reduce((acc, curr) => acc + curr.count, 0) || 1
  );

  const commonProperties = ["browser", "os", "device", "plan", "country", "referrer"];
</script>

<Card class="space-y-4">
  <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2 pb-3 border-b border-[var(--border-subtle)]">
    <div>
      <h2 class="text-sm font-semibold text-[var(--text-primary)] flex items-center gap-2">
        <PieChart class="w-4 h-4 text-indigo-500" />
        Property Breakdown
      </h2>
      <p class="text-xs text-[var(--text-muted)] font-mono mt-0.5">Distribution by JSON event payload properties</p>
    </div>
    <Badge variant="neutral">{breakdown.length} unique values</Badge>
  </div>

  <!-- Breakdown Configuration Controls -->
  <form onsubmit={handleSubmit} class="p-3 rounded-lg bg-[var(--bg-canvas)] border border-[var(--border-subtle)] space-y-3">
    <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
      <div class="space-y-1">
        <label for="breakdown-event" class="text-[10px] uppercase font-mono font-bold text-[var(--text-muted)]">Event Name</label>
        <input
          id="breakdown-event"
          type="text"
          bind:value={eventName}
          placeholder="e.g. page_view"
          class="w-full px-2.5 py-1.5 rounded-md bg-[var(--input-bg)] border border-[var(--input-border)] text-xs font-mono text-[var(--input-text)] placeholder-[var(--text-muted)] focus:outline-none focus:border-indigo-500 transition-colors"
          required
        />
      </div>

      <div class="space-y-1">
        <label for="breakdown-prop" class="text-[10px] uppercase font-mono font-bold text-[var(--text-muted)]">Property Key</label>
        <input
          id="breakdown-prop"
          type="text"
          bind:value={propertyName}
          placeholder="e.g. browser"
          class="w-full px-2.5 py-1.5 rounded-md bg-[var(--input-bg)] border border-[var(--input-border)] text-xs font-mono text-[var(--input-text)] placeholder-[var(--text-muted)] focus:outline-none focus:border-indigo-500 transition-colors"
          required
        />
      </div>
    </div>

    <!-- Quick Pill Suggestions -->
    <div class="flex items-center gap-1.5 flex-wrap pt-1">
      <span class="text-[10px] font-mono text-[var(--text-muted)]">Presets:</span>
      {#each commonProperties as prop}
        <button
          type="button"
          onclick={() => {
            propertyName = prop;
            onFetchBreakdown(eventName.trim(), prop);
          }}
          class="px-2 py-0.5 rounded text-[11px] font-mono transition-colors cursor-pointer {propertyName === prop ? 'bg-indigo-500/20 text-indigo-400 border border-indigo-500/30' : 'bg-[var(--bg-surface-elevated)] text-[var(--text-secondary)] hover:text-[var(--text-primary)] border border-[var(--border-subtle)]'}"
        >
          {prop}
        </button>
      {/each}
    </div>

    <div class="flex justify-end pt-1">
      <Button type="submit" variant="secondary" size="sm" {loading}>
        <RefreshCw class="w-3.5 h-3.5 mr-1.5 {loading ? 'animate-spin' : ''}" />
        Run Breakdown
      </Button>
    </div>
  </form>

  <!-- Table Breakdown Display -->
  {#if loading}
    <div class="py-8 text-center text-xs font-mono text-[var(--text-muted)] animate-pulse">
      CALCULATING PROPERTY BREAKDOWN...
    </div>
  {:else if breakdown.length === 0}
    <div class="py-8 text-center text-xs text-[var(--text-muted)] font-mono">
      No breakdown records found for event "{eventName}" and property "{propertyName}".
    </div>
  {:else}
    <div class="space-y-3 pt-1">
      {#each breakdown as item}
        {@const pct = (item.count / totalCount) * 100}
        <div class="space-y-1 group">
          <div class="flex items-center justify-between text-xs font-mono">
            <span class="font-medium text-[var(--text-secondary)] group-hover:text-indigo-400 transition-colors truncate max-w-[240px]">
              {item.property_value || "(empty / null)"}
            </span>
            <div class="flex items-center gap-2">
              <span class="text-[var(--text-primary)] font-bold">{item.count.toLocaleString()}</span>
              <span class="text-[var(--text-muted)] text-[11px] w-12 text-right">{pct.toFixed(1)}%</span>
            </div>
          </div>
          <div class="w-full h-1.5 rounded-full bg-[var(--bg-surface-elevated)] overflow-hidden">
            <div
              class="h-full rounded-full bg-gradient-to-r from-indigo-500 to-sky-400 transition-all duration-300"
              style="width: {pct}%;"
            ></div>
          </div>
        </div>
      {/each}
    </div>
  {/if}
</Card>
