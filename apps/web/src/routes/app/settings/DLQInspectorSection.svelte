<script lang="ts">
  import { onMount } from "svelte";
  import {
    dlqApi,
    toSafeUserMessage,
    type DeadLetterItem,
    type DLQSummary,
  } from "$lib/api";
  import Card from "$lib/components/ui/Card.svelte";
  import Button from "$lib/components/ui/Button.svelte";
  import Badge from "$lib/components/ui/Badge.svelte";
  import {
    AlertTriangle,
    Check,
    ChevronDown,
    ChevronUp,
    Inbox,
    RefreshCw,
    RotateCcw,
    Trash2,
  } from "lucide-svelte";

  let items = $state<DeadLetterItem[]>([]);
  let summary = $state<DLQSummary>({
    total_items: 0,
    pending_items: 0,
    replayed_items: 0,
  });
  let nextCursor = $state<string | null>(null);
  let hasMore = $state(false);

  let loading = $state(true);
  let loadingMore = $state(false);
  let busyAll = $state(false);
  let busyItemId = $state<number | null>(null);
  let confirmPurgeAll = $state(false);
  let expandedId = $state<number | null>(null);
  let feedback = $state<{ type: "success" | "error"; text: string } | null>(null);

  async function loadDLQ(reset = true) {
    if (reset) {
      loading = true;
      feedback = null;
    } else {
      loadingMore = true;
    }

    try {
      const cursor = reset ? null : nextCursor;
      const res = await dlqApi.listDeadLetters(25, cursor);
      if (reset) {
        items = res.items ?? [];
      } else {
        items = [...items, ...(res.items ?? [])];
      }
      if (res.summary) {
        summary = res.summary;
      }
      nextCursor = res.pagination?.next_cursor ?? null;
      hasMore = Boolean(res.pagination?.has_more && nextCursor);
    } catch (err) {
      feedback = {
        type: "error",
        text: toSafeUserMessage(err, "Unable to load Dead Letter Queue entries."),
      };
    } finally {
      loading = false;
      loadingMore = false;
    }
  }

  async function handleReplay(id: number) {
    busyItemId = id;
    feedback = null;
    try {
      await dlqApi.replayDeadLetter(id);
      feedback = { type: "success", text: `Dead letter #${id} re-queued for ingestion.` };
      await loadDLQ(true);
    } catch (err) {
      feedback = {
        type: "error",
        text: toSafeUserMessage(err, `Failed to replay dead letter #${id}.`),
      };
    } finally {
      busyItemId = null;
    }
  }

  async function handleReplayAll() {
    busyAll = true;
    feedback = null;
    try {
      const res = await dlqApi.replayAllDeadLetters();
      feedback = {
        type: "success",
        text: `Re-queued ${res.count} failed event(s) back into the ingestion stream.`,
      };
      await loadDLQ(true);
    } catch (err) {
      feedback = {
        type: "error",
        text: toSafeUserMessage(err, "Failed to replay all dead letters."),
      };
    } finally {
      busyAll = false;
    }
  }

  async function handlePurge(id: number) {
    busyItemId = id;
    feedback = null;
    try {
      await dlqApi.purgeDeadLetter(id);
      items = items.filter((it) => it.id !== id);
      feedback = { type: "success", text: `Dead letter #${id} permanently purged.` };
      await loadDLQ(true);
    } catch (err) {
      feedback = {
        type: "error",
        text: toSafeUserMessage(err, `Failed to purge dead letter #${id}.`),
      };
    } finally {
      busyItemId = null;
    }
  }

  async function handlePurgeAll() {
    if (!confirmPurgeAll) {
      confirmPurgeAll = true;
      return;
    }
    busyAll = true;
    confirmPurgeAll = false;
    feedback = null;
    try {
      await dlqApi.purgeAllDeadLetters();
      items = [];
      summary = { total_items: 0, pending_items: 0, replayed_items: 0 };
      nextCursor = null;
      hasMore = false;
      feedback = { type: "success", text: "All dead letter entries have been purged." };
    } catch (err) {
      feedback = {
        type: "error",
        text: toSafeUserMessage(err, "Failed to purge all dead letters."),
      };
    } finally {
      busyAll = false;
    }
  }

  function formatPayload(payload: unknown): string {
    try {
      return typeof payload === "string"
        ? JSON.stringify(JSON.parse(payload), null, 2)
        : JSON.stringify(payload, null, 2);
    } catch {
      return String(payload ?? "");
    }
  }

  onMount(() => {
    loadDLQ(true);
  });
</script>

<div class="space-y-6">
  <Card class="space-y-5">
    <div class="flex flex-wrap items-start justify-between gap-4 pb-4 border-b border-[var(--border-subtle)]">
      <div>
        <h2 class="text-base font-bold text-[var(--text-primary)] flex items-center gap-2">
          <Inbox class="w-4 h-4 text-[var(--brand-primary)]" />
          Dead Letter Queue (DLQ) Inspector
        </h2>
        <p class="text-xs text-[var(--text-secondary)] mt-0.5">
          Inspect failed ingestion events, review error reasons, and replay or purge dead letters.
        </p>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <Button
          type="button"
          variant="secondary"
          size="sm"
          disabled={loading || busyAll}
          onclick={() => {
            confirmPurgeAll = false;
            loadDLQ(true);
          }}
        >
          <RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
          Refresh
        </Button>

        <Button
          type="button"
          variant="primary"
          size="sm"
          loading={busyAll}
          disabled={loading || summary.pending_items === 0}
          onclick={handleReplayAll}
        >
          <RotateCcw class="w-3.5 h-3.5" />
          Replay All ({summary.pending_items})
        </Button>

        {#if confirmPurgeAll}
          <div class="flex items-center gap-1.5">
            <Button
              type="button"
              variant="danger"
              size="sm"
              loading={busyAll}
              onclick={handlePurgeAll}
            >
              Confirm Purge All
            </Button>
            <Button
              type="button"
              variant="secondary"
              size="sm"
              onclick={() => (confirmPurgeAll = false)}
            >
              Cancel
            </Button>
          </div>
        {:else}
          <Button
            type="button"
            variant="danger"
            size="sm"
            disabled={loading || busyAll || summary.total_items === 0}
            onclick={handlePurgeAll}
          >
            <Trash2 class="w-3.5 h-3.5" />
            Purge All
          </Button>
        {/if}
      </div>
    </div>

    {#if feedback}
      <div
        class="p-3.5 rounded-2xl text-xs font-medium flex items-center justify-between gap-3 {feedback.type === 'success' ? 'bg-[var(--brand-soft)] text-[var(--brand-primary)] border border-emerald-500/20' : 'bg-rose-500/10 text-rose-600 dark:text-rose-400 border border-rose-500/25'}"
      >
        <div class="flex items-center gap-2">
          {#if feedback.type === "success"}
            <Check class="w-4 h-4 shrink-0" />
          {:else}
            <AlertTriangle class="w-4 h-4 shrink-0" />
          {/if}
          <span>{feedback.text}</span>
        </div>
        <button
          type="button"
          onclick={() => (feedback = null)}
          class="text-xs opacity-70 hover:opacity-100 cursor-pointer"
        >
          Dismiss
        </button>
      </div>
    {/if}

    <!-- Summary Metrics -->
    <div class="grid grid-cols-3 gap-3">
      <div class="p-3.5 rounded-2xl bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)]">
        <div class="text-[11px] font-semibold text-[var(--text-muted)]">Total Entries</div>
        <div class="text-lg font-extrabold text-[var(--text-primary)] mt-0.5">{summary.total_items}</div>
      </div>
      <div class="p-3.5 rounded-2xl bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)]">
        <div class="text-[11px] font-semibold text-[var(--text-muted)]">Pending Failed</div>
        <div class="text-lg font-extrabold text-amber-600 dark:text-amber-400 mt-0.5">{summary.pending_items}</div>
      </div>
      <div class="p-3.5 rounded-2xl bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)]">
        <div class="text-[11px] font-semibold text-[var(--text-muted)]">Replayed</div>
        <div class="text-lg font-extrabold text-[var(--brand-primary)] mt-0.5">{summary.replayed_items}</div>
      </div>
    </div>

    {#if loading}
      <div class="p-10 text-center text-xs font-mono text-[var(--text-muted)]">
        LOADING DEAD LETTER QUEUE...
      </div>
    {:else if items.length === 0}
      <div class="p-10 text-center rounded-2xl bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)] space-y-1.5">
        <p class="text-sm font-semibold text-[var(--text-primary)]">No dead letters in queue</p>
        <p class="text-xs text-[var(--text-muted)]">
          All ingested events are being processed cleanly.
        </p>
      </div>
    {:else}
      <div class="space-y-3">
        {#each items as item (item.id)}
          <div class="rounded-2xl border border-[var(--border-subtle)] bg-[var(--bg-surface-muted)]/60 p-4 space-y-3">
            <div class="flex flex-wrap items-start justify-between gap-3">
              <div class="space-y-1 min-w-0 flex-1">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="font-mono text-xs font-bold text-[var(--text-primary)]">
                    #{item.id}
                  </span>
                  {#if item.event_id}
                    <span class="font-mono text-[11px] text-[var(--text-secondary)]">
                      {item.event_id}
                    </span>
                  {/if}
                  <Badge variant={item.status === "replayed" ? "emerald" : "amber"}>
                    {item.status}
                  </Badge>
                  {#if item.project_name || item.project_id}
                    <span class="text-[11px] px-2 py-0.5 rounded-full bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-[var(--text-secondary)]">
                      {item.project_name || item.project_id}
                    </span>
                  {/if}
                  <span class="text-[11px] text-[var(--text-muted)]">
                    Attempts: {item.attempts}
                  </span>
                </div>
                <p class="text-xs text-rose-600 dark:text-rose-400 break-words">
                  {item.reason}
                </p>
                <p class="text-[11px] text-[var(--text-muted)]">
                  Failed at {new Date(item.failed_at).toLocaleString()}
                </p>
              </div>

              <div class="flex items-center gap-1.5 shrink-0">
                <button
                  type="button"
                  onclick={() => (expandedId = expandedId === item.id ? null : item.id)}
                  class="px-2.5 py-1.5 rounded-full text-[11px] font-semibold bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-[var(--text-secondary)] hover:text-[var(--text-primary)] cursor-pointer flex items-center gap-1"
                >
                  {#if expandedId === item.id}
                    <ChevronUp class="w-3.5 h-3.5" />
                    Hide Payload
                  {:else}
                    <ChevronDown class="w-3.5 h-3.5" />
                    Payload
                  {/if}
                </button>

                {#if item.status !== "replayed"}
                  <Button
                    type="button"
                    variant="secondary"
                    size="sm"
                    loading={busyItemId === item.id}
                    disabled={busyAll}
                    onclick={() => handleReplay(item.id)}
                  >
                    <RotateCcw class="w-3.5 h-3.5" />
                    Replay
                  </Button>
                {/if}

                <Button
                  type="button"
                  variant="danger"
                  size="sm"
                  loading={busyItemId === item.id}
                  disabled={busyAll}
                  onclick={() => handlePurge(item.id)}
                >
                  <Trash2 class="w-3.5 h-3.5" />
                  Purge
                </Button>
              </div>
            </div>

            {#if expandedId === item.id}
              <pre class="p-3 rounded-xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-[11px] font-mono text-[var(--text-secondary)] overflow-x-auto max-h-64">{formatPayload(item.payload)}</pre>
            {/if}
          </div>
        {/each}
      </div>

      {#if hasMore}
        <div class="flex justify-center pt-2">
          <Button
            type="button"
            variant="secondary"
            size="sm"
            loading={loadingMore}
            onclick={() => loadDLQ(false)}
          >
            Load More Entries
          </Button>
        </div>
      {/if}
    {/if}
  </Card>
</div>
