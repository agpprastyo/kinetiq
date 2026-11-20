<script lang="ts">
  import { onMount } from "svelte";
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { authClient } from "$lib/auth-client";
  import { userStore, getUserAvatar } from "$lib/user.svelte";
  import { Shield, ShieldAlert, LogOut, Terminal, Activity, ArrowLeft } from "lucide-svelte";
  import type { LayoutProps } from "./$types";

  let { children }: LayoutProps = $props();

  let loading = $state(true);
  let isOpsStaff = $state(false);
  let staffRole = $state<string | null>(null);

  const isLoginPage = $derived(page.url.pathname === "/ops/login");

  onMount(async () => {
    try {
      const session = await authClient.getSession();
      const user = session?.data?.user as any;
      if (!user) {
        if (!isLoginPage) {
          goto("/ops/login");
        }
      } else {
        userStore.set(user);
        if (user.isPlatformStaff) {
          isOpsStaff = true;
          staffRole = user.staffRole || "support";
          if (isLoginPage) {
            goto("/ops");
          }
        } else {
          isOpsStaff = false;
          if (!isLoginPage) {
            goto("/ops/login");
          }
        }
      }
    } catch (e) {
      if (!isLoginPage) {
        goto("/ops/login");
      }
    } finally {
      loading = false;
    }
  });

  async function handleSignOut() {
    await authClient.signOut();
    goto("/ops/login");
  }
</script>

<svelte:head>
  <title>Kinetiq Ops — Mission Control Air-Gapped Portal</title>
</svelte:head>

<div class="min-h-screen bg-[#080d0a] text-zinc-100 font-sans selection:bg-emerald-500 selection:text-black">
  {#if loading}
    <div class="min-h-screen flex flex-col items-center justify-center gap-3 text-zinc-500">
      <div class="w-8 h-8 rounded-full border-2 border-emerald-500/20 border-t-emerald-400 animate-spin"></div>
      <span class="text-xs font-mono uppercase tracking-wider">Verifying Ops Security Token...</span>
    </div>
  {:else if isLoginPage}
    {@render children()}
  {:else if !isOpsStaff}
    <div class="min-h-screen flex items-center justify-center p-6">
      <div class="max-w-md w-full p-8 rounded-3xl bg-zinc-950/80 border border-red-500/30 text-center space-y-5 shadow-2xl backdrop-blur-xl">
        <div class="w-14 h-14 rounded-2xl bg-red-500/10 text-red-400 border border-red-500/20 flex items-center justify-center mx-auto">
          <ShieldAlert class="w-7 h-7" />
        </div>
        <div class="space-y-2">
          <h2 class="text-lg font-bold text-white tracking-tight">Access Denied: Not Platform Staff</h2>
          <p class="text-xs text-zinc-400 leading-relaxed">
            Your account (<span class="font-mono text-zinc-200">{userStore.current?.email}</span>) does not hold platform operator permissions. This incident will be logged.
          </p>
        </div>
        <div class="pt-2 flex items-center justify-center gap-3">
          <a
            href="/app"
            class="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl text-xs font-medium bg-zinc-900 hover:bg-zinc-800 text-zinc-300 border border-zinc-800 transition-colors"
          >
            <ArrowLeft class="w-3.5 h-3.5" />
            Back to Client App
          </a>
          <button
            onclick={handleSignOut}
            class="px-4 py-2 rounded-xl text-xs font-semibold bg-red-500/20 text-red-300 hover:bg-red-500/30 border border-red-500/40 transition-colors cursor-pointer"
          >
            Sign In with Ops Account
          </button>
        </div>
      </div>
    </div>
  {:else}
    <!-- Dedicated Industrial Ops Header -->
    <header class="border-b border-zinc-800/80 bg-zinc-950/90 backdrop-blur-xl sticky top-0 z-50">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 h-16 flex items-center justify-between">
        <!-- Ops Branding -->
        <div class="flex items-center gap-3">
          <div class="w-9 h-9 rounded-xl bg-emerald-500/10 border border-emerald-500/30 flex items-center justify-center text-emerald-400">
            <Terminal class="w-4 h-4" />
          </div>
          <div>
            <div class="flex items-center gap-2">
              <span class="font-extrabold tracking-tight text-white font-mono text-sm">KINETIQ//OPS</span>
              <span class="px-2 py-0.5 rounded text-[9px] font-bold tracking-widest uppercase bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 font-mono">
                AIR-GAPPED
              </span>
            </div>
            <div class="text-[10px] text-zinc-400 font-mono">Mission Control Plane</div>
          </div>
        </div>

        <!-- Role & Staff Profile -->
        <div class="flex items-center gap-4">
          <div class="hidden sm:flex items-center gap-2 px-3 py-1.5 rounded-full bg-zinc-900 border border-zinc-800">
            <span class="w-2 h-2 rounded-full bg-emerald-400 animate-pulse"></span>
            <span class="text-xs font-mono text-zinc-300 capitalize">{staffRole} Staff</span>
            <span class="text-zinc-600 font-mono">•</span>
            <span class="text-xs font-mono text-zinc-400">{userStore.current?.email}</span>
          </div>

          <button
            onclick={handleSignOut}
            title="Terminate Operator Session"
            class="flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-xs font-medium bg-zinc-900 hover:bg-zinc-800 text-zinc-300 hover:text-white border border-zinc-800 transition-colors cursor-pointer"
          >
            <LogOut class="w-3.5 h-3.5" />
            <span class="hidden sm:inline">Sign Out</span>
          </button>
        </div>
      </div>
    </header>

    <main class="max-w-7xl mx-auto px-4 sm:px-6 py-8">
      {@render children()}
    </main>
  {/if}
</div>
