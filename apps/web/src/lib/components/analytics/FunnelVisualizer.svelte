<script lang="ts">
  import Card from "$lib/components/ui/Card.svelte";
  import Badge from "$lib/components/ui/Badge.svelte";
  import Button from "$lib/components/ui/Button.svelte";
  import { Filter, ArrowDownRight } from "lucide-svelte";
  import type { FunnelData } from "$lib/api";

  interface Props {
    funnel: FunnelData | null;
    loading?: boolean;
    step1: string;
    step2: string;
    step3: string;
    onCalculate: (s1: string, s2: string, s3: string) => void;
  }

  let {
    funnel,
    loading = false,
    step1 = $bindable(),
    step2 = $bindable(),
    step3 = $bindable(),
    onCalculate
  }: Props = $props();

  function handleSubmit(e: SubmitEvent) {
    e.preventDefault();
    onCalculate(step1, step2, step3);
  }

  const stepStats = $derived.by(() => {
    if (!funnel || !funnel.steps || funnel.steps.length === 0) return [];
    return funnel.steps.map((st, i, arr) => {
      if (i === 0) {
        return {
          ...st,
          stepToStepRate: 100,
          dropOff: 0
        };
      }
      const prev = arr[i - 1];
      const stepRate = prev.count > 0 ? (st.count / prev.count) * 100 : 0;
      const dropOffCount = Math.max(0, prev.count - st.count);
      return {
        ...st,
        stepToStepRate: stepRate,
        dropOff: dropOffCount
      };
    });
  });
</script>

<Card class="space-y-4">
  <div class="flex items-center justify-between">
    <div class="flex items-center gap-2.5">
      <div class="w-8 h-8 rounded-full bg-[var(--bg-surface-elevated)] border border-[var(--border-subtle)] flex items-center justify-center text-[var(--primary-emerald)]">
        <Filter class="w-4 h-4" />
      </div>
      <div>
        <h2 class="text-sm font-semibold text-[var(--text-primary)]">Sequential Conversion Funnel</h2>
        <p class="text-[11px] text-[var(--text-muted)]">Progressive steps & drop-offs per distinct ID</p>
      </div>
    </div>
  </div>

  <!-- Funnel Configuration Form -->
  <form onsubmit={handleSubmit} class="p-3.5 rounded-2xl bg-[var(--bg-surface-elevated)] border border-[var(--border-subtle)] space-y-3">
    <div class="grid grid-cols-1 sm:grid-cols-3 gap-2.5">
      <div class="space-y-1">
        <label for="funnel-s1" class="text-[11px] font-medium text-[var(--text-muted)]">Step 1</label>
        <input
          id="funnel-s1"
          type="text"
          bind:value={step1}
          placeholder="e.g. page_view"
          class="w-full px-3 py-1.5 rounded-xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-xs text-[var(--text-primary)] placeholder-[var(--text-muted)] focus:outline-none focus:border-[var(--primary-emerald)] transition-colors"
          required
        />
      </div>
      <div class="space-y-1">
        <label for="funnel-s2" class="text-[11px] font-medium text-[var(--text-muted)]">Step 2</label>
        <input
          id="funnel-s2"
          type="text"
          bind:value={step2}
          placeholder="e.g. signup"
          class="w-full px-3 py-1.5 rounded-xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-xs text-[var(--text-primary)] placeholder-[var(--text-muted)] focus:outline-none focus:border-[var(--primary-emerald)] transition-colors"
          required
        />
      </div>
      <div class="space-y-1">
        <label for="funnel-s3" class="text-[11px] font-medium text-[var(--text-muted)]">Step 3 (Opsional)</label>
        <input
          id="funnel-s3"
          type="text"
          bind:value={step3}
          placeholder="e.g. checkout"
          class="w-full px-3 py-1.5 rounded-xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-xs text-[var(--text-primary)] placeholder-[var(--text-muted)] focus:outline-none focus:border-[var(--primary-emerald)] transition-colors"
        />
      </div>
    </div>

    <div class="flex justify-end">
      <Button type="submit" variant="primary" size="sm" {loading}>
        Hitung Funnel
      </Button>
    </div>
  </form>

  {#if !funnel || funnel.steps.length === 0}
    <div class="py-8 text-center text-xs text-[var(--text-muted)]">
      Masukkan tahapan event di atas untuk menganalisis rasio konversi.
    </div>
  {:else}
    <div class="space-y-3 pt-1">
      {#each stepStats as st, i}
        {#if i > 0}
          <div class="flex items-center justify-between px-3 text-[11px] text-[var(--text-muted)]">
            <div class="flex items-center gap-1 text-rose-500">
              <ArrowDownRight class="w-3.5 h-3.5" />
              <span>Drop-off: {st.dropOff.toLocaleString()} users</span>
            </div>
            <div class="flex items-center gap-1 text-[var(--text-secondary)]">
              <span>Step conversion:</span>
              <span class="font-bold text-[var(--text-primary)]">{st.stepToStepRate.toFixed(1)}%</span>
            </div>
          </div>
        {/if}

        <div class="p-3.5 rounded-2xl bg-[var(--bg-surface-elevated)] border border-[var(--border-subtle)] space-y-2">
          <div class="flex items-center justify-between text-xs">
            <div class="flex items-center gap-2">
              <Badge variant="emerald">Step {st.step}</Badge>
              <span class="font-semibold text-[var(--text-primary)]">{st.event_name}</span>
            </div>
            <div class="flex items-center gap-2">
              <span class="font-bold text-[var(--text-primary)]">{st.count.toLocaleString()} users</span>
              <span class="px-2 py-0.5 rounded-full text-[11px] font-semibold bg-[var(--primary-tint)] text-[var(--primary-emerald)]">
                {st.conversion_rate.toFixed(1)}%
              </span>
            </div>
          </div>

          <div class="w-full h-2 rounded-full bg-[var(--bg-surface)] overflow-hidden">
            <div
              class="h-full rounded-full bg-[var(--primary-emerald)] transition-all duration-300"
              style="width: {st.conversion_rate}%;"
            ></div>
          </div>
        </div>
      {/each}
    </div>
  {/if}
</Card>
