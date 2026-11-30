<script lang="ts">
  import { onMount } from "svelte";
  import { goto } from "$app/navigation";
  import { authClient } from "$lib/auth-client";
  import { getSetupStatus } from "$lib/setup";

  onMount(async () => {
    try {
      const session = await authClient.getSession();
      if (session?.data?.user) {
        await goto("/app", { replaceState: true });
      } else {
        const setupDone = await getSetupStatus();
        await goto(setupDone === false ? "/setup" : "/login", { replaceState: true });
      }
    } catch {
      await goto("/login", { replaceState: true });
    }
  });
</script>

<div class="min-h-screen flex items-center justify-center bg-[var(--bg-base)] text-[var(--text-muted)] text-sm">
  Redirecting...
</div>
