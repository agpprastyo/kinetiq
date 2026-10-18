<script lang="ts">
  import type { Snippet } from "svelte";
  import { cn } from "$lib/utils";

  interface Props {
    variant?: "emerald" | "indigo" | "amber" | "rose" | "neutral";
    pulse?: boolean;
    class?: string;
    children?: Snippet;
  }

  let {
    variant = "neutral",
    pulse = false,
    class: className = "",
    children
  }: Props = $props();

  const variantStyles = {
    emerald: "bg-emerald-950/60 light:bg-emerald-50 text-emerald-400 light:text-emerald-700 border-emerald-500/30 light:border-emerald-200",
    indigo: "bg-indigo-950/60 light:bg-indigo-50 text-indigo-400 light:text-indigo-700 border-indigo-500/30 light:border-indigo-200",
    amber: "bg-amber-950/60 light:bg-amber-50 text-amber-400 light:text-amber-700 border-amber-500/30 light:border-amber-200",
    rose: "bg-rose-950/60 light:bg-rose-50 text-rose-400 light:text-rose-700 border-rose-500/30 light:border-rose-200",
    neutral: "bg-[var(--bg-surface-elevated)] text-[var(--text-secondary)] border-[var(--border-subtle)]"
  };

  const dotStyles = {
    emerald: "bg-emerald-500",
    indigo: "bg-indigo-500",
    amber: "bg-amber-500",
    rose: "bg-rose-500",
    neutral: "bg-slate-400"
  };
</script>

<span
  class={cn(
    "inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-[11px] font-mono font-medium border tracking-wide select-none",
    variantStyles[variant],
    className
  )}
>
  {#if pulse}
    <span class="relative flex h-2 w-2">
      <span class={cn("animate-ping absolute inline-flex h-full w-full rounded-full opacity-75", dotStyles[variant])}></span>
      <span class={cn("relative inline-flex rounded-full h-2 w-2", dotStyles[variant])}></span>
    </span>
  {/if}
  {#if children}
    {@render children()}
  {/if}
</span>
