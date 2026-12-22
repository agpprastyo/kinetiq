<script lang="ts">
  import Card from "$lib/components/ui/Card.svelte";
  import Badge from "$lib/components/ui/Badge.svelte";
  import type { BreakdownItem } from "$lib/api";
  import { FileText, Megaphone, Share2 } from "lucide-svelte";

  interface Props {
    topPages: BreakdownItem[];
    utmSources: BreakdownItem[];
    utmCampaigns: BreakdownItem[];
    loading?: boolean;
  }

  let {
    topPages = [],
    utmSources = [],
    utmCampaigns = [],
    loading = false,
  }: Props = $props();
</script>

{#snippet breakdownList(items: BreakdownItem[], empty: string)}
  {#if loading}
    <div class="py-4 text-center text-xs text-[var(--text-muted)]">Loading...</div>
  {:else if !items || items.length === 0}
    <div class="py-4 text-center text-xs text-[var(--text-muted)]">{empty}</div>
  {:else}
    {#each items.slice(0, 5) as item}
      <div class="flex items-center justify-between gap-2 p-2 rounded-xl bg-[var(--bg-surface-muted)]/60 text-xs">
        <span class="font-mono text-[var(--text-primary)] truncate">{item.value || "(direct)"}</span>
        <span class="font-mono font-bold text-[var(--text-primary)] shrink-0">
          {item.count.toLocaleString()}
        </span>
      </div>
    {/each}
  {/if}
{/snippet}

<div class="grid grid-cols-1 lg:grid-cols-3 gap-5 pt-2" data-testid="web-traffic-cards">
  <Card class="space-y-3">
    <div class="flex items-center justify-between">
      <div class="flex items-center gap-2.5">
        <FileText class="w-4 h-4 text-[var(--brand-primary)]" />
        <h3 class="text-sm font-bold text-[var(--text-primary)]">Top Pages ($pageview)</h3>
      </div>
      <Badge variant="neutral">Autocapture</Badge>
    </div>
    {@render breakdownList(topPages, "No $pageview paths recorded yet.")}
  </Card>

  <Card class="space-y-3">
    <div class="flex items-center justify-between">
      <div class="flex items-center gap-2.5">
        <Share2 class="w-4 h-4 text-[var(--brand-primary)]" />
        <h3 class="text-sm font-bold text-[var(--text-primary)]">UTM Sources</h3>
      </div>
      <Badge variant="neutral">utm_source</Badge>
    </div>
    {@render breakdownList(utmSources, "No utm_source parameters yet.")}
  </Card>

  <Card class="space-y-3">
    <div class="flex items-center justify-between">
      <div class="flex items-center gap-2.5">
        <Megaphone class="w-4 h-4 text-[var(--brand-primary)]" />
        <h3 class="text-sm font-bold text-[var(--text-primary)]">UTM Campaigns</h3>
      </div>
      <Badge variant="neutral">utm_campaign</Badge>
    </div>
    {@render breakdownList(utmCampaigns, "No utm_campaign parameters yet.")}
  </Card>
</div>
