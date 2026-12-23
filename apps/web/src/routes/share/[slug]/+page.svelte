<script lang="ts">
  import { onMount } from "svelte";
  import { page } from "$app/state";
  import { api, type PublicDashboardData } from "$lib/api";
  import Card from "$lib/components/ui/Card.svelte";
  import Badge from "$lib/components/ui/Badge.svelte";
  import VolumeChart from "$lib/components/ui/VolumeChart.svelte";
  import { BarChart3, Activity, Users, Globe } from "lucide-svelte";

  const slug = $derived(page.params.slug || "");

  let loading = $state(true);
  let error = $state("");
  let data = $state<PublicDashboardData | null>(null);

  async function loadPublic() {
    if (!slug) {
      error = "Invalid dashboard link.";
      loading = false;
      return;
    }
    loading = true;
    error = "";
    try {
      data = await api.getPublicDashboard(slug);
    } catch (err: any) {
      error = err?.message || "This shared dashboard was not found or has expired.";
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    loadPublic();
  });
</script>

<svelte:head>
  <title>{data ? `${data.title} — Kinetiq` : "Shared Dashboard — Kinetiq"}</title>
</svelte:head>

<div class="min-h-screen bg-[var(--bg-canvas)] text-[var(--text-primary)] flex flex-col">
  <header class="border-b border-[var(--border-subtle)] bg-[var(--bg-surface)]">
    <div class="max-w-5xl mx-auto px-4 sm:px-6 py-4 flex flex-wrap items-center justify-between gap-3">
      <div class="flex items-center gap-3">
        <div class="w-9 h-9 rounded-full bg-[var(--brand-soft)] text-[var(--brand-primary)] flex items-center justify-center">
          <Globe class="w-4 h-4" />
        </div>
        <div>
          <h1 class="text-lg font-bold tracking-tight">
            {data ? data.title : "Shared Dashboard"}
          </h1>
          <p class="text-xs text-[var(--text-muted)]">
            Read-only aggregate analytics · Zero PII
          </p>
        </div>
      </div>

      {#if data}
        <div class="flex items-center gap-2">
          <Badge variant="emerald">Last {data.range}</Badge>
          <Badge variant="neutral">Live</Badge>
        </div>
      {/if}
    </div>
  </header>

  <main class="flex-1 max-w-5xl w-full mx-auto px-4 sm:px-6 py-6 space-y-5">
    {#if loading}
      <Card class="py-16 text-center text-xs text-[var(--text-muted)]">
        Loading shared dashboard...
      </Card>
    {:else if error}
      <Card class="py-16 text-center space-y-2">
        <p class="text-sm font-semibold text-rose-600 dark:text-rose-400">Dashboard Unavailable</p>
        <p class="text-xs text-[var(--text-muted)]">{error}</p>
      </Card>
    {:else if data}
      <!-- Aggregate KPI Cards -->
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <Card class="flex items-center justify-between">
          <div>
            <p class="text-xs font-medium text-[var(--text-muted)]">Total Recorded Activity</p>
            <p class="mt-1 text-2xl font-bold tracking-tight">
              {data.summary.total_events.toLocaleString()}
            </p>
          </div>
          <div class="w-10 h-10 rounded-full bg-[var(--bg-surface-muted)] flex items-center justify-center text-[var(--brand-primary)]">
            <Activity class="w-4 h-4" />
          </div>
        </Card>

        <Card class="flex items-center justify-between">
          <div>
            <p class="text-xs font-medium text-[var(--text-muted)]">Active People</p>
            <p class="mt-1 text-2xl font-bold tracking-tight">
              {data.summary.unique_distinct_ids.toLocaleString()}
            </p>
          </div>
          <div class="w-10 h-10 rounded-full bg-[var(--bg-surface-muted)] flex items-center justify-center text-[var(--brand-primary)]">
            <Users class="w-4 h-4" />
          </div>
        </Card>
      </div>

      {#if data.volume}
        <Card class="space-y-4">
          <div class="flex items-center justify-between gap-3">
            <div class="flex items-center gap-3">
              <div class="w-9 h-9 rounded-full bg-[var(--bg-surface-muted)] flex items-center justify-center text-[var(--brand-primary)]">
                <BarChart3 class="w-4 h-4" />
              </div>
              <div>
                <h2 class="text-base font-bold tracking-tight">Activity Over Time</h2>
                <p class="text-xs text-[var(--text-muted)]">Grouped by {data.volume.interval}</p>
              </div>
            </div>
            <Badge variant="emerald">
              {data.volume.points.reduce((acc, p) => acc + p.count, 0).toLocaleString()} total
            </Badge>
          </div>

          <VolumeChart points={data.volume.points} annotations={data.annotations ?? []} height={220} mode="bars" />
        </Card>
      {/if}

      {#if data.top_events && data.top_events.length > 0}
        <Card class="space-y-3">
          <div class="flex items-center justify-between">
            <h2 class="text-base font-bold tracking-tight">Most Frequent Actions</h2>
            <Badge variant="neutral">{data.top_events.length} actions</Badge>
          </div>
          <div class="divide-y divide-[var(--border-subtle)]">
            {#each data.top_events as item}
              <div class="py-2.5 flex items-center justify-between text-xs">
                <span class="font-medium text-[var(--text-primary)]">{item.event_name}</span>
                <span class="font-mono text-[var(--text-secondary)]">{item.count.toLocaleString()}</span>
              </div>
            {/each}
          </div>
        </Card>
      {/if}
    {/if}
  </main>

  <footer class="border-t border-[var(--border-subtle)] bg-[var(--bg-surface)] py-4">
    <div class="max-w-5xl mx-auto px-4 sm:px-6 flex items-center justify-between text-xs text-[var(--text-muted)]">
      <span>Aggregate metrics only · No personal data exposed</span>
      <a
        href="https://github.com/agpprastyo/kinetiq"
        target="_blank"
        rel="noopener noreferrer"
        class="font-semibold text-[var(--text-secondary)] hover:text-[var(--brand-primary)] transition-colors"
      >
        Powered by Kinetiq
      </a>
    </div>
  </footer>
</div>
