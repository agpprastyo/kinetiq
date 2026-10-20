<script lang="ts">
  import type { TenantDetail } from "$lib/api";
  import { Search } from "lucide-svelte";

  interface Props {
    tenants: TenantDetail[];
    loading: boolean;
    isSuperadmin: boolean;
    onSelectForQuota: (tenant: TenantDetail) => void;
  }

  let { tenants, loading, isSuperadmin, onSelectForQuota }: Props = $props();

  let search = $state("");

  let filtered = $derived(
    tenants.filter(
      (t) =>
        t.organization_name.toLowerCase().includes(search.toLowerCase()) ||
        t.slug.toLowerCase().includes(search.toLowerCase()) ||
        t.organization_id.toLowerCase().includes(search.toLowerCase())
    )
  );
</script>

<div class="space-y-4">
  <div class="flex flex-col sm:flex-row items-center justify-between gap-4 font-mono">
    <div class="relative w-full sm:w-80">
      <Search class="w-4 h-4 absolute left-3.5 top-1/2 -translate-y-1/2 text-zinc-500" />
      <input
        type="text"
        placeholder="Search workspace name, slug, org ID..."
        bind:value={search}
        class="w-full pl-10 pr-4 py-2 rounded-xl text-xs bg-zinc-950 border border-zinc-800 text-zinc-200 focus:outline-none focus:border-emerald-500"
      />
    </div>
    <div class="text-xs text-zinc-400">
      Workspaces: <span class="font-bold text-white">{filtered.length}</span>
    </div>
  </div>

  <div class="rounded-2xl border border-zinc-800 bg-zinc-950 overflow-hidden font-mono">
    <div class="overflow-x-auto">
      <table class="w-full text-left text-xs border-collapse">
        <thead>
          <tr class="border-b border-zinc-800 bg-zinc-900/60 text-zinc-400 text-[10px] uppercase">
            <th class="py-3 px-4">Workspace / Organization</th>
            <th class="py-3 px-4">Tier</th>
            <th class="py-3 px-4">Monthly Quota</th>
            <th class="py-3 px-4">Usage</th>
            <th class="py-3 px-4">Usage %</th>
            <th class="py-3 px-4">Projects</th>
            {#if isSuperadmin}
              <th class="py-3 px-4 text-right">Action</th>
            {/if}
          </tr>
        </thead>
        <tbody class="divide-y divide-zinc-800/60">
          {#if loading}
            <tr>
              <td colspan="7" class="py-8 text-center text-zinc-500">Loading workspaces...</td>
            </tr>
          {:else if filtered.length === 0}
            <tr>
              <td colspan="7" class="py-8 text-center text-zinc-500">No matching workspaces.</td>
            </tr>
          {:else}
            {#each filtered as t}
              <tr class="hover:bg-zinc-900/40 transition-colors">
                <td class="py-3.5 px-4">
                  <div class="font-bold text-white">{t.organization_name}</div>
                  <div class="text-[10px] text-zinc-500">{t.slug} • {t.organization_id}</div>
                </td>
                <td class="py-3.5 px-4">
                  <span class="px-2 py-0.5 rounded text-[10px] font-bold uppercase {t.plan === 'enterprise' ? 'bg-purple-500/15 text-purple-400 border border-purple-500/30' : t.plan === 'growth' ? 'bg-blue-500/15 text-blue-400 border border-blue-500/30' : 'bg-emerald-500/15 text-emerald-400 border border-emerald-500/30'}">
                    {t.plan}
                  </span>
                </td>
                <td class="py-3.5 px-4 text-white font-medium">{t.monthly_event_quota.toLocaleString()}</td>
                <td class="py-3.5 px-4 text-zinc-400">{t.current_month_usage.toLocaleString()}</td>
                <td class="py-3.5 px-4">
                  <span class="{t.usage_percentage >= 90 ? 'text-rose-400 font-bold' : 'text-zinc-300'}">
                    {t.usage_percentage.toFixed(1)}%
                  </span>
                </td>
                <td class="py-3.5 px-4 text-zinc-400">{t.total_projects}</td>
                {#if isSuperadmin}
                  <td class="py-3.5 px-4 text-right">
                    <button
                      onclick={() => onSelectForQuota(t)}
                      class="px-2.5 py-1 rounded-lg text-xs font-bold bg-zinc-900 hover:bg-emerald-500/20 hover:text-emerald-400 text-zinc-300 border border-zinc-800 transition-all cursor-pointer"
                    >
                      Override
                    </button>
                  </td>
                {/if}
              </tr>
            {/each}
          {/if}
        </tbody>
      </table>
    </div>
  </div>
</div>
