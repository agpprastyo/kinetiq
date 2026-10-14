<script lang="ts">
  import { onMount } from "svelte";
  import { goto } from "$app/navigation";
  import { authClient } from "$lib/auth-client";

  let checking = $state(true);

  onMount(async () => {
    try {
      const session = await authClient.getSession();
      if (session?.data?.user) {
        goto("/app");
      } else {
        goto("/login");
      }
    } catch (e) {
      goto("/login");
    } finally {
      checking = false;
    }
  });
</script>

<div class="landing-container">
  {#if checking}
    <div class="spinner"></div>
    <p>Loading StreamPulse...</p>
  {/if}
</div>

<style>
  .landing-container {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    height: 100vh;
    gap: 1rem;
    color: var(--text-muted);
  }

  .spinner {
    width: 32px;
    height: 32px;
    border: 3px solid var(--border-color);
    border-top-color: var(--primary);
    border-radius: 50%;
    animation: spin 0.8s linear infinite;
  }

  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
</style>
