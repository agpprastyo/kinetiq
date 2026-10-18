<script lang="ts">
  import "../app.css";
  import favicon from "#lib/assets/favicon.svg";
  import type { LayoutProps } from "./$types";
  import { onMount } from "svelte";
  import { getTheme, setTheme } from "$lib/theme";

  let { children }: LayoutProps = $props();

  onMount(() => {
    setTheme(getTheme());
  });
</script>

<svelte:head>
  <link rel="icon" href={favicon} />
  <title>StreamPulse - Real-Time Product Analytics</title>
  <script>
    try {
      const theme = localStorage.getItem('streampulse_theme') || 'dark';
      if (theme === 'light') {
        document.documentElement.classList.add('light');
        document.documentElement.classList.remove('dark');
      } else {
        document.documentElement.classList.add('dark');
        document.documentElement.classList.remove('light');
      }
    } catch (_) {}
  </script>
</svelte:head>

<div class="app-root">
  {@render children()}
</div>

<style>
  .app-root {
    min-height: 100vh;
    display: flex;
    flex-direction: column;
  }
</style>
