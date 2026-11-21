<script lang="ts">
  import type { DeadLetterItem } from "$lib/api";
  import { RotateCcw, Trash2 } from "lucide-svelte";

  interface Props {
    dlqItems: DeadLetterItem[];
    loading: boolean;
    canManageTech: boolean;
    replayingId: number | null;
    replayingAll: boolean;
    purgingAll: boolean;
    hasMore?: boolean;
    loadingMore?: boolean;
    onLoadMore?: () => void;
    onReplay: (id: number) => void;
    onReplayAll: () => void;
    onPurgeAll: () => void;
  }

  let {
    dlqItems,
    loading,
    canManageTech,
    replayingId,
    replayingAll,
    purgingAll,
    hasMore = false,
    loadingMore = false,
    onLoadMore,
    onReplay,
    onReplayAll,
    onPurgeAll
  }: Props = $props();
</script>

<div class="space-y-4 font-mono">
  <div class="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4">
    <div>
      <h2 class="text-sm font-bold text-white">Dead-Letter Queue Resilience</h2>
      <p class="text-xs text-zinc-500">Inspect and replay failed poison pills into the ingestion stream.</p>
    </div>

    {#if canManageTech}
      <div class="flex items-center gap-2">
        <button
          onclick={onReplayAll}
          disabled={replayingAll || dlqItems.length === 0}
          class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-xs font-bold bg-emerald-500/20 text-emerald-400 hover:bg-emerald-500/30 border border-emerald-500/40 cursor-pointer disabled:opacity-50"
        >
          <RotateCcw class="w-3.5 h-3.5 {replayingAll ? 'animate-spin' : ''}" />
          Replay All
        </button>
        <button
          onclick={onPurgeAll}
          disabled={purgingAll || dlqItems.length === 0}
          class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-xs font-bold bg-rose-500/20 text-rose-400 hover:bg-rose-500/30 border border-rose-500/40 cursor-pointer disabled:opacity-50"
        >
          <Trash2 class="w-3.5 h-3.5" />
          Purge All
        </button>
      </div>
    {/if}
  </div>

  <div class="rounded-2xl border border-zinc-800 bg-zinc-950 overflow-hidden">
    <div class="overflow-x-auto">
      <table class="w-full text-left text-xs border-collapse">
        <thead>
          <tr class="border-b border-zinc-800 bg-zinc-900/60 text-zinc-400 text-[10px] uppercase">
            <th class="py-3 px-4">ID</th>
            <th class="py-3 px-4">Event ID</th>
            <th class="py-3 px-4">Error Reason</th>
            <th class="py-3 px-4">Attempts</th>
            <th class="py-3 px-4">Failed At</th>
            {#if canManageTech}
              <th class="py-3 px-4 text-right">Action</th>
            {/if}
          </tr>
        </thead>
        <tbody class="divide-y divide-zinc-800/60">
          {#if loading}
            <tr>
              <td colspan="6" class="py-8 text-center text-zinc-500">Loading dead letters...</td>
            </tr>
          {:else if dlqItems.length === 0}
            <tr>
              <td colspan="6" class="py-8 text-center text-emerald-400">DLQ is empty. No poison messages.</td>
            </tr>
          {:else}
            {#each dlqItems as item}
              <tr class="hover:bg-zinc-900/40 transition-colors">
                <td class="py-3.5 px-4 font-bold text-white">#{item.id}</td>
                <td class="py-3.5 px-4 text-zinc-300">{item.event_id || 'N/A'}</td>
                <td class="py-3.5 px-4 text-rose-400 max-w-xs truncate">{item.reason}</td>
                <td class="py-3.5 px-4 text-zinc-400">{item.attempts}</td>
                <td class="py-3.5 px-4 text-zinc-500 text-[11px]">{new Date(item.failed_at).toLocaleString()}</td>
                {#if canManageTech}
                  <td class="py-3.5 px-4 text-right">
                    <button
                      onclick={() => onReplay(item.id)}
                      disabled={replayingId === item.id}
                      class="px-2.5 py-1 rounded text-xs font-bold bg-emerald-500/20 text-emerald-400 hover:bg-emerald-500/30 border border-emerald-500/40 cursor-pointer disabled:opacity-50"
                    >
                      Replay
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

  {#if hasMore && onLoadMore}
    <div class="flex justify-center">
      <button
        onclick={onLoadMore}
        disabled={loadingMore}
        class="px-3 py-1.5 rounded-xl text-xs font-bold bg-zinc-800 text-zinc-200 hover:bg-zinc-700 border border-zinc-700 cursor-pointer disabled:opacity-50"
      >
        {loadingMore ? "Loading..." : "Load more"}
      </button>
    </div>
  {/if}
</div>
