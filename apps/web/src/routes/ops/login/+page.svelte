<script lang="ts">
  import { authClient } from "$lib/auth-client";
  import { goto } from "$app/navigation";
  import { Terminal, Shield, ArrowRight, AlertCircle } from "lucide-svelte";

  let email = $state("");
  let password = $state("");
  let errorMsg = $state<string | null>(null);
  let loading = $state(false);

  async function handleLogin(e: SubmitEvent) {
    e.preventDefault();
    if (!email || !password) return;
    loading = true;
    errorMsg = null;

    try {
      const res = await authClient.signIn.email({
        email: email.trim(),
        password: password,
      });

      if (res.error) {
        errorMsg = res.error.message || "Invalid operator credentials.";
        loading = false;
        return;
      }

      // Verify that this user is actually platform staff
      const session = await authClient.getSession();
      const user = session?.data?.user as any;
      if (!user?.isPlatformStaff) {
        await authClient.signOut();
        errorMsg = "Access Denied: Account is not authorized as Kinetiq Platform Staff.";
        loading = false;
        return;
      }

      goto("/ops");
    } catch (err: any) {
      errorMsg = err?.message || "Authentication failed.";
      loading = false;
    }
  }
</script>

<div class="min-h-screen flex items-center justify-center p-6 relative overflow-hidden bg-[#060a08]">
  <!-- Subtle decorative grid -->
  <div class="absolute inset-0 bg-[linear-gradient(to_right,#0f241a_1px,transparent_1px),linear-gradient(to_bottom,#0f241a_1px,transparent_1px)] bg-[size:4rem_4rem] [mask-image:radial-gradient(ellipse_60%_50%_at_50%_50%,#000_70%,transparent_100%)] opacity-30 pointer-events-none"></div>

  <div class="max-w-md w-full relative z-10 space-y-6">
    <div class="text-center space-y-2">
      <div class="inline-flex items-center justify-center w-14 h-14 rounded-2xl bg-emerald-500/10 border border-emerald-500/30 text-emerald-400 mb-2 shadow-[0_0_30px_rgba(16,185,129,0.15)]">
        <Terminal class="w-6 h-6" />
      </div>
      <h1 class="text-2xl font-black tracking-tight text-white font-mono">KINETIQ // OPS CONTROL</h1>
      <p class="text-xs text-zinc-400 font-mono">Air-gapped Platform Operator Authorization</p>
    </div>

    {#if errorMsg}
      <div class="p-4 rounded-2xl bg-red-500/10 border border-red-500/30 text-red-400 text-xs flex items-center gap-2.5">
        <AlertCircle class="w-4 h-4 shrink-0" />
        <span>{errorMsg}</span>
      </div>
    {/if}

    <form onsubmit={handleLogin} class="p-8 rounded-3xl bg-zinc-950/80 border border-zinc-800 shadow-2xl backdrop-blur-xl space-y-5">
      <div class="space-y-1.5">
        <label for="ops-email" class="text-xs font-mono uppercase tracking-wider text-zinc-400">Operator Email</label>
        <input
          id="ops-email"
          type="email"
          required
          bind:value={email}
          placeholder="admin@kinetiq.dev"
          class="w-full px-4 py-2.5 rounded-xl text-xs font-mono bg-zinc-900 border border-zinc-800 text-zinc-100 placeholder-zinc-600 focus:outline-none focus:border-emerald-500 transition-colors"
        />
      </div>

      <div class="space-y-1.5">
        <label for="ops-password" class="text-xs font-mono uppercase tracking-wider text-zinc-400">Password / Security Key</label>
        <input
          id="ops-password"
          type="password"
          required
          bind:value={password}
          placeholder="••••••••••••"
          class="w-full px-4 py-2.5 rounded-xl text-xs font-mono bg-zinc-900 border border-zinc-800 text-zinc-100 placeholder-zinc-600 focus:outline-none focus:border-emerald-500 transition-colors"
        />
      </div>

      <button
        type="submit"
        disabled={loading}
        class="w-full flex items-center justify-center gap-2 py-3 px-4 rounded-xl text-xs font-mono font-bold tracking-wider uppercase bg-emerald-500 hover:bg-emerald-400 text-black transition-all cursor-pointer disabled:opacity-50 shadow-[0_0_20px_rgba(16,185,129,0.3)]"
      >
        <span>{loading ? "Authenticating..." : "Authorize Operator Access"}</span>
        <ArrowRight class="w-4 h-4" />
      </button>

      <div class="pt-3 border-t border-zinc-900 text-center">
        <a href="/app" class="text-[11px] font-mono text-zinc-500 hover:text-zinc-300 transition-colors">
          ← Return to Tenant Application
        </a>
      </div>
    </form>
  </div>
</div>
