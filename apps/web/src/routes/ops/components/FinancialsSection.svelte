<script lang="ts">
  import type { FinancialSummary } from "$lib/api";

  interface Props {
    financials: FinancialSummary | null;
    loading: boolean;
    canManageFinance: boolean;
    reconcilingTxId: string | null;
    onReconcile: (orderId: string, status: string) => void;
  }

  let { financials, loading, canManageFinance, reconcilingTxId, onReconcile }: Props = $props();
</script>

<div class="space-y-6">
  {#if loading}
    <div class="grid grid-cols-1 sm:grid-cols-4 gap-4">
      {#each Array(4) as _}
        <div class="h-28 rounded-2xl bg-zinc-900/60 border border-zinc-800 animate-pulse"></div>
      {/each}
    </div>
  {:else if financials}
    <div class="grid grid-cols-1 sm:grid-cols-4 gap-4 font-mono">
      <div class="p-5 rounded-2xl bg-zinc-950 border border-zinc-800 space-y-1">
        <div class="text-xs text-zinc-400">Midtrans (IDR)</div>
        <div class="text-2xl font-bold text-white">Rp {financials.total_revenue_idr.toLocaleString("id-ID")}</div>
      </div>
      <div class="p-5 rounded-2xl bg-zinc-950 border border-zinc-800 space-y-1">
        <div class="text-xs text-zinc-400">Stripe (USD)</div>
        <div class="text-2xl font-bold text-white">${financials.total_revenue_usd.toLocaleString("en-US", { minimumFractionDigits: 2 })}</div>
      </div>
      <div class="p-5 rounded-2xl bg-zinc-950 border border-zinc-800 space-y-1">
        <div class="text-xs text-zinc-400">Paid Transactions</div>
        <div class="text-2xl font-bold text-emerald-400">{financials.paid_transactions_count}</div>
      </div>
      <div class="p-5 rounded-2xl bg-zinc-950 border border-zinc-800 space-y-1">
        <div class="text-xs text-zinc-400">Pending Orders</div>
        <div class="text-2xl font-bold text-amber-400">{financials.pending_transactions_count}</div>
      </div>
    </div>

    <div class="rounded-2xl border border-zinc-800 bg-zinc-950 overflow-hidden font-mono">
      <div class="p-4 border-b border-zinc-800 text-xs font-bold text-white uppercase">Payment Orders Ledger</div>
      <div class="overflow-x-auto">
        <table class="w-full text-left text-xs border-collapse">
          <thead>
            <tr class="border-b border-zinc-800 bg-zinc-900/60 text-zinc-400 text-[10px] uppercase">
              <th class="py-3 px-4">Order ID</th>
              <th class="py-3 px-4">Workspace</th>
              <th class="py-3 px-4">Provider</th>
              <th class="py-3 px-4">Amount</th>
              <th class="py-3 px-4">Status</th>
              <th class="py-3 px-4">Date</th>
              {#if canManageFinance}
                <th class="py-3 px-4 text-right">Reconcile</th>
              {/if}
            </tr>
          </thead>
          <tbody class="divide-y divide-zinc-800/60">
            {#each financials.recent_transactions as tx}
              <tr class="hover:bg-zinc-900/40 transition-colors">
                <td class="py-3 px-4 font-bold text-white">{tx.order_id}</td>
                <td class="py-3 px-4 text-zinc-400">{tx.organization_name || tx.organization_id || "Personal"}</td>
                <td class="py-3 px-4 uppercase text-zinc-300">{tx.provider}</td>
                <td class="py-3 px-4 font-bold text-white">{tx.currency} {tx.amount.toLocaleString()}</td>
                <td class="py-3 px-4">
                  <span class="px-2 py-0.5 rounded text-[10px] font-bold uppercase {tx.status === 'paid' || tx.status === 'settled' ? 'bg-emerald-500/15 text-emerald-400' : 'bg-amber-500/15 text-amber-400'}">
                    {tx.status}
                  </span>
                </td>
                <td class="py-3 px-4 text-zinc-500 text-[11px]">{new Date(tx.created_at).toLocaleString()}</td>
                {#if canManageFinance}
                  <td class="py-3 px-4 text-right">
                    {#if tx.status !== "settled" && tx.status !== "paid"}
                      <button
                        onclick={() => onReconcile(tx.order_id, "settled")}
                        disabled={reconcilingTxId === tx.order_id}
                        class="px-2.5 py-1 rounded text-xs font-bold bg-emerald-500/20 text-emerald-400 hover:bg-emerald-500/30 border border-emerald-500/40 cursor-pointer disabled:opacity-50"
                      >
                        {reconcilingTxId === tx.order_id ? "..." : "Force Settle"}
                      </button>
                    {:else}
                      <span class="text-emerald-500 text-[11px]">Settled</span>
                    {/if}
                  </td>
                {/if}
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    </div>
  {/if}
</div>
