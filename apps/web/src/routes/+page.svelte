<script lang="ts">
  import { onMount } from "svelte";
  import { goto } from "$app/navigation";
  import { authClient } from "$lib/auth-client";
  import { Activity } from "lucide-svelte";

  onMount(async () => {
    try {
      const session = await authClient.getSession();
      if (session?.data?.user) {
        goto("/app");
      } else {
        goto("/login");
      }
    } catch {
      goto("/login");
    }
  });
</script>

<div class="min-h-screen bg-[var(--bg-canvas)] text-[var(--text-primary)] flex items-center justify-center p-6">
  <div class="flex items-center gap-3 px-4 py-2.5 rounded-xl bg-[var(--bg-surface)] border border-[var(--border-subtle)]">
    <div class="w-6 h-6 rounded-lg bg-[var(--brand-primary)] text-white flex items-center justify-center">
      <Activity class="w-3.5 h-3.5 animate-pulse" />
    </div>
    <span class="text-xs font-mono text-[var(--text-secondary)]">Initializing Tilik workspace...</span>
  </div>
</div>
