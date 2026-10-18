<script lang="ts">
  import type { Snippet } from "svelte";
  import Card from "./Card.svelte";
  import { cn } from "$lib/utils";

  interface Props {
    title: string;
    value: string | number;
    subtext?: string;
    trend?: "up" | "down" | "neutral";
    trendValue?: string;
    icon?: Snippet;
    class?: string;
  }

  let {
    title,
    value,
    subtext,
    trend,
    trendValue,
    icon,
    class: className = ""
  }: Props = $props();
</script>

<Card class={cn("relative overflow-hidden group", className)}>
  <div class="flex items-start justify-between">
    <span class="text-[11px] font-semibold uppercase tracking-wider text-[var(--text-muted)]">{title}</span>
    {#if icon}
      <div class="p-1.5 rounded-lg bg-[var(--bg-surface-elevated)] border border-[var(--border-subtle)] text-[var(--text-muted)] group-hover:text-indigo-500 group-hover:border-indigo-500/30 transition-colors">
        {@render icon()}
      </div>
    {/if}
  </div>

  <div class="mt-3 flex items-baseline gap-2">
    <div class="text-2xl font-bold tracking-tight text-[var(--text-primary)] font-mono">
      {typeof value === "number" ? value.toLocaleString() : value}
    </div>
    {#if trendValue}
      <span class={cn(
        "text-xs font-mono font-medium",
        trend === "up" && "text-emerald-500",
        trend === "down" && "text-rose-500",
        trend === "neutral" && "text-[var(--text-muted)]"
      )}>
        {trendValue}
      </span>
    {/if}
  </div>

  {#if subtext}
    <p class="mt-1 text-xs text-[var(--text-muted)] font-mono truncate">{subtext}</p>
  {/if}
</Card>
