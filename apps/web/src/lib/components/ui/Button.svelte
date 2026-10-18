<script lang="ts">
  import type { Snippet } from "svelte";
  import type { HTMLButtonAttributes } from "svelte/elements";
  import { cn } from "$lib/utils";

  interface Props extends HTMLButtonAttributes {
    variant?: "primary" | "secondary" | "outline" | "ghost" | "danger";
    size?: "sm" | "md" | "lg";
    loading?: boolean;
    children?: Snippet;
  }

  let {
    variant = "secondary",
    size = "md",
    loading = false,
    disabled = false,
    class: className = "",
    children,
    ...rest
  }: Props = $props();

  const variantStyles = {
    primary: "bg-indigo-600 text-white hover:bg-indigo-500 shadow-[0_0_15px_rgba(99,102,241,0.3)] border-transparent active:scale-[0.98]",
    secondary: "bg-[var(--btn-secondary-bg)] text-[var(--btn-secondary-text)] border-[var(--btn-secondary-border)] hover:bg-[var(--btn-secondary-hover-bg)] hover:border-[var(--btn-secondary-hover-border)] shadow-xs active:scale-[0.98]",
    outline: "bg-transparent text-[var(--text-secondary)] border-[var(--border-subtle)] hover:bg-[var(--bg-surface-elevated)] hover:text-[var(--text-primary)] hover:border-[var(--border-hover)]",
    ghost: "bg-transparent text-[var(--text-muted)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-surface-elevated)] border-transparent",
    danger: "bg-rose-500/10 text-rose-500 border-rose-500/20 hover:bg-rose-500/20 active:scale-[0.98]"
  };

  const sizeStyles = {
    sm: "px-2.5 py-1 text-xs gap-1.5 h-7",
    md: "px-3.5 py-1.5 text-xs font-medium gap-2 h-9",
    lg: "px-4 py-2 text-sm font-medium gap-2.5 h-10"
  };
</script>

<button
  class={cn(
    "inline-flex items-center justify-center rounded-lg border font-medium transition-all duration-150 disabled:opacity-50 disabled:pointer-events-none select-none cursor-pointer",
    variantStyles[variant],
    sizeStyles[size],
    className
  )}
  disabled={disabled || loading}
  {...rest}
>
  {#if loading}
    <svg class="animate-spin -ml-0.5 mr-1.5 h-3.5 w-3.5 text-current" fill="none" viewBox="0 0 24 24">
      <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
      <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8v8H4z"></path>
    </svg>
  {/if}
  {#if children}
    {@render children()}
  {/if}
</button>
