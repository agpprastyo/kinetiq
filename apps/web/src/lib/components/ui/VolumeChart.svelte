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
    if (points.length < 2) return { area: "", line: "", coords: [] };
    const step = width / (points.length - 1);
    const coords = points.map((p, i) => {
      const x = i * step;
      const y = height - (p.count / maxCount) * (height - 30) - 15;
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
    <div class="flex flex-col items-center justify-center h-44 text-[var(--text-muted)] text-xs font-mono">
      No event volume recorded in this window
    </div>
  {:else}
    {@const computed = pathData()}
    <svg
      viewBox="0 0 {width} {height}"
      class="w-full overflow-visible"
      style="height: {height}px;"
      preserveAspectRatio="none"
    >
      <defs>
        <linearGradient id="areaGradient" x1="0%" y1="0%" x2="0%" y2="100%">
          <stop offset="0%" stop-color="var(--primary-indigo)" stop-opacity="0.3" />
          <stop offset="100%" stop-color="var(--primary-indigo)" stop-opacity="0.0" />
        </linearGradient>
      </defs>

      <!-- Background Grid lines -->
      <line x1="0" y1="15" x2={width} y2="15" stroke="var(--border-subtle)" stroke-dasharray="3 3" />
      <line x1="0" y1={height / 2} x2={width} y2={height / 2} stroke="var(--border-subtle)" stroke-dasharray="3 3" />
      <line x1="0" y1={height - 15} x2={width} y2={height - 15} stroke="var(--border-subtle)" />

      {#if computed.coords.length >= 2}
        <!-- Area fill -->
        <path d={computed.area} fill="url(#areaGradient)" />

        <!-- Smooth curve stroke -->
        <path d={computed.line} fill="none" stroke="var(--primary-indigo)" stroke-width="2.5" stroke-linecap="round" />

        <!-- Interactive Points -->
        {#each computed.coords as c, i}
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
            <line x1={c.x} y1={0} x2={c.x} y2={height} stroke="var(--primary-indigo)" stroke-width="1" stroke-dasharray="2 2" />
            <circle cx={c.x} cy={c.y} r="5" fill="var(--primary-indigo)" stroke="#ffffff" stroke-width="2" />
          {/if}
        {/each}
      {/if}
    </svg>

    <!-- Tooltip Overlay -->
    {#if hoveredPoint && hoveredIndex !== null && computed.coords[hoveredIndex]}
      {@const c = computed.coords[hoveredIndex]}
      <div
        class="absolute pointer-events-none -top-2 z-10 px-2.5 py-1 rounded-md bg-[var(--bg-surface-elevated)] border border-[var(--border-hover)] text-[11px] shadow-xl font-mono text-[var(--text-primary)] transform -translate-x-1/2 -translate-y-full whitespace-nowrap"
        style="left: {(c.x / width) * 100}%;"
      >
        <span class="text-indigo-500 font-bold">{hoveredPoint.count.toLocaleString()}</span> events
        <span class="text-[var(--text-muted)] ml-1">({formatTime(hoveredPoint.timestamp || (hoveredPoint as any).bucket)})</span>
      </div>
    {/if}

    <!-- Time range axis labels -->
    <div class="flex justify-between items-center mt-2 px-1 text-[11px] font-mono text-[var(--text-muted)]">
      <span>{formatTime(points[0].timestamp || (points[0] as any).bucket)}</span>
      {#if points.length > 2}
        <span>{formatTime(points[Math.floor(points.length / 2)].timestamp || (points[Math.floor(points.length / 2)] as any).bucket)}</span>
      {/if}
      <span>{formatTime(points[points.length - 1].timestamp || (points[points.length - 1] as any).bucket)}</span>
    </div>
  {/if}
</div>
