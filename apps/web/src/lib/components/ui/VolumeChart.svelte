<script lang="ts">
  import type { ProjectAnnotation, VolumePoint } from "$lib/api";

  interface Props {
    points: VolumePoint[];
    annotations?: ProjectAnnotation[];
    height?: number;
    mode?: "bars" | "wave";
  }

  let { points = [], annotations = [], height = 200, mode = "bars" }: Props = $props();

  let hoveredPoint = $state<VolumePoint | null>(null);
  let hoveredIndex = $state<number | null>(null);

  // Sample down or bucket up to 8-12 clean pill bars for the Quixotic Pill-Bar aesthetic
  let barBuckets = $derived.by(() => {
    if (!points || points.length === 0) return [];
    const maxBars = 8;
    if (points.length <= maxBars) return points;
    const chunkSize = Math.ceil(points.length / maxBars);
    const result: VolumePoint[] = [];
    for (let i = 0; i < points.length; i += chunkSize) {
      const slice = points.slice(i, i + chunkSize);
      const sum = slice.reduce((acc, p) => acc + p.count, 0);
      result.push({
        timestamp: slice[0].timestamp || (slice[0] as any).bucket,
        count: sum,
      });
    }
    return result;
  });

  // Map annotations onto the closest bar bucket by occurred_at timestamp
  let bucketAnnotations = $derived.by(() => {
    const map = new Map<number, ProjectAnnotation[]>();
    if (!annotations || annotations.length === 0 || barBuckets.length === 0) return map;

    const bucketTimes = barBuckets.map((b) => new Date(b.timestamp || (b as any).bucket).getTime());
    for (const ann of annotations) {
      const ts = new Date(ann.occurred_at).getTime();
      if (Number.isNaN(ts)) continue;
      let bestIdx = 0;
      let bestDiff = Infinity;
      for (let i = 0; i < bucketTimes.length; i++) {
        const diff = Math.abs(ts - bucketTimes[i]);
        if (diff < bestDiff) {
          bestDiff = diff;
          bestIdx = i;
        }
      }
      const existing = map.get(bestIdx) || [];
      existing.push(ann);
      map.set(bestIdx, existing);
    }
    return map;
  });

  let maxBarCount = $derived(Math.max(...barBuckets.map((p) => p.count), 1));
  let peakBarIndex = $derived.by(() => {
    if (barBuckets.length === 0) return -1;
    let idx = 0;
    let maxVal = -1;
    barBuckets.forEach((b, i) => {
      if (b.count >= maxVal) {
        maxVal = b.count;
        idx = i;
      }
    });
    return idx;
  });

  let maxCount = $derived(Math.max(...points.map((p) => p.count), 1));
  let width = 800;

  let pathData = $derived(() => {
    if (points.length < 2) return { area: "", line: "", coords: [] };
    const step = width / (points.length - 1);
    const coords = points.map((p, i) => {
      const x = i * step;
      const y = height - (p.count / maxCount) * (height - 32) - 16;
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

  let waveAnnotationPositions = $derived.by(() => {
    if (!annotations || annotations.length === 0 || points.length < 2) return [];
    const firstTs = new Date(points[0].timestamp || (points[0] as any).bucket).getTime();
    const lastTs = new Date(points[points.length - 1].timestamp || (points[points.length - 1] as any).bucket).getTime();
    const span = Math.max(lastTs - firstTs, 1);
    return annotations
      .map((ann) => {
        const ts = new Date(ann.occurred_at).getTime();
        if (Number.isNaN(ts)) return null;
        const ratio = Math.min(1, Math.max(0, (ts - firstTs) / span));
        return { ann, x: ratio * width };
      })
      .filter((item): item is { ann: ProjectAnnotation; x: number } => item !== null);
  });

  function formatTime(iso: string): string {
    try {
      const d = new Date(iso);
      return d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
    } catch {
      return iso;
    }
  }

  function categoryDotClass(category: string): string {
    switch (category) {
      case "campaign":
        return "bg-indigo-500";
      case "incident":
        return "bg-rose-500";
      case "release":
        return "bg-emerald-500";
      default:
        return "bg-amber-500";
    }
  }
</script>

<div class="relative w-full select-none">
  {#if points.length === 0}
    <div class="flex flex-col items-center justify-center h-44 text-[var(--text-muted)] text-xs">
      Belum ada trafik event pada rentang waktu ini
    </div>
  {:else if mode === "bars"}
    <!-- Quixotic Rounded Pill-Bar Chart with Striped Sage & Solid Peak Emerald Bar -->
    <div class="pt-7 pb-1 px-2">
      <div class="relative flex items-end justify-between gap-3 sm:gap-5" style="height: {height}px;">
        <!-- Subtle Horizontal Dashed Guide Lines -->
        <div class="absolute inset-0 flex flex-col justify-between pointer-events-none opacity-60">
          <div class="border-b border-dashed border-[var(--border-subtle)] w-full"></div>
          <div class="border-b border-dashed border-[var(--border-subtle)] w-full"></div>
          <div class="border-b border-dashed border-[var(--border-subtle)] w-full"></div>
          <div class="border-b border-[var(--border-subtle)] w-full"></div>
        </div>

        {#each barBuckets as bucket, i}
          {@const pct = Math.max(18, Math.round((bucket.count / maxBarCount) * 100))}
          {@const isPeak = i === peakBarIndex}
          {@const isHovered = hoveredIndex === i}
          {@const anns = bucketAnnotations.get(i) ?? []}
          <!-- svelte-ignore a11y_no_static_element_interactions -->
          <div
            class="relative flex-1 flex flex-col items-center justify-end h-full group cursor-pointer z-10"
            onmouseenter={() => {
              hoveredPoint = bucket;
              hoveredIndex = i;
            }}
            onmouseleave={() => {
              hoveredPoint = null;
              hoveredIndex = null;
            }}
          >
            <!-- Floating Pill Badge above Peak or Hovered Bar -->
            {#if isPeak || isHovered}
              <div class="absolute -top-7 px-2.5 py-0.5 rounded-full text-[11px] font-semibold bg-[var(--primary-emerald)] text-white whitespace-nowrap bento-pill transition-transform">
                {bucket.count.toLocaleString()}
              </div>
              <div class="w-2.5 h-2.5 rounded-full bg-[var(--primary-emerald)] border-2 border-[var(--bg-surface)] mb-1 shrink-0"></div>
            {/if}

            <!-- Annotation Tooltip on Hover -->
            {#if isHovered && anns.length > 0}
              <div
                role="tooltip"
                class="absolute bottom-full mb-2 left-1/2 -translate-x-1/2 z-30 w-48 p-2 rounded-xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] shadow-lg text-left pointer-events-none"
              >
                <div class="text-[10px] font-semibold uppercase tracking-wider text-[var(--text-muted)] mb-1">
                  Annotations ({anns.length})
                </div>
                <div class="space-y-1">
                  {#each anns as ann}
                    <div class="flex items-start gap-1.5 text-[11px] text-[var(--text-primary)]">
                      <span class="mt-1 w-1.5 h-1.5 rounded-full shrink-0 {categoryDotClass(ann.category)}"></span>
                      <div class="min-w-0">
                        <div class="font-medium truncate">{ann.label}</div>
                        <div class="text-[10px] text-[var(--text-muted)]">
                          {ann.category} · {formatTime(ann.occurred_at)}
                        </div>
                      </div>
                    </div>
                  {/each}
                </div>
              </div>
            {/if}

            <!-- Rounded Pill Vertical Bar -->
            <div
              class="relative w-full max-w-[46px] rounded-full transition-all duration-300 {isPeak || isHovered ? 'bg-[var(--primary-emerald)]' : 'sage-striped-bar opacity-85 hover:opacity-100'}"
              style="height: {pct}%;"
            >
              {#if anns.length > 0}
                <span
                  title={anns.map((a) => `[${a.category}] ${a.label}`).join(", ")}
                  class="absolute -top-1.5 -right-1 w-3 h-3 rounded-full border-2 border-[var(--bg-surface)] {categoryDotClass(anns[0].category)} shadow-sm"
                ></span>
              {/if}
            </div>

            <span class="mt-2.5 text-[10px] font-medium uppercase tracking-wider text-[var(--text-muted)]">
              {formatTime(bucket.timestamp || (bucket as any).bucket)}
            </span>
          </div>
        {/each}
      </div>
    </div>
  {:else}
    <!-- Smooth Emerald Wave Area Sparkline (Quixotic Right Card Style) -->
    {@const computed = pathData()}
    <svg
      viewBox="0 0 {width} {height}"
      class="w-full overflow-visible"
      style="height: {height}px;"
      preserveAspectRatio="none"
    >
      <defs>
        <linearGradient id="emeraldWaveGradient" x1="0%" y1="0%" x2="0%" y2="100%">
          <stop offset="0%" stop-color="var(--primary-emerald)" stop-opacity="0.24" />
          <stop offset="100%" stop-color="var(--primary-emerald)" stop-opacity="0.0" />
        </linearGradient>
      </defs>

      <line x1="0" y1={height / 2} x2={width} y2={height / 2} stroke="var(--border-subtle)" stroke-dasharray="4 4" />

      {#if computed.coords.length >= 2}
        <path d={computed.area} fill="url(#emeraldWaveGradient)" />
        <path d={computed.line} fill="none" stroke="var(--primary-emerald)" stroke-width="2.5" stroke-linecap="round" />
      {/if}

      {#each waveAnnotationPositions as marker}
        <line
          x1={marker.x}
          y1="8"
          x2={marker.x}
          y2={height}
          stroke="var(--text-muted)"
          stroke-width="1"
          stroke-dasharray="3 3"
          opacity="0.55"
        />
        <circle cx={marker.x} cy="8" r="4" fill="var(--primary-emerald)" stroke="var(--bg-surface)" stroke-width="1.5">
          <title>[{marker.ann.category}] {marker.ann.label} ({formatTime(marker.ann.occurred_at)})</title>
        </circle>
      {/each}
    </svg>
  {/if}

  {#if annotations.length > 0 && points.length > 0}
    <div class="mt-3 pt-2.5 border-t border-[var(--border-subtle)] flex flex-wrap items-center gap-2">
      {#each annotations.slice(0, 6) as ann}
        <span
          class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full text-[11px] bg-[var(--bg-surface-muted)] text-[var(--text-secondary)] border border-[var(--border-subtle)]"
          title="{ann.category} at {ann.occurred_at}"
        >
          <span class="w-1.5 h-1.5 rounded-full {categoryDotClass(ann.category)}"></span>
          <span class="font-medium text-[var(--text-primary)]">{ann.label}</span>
          <span class="text-[var(--text-muted)]">{formatTime(ann.occurred_at)}</span>
        </span>
      {/each}
      {#if annotations.length > 6}
        <span class="text-[11px] text-[var(--text-muted)]">+{annotations.length - 6} more</span>
      {/if}
    </div>
  {/if}
</div>
