<script lang="ts">
  import { untrack } from "svelte";
  import { api, toSafeUserMessage, type SharedDashboard } from "$lib/api";
  import { copyToClipboard } from "$lib/utils";
  import Button from "$lib/components/ui/Button.svelte";
  import Card from "$lib/components/ui/Card.svelte";

  let {
    projectId,
    projectName = "",
    open = false,
    onClose,
  }: {
    projectId: string;
    projectName?: string;
    open: boolean;
    onClose: () => void;
  } = $props();

  let shares = $state<SharedDashboard[]>([]);
  let sharesLoading = $state(false);
  let shareTitle = $state("");
  let shareRange = $state<"24h" | "7d" | "30d">("7d");
  let shareCreating = $state(false);
  let shareError = $state("");
  let copiedShareSlug = $state<string | null>(null);

  async function loadShares() {
    if (!projectId) return;
    if (!shareTitle && projectName) {
      shareTitle = `${projectName} Analytics`;
    }
    sharesLoading = true;
    shareError = "";
    try {
      shares = await api.listShares(projectId);
    } catch (err: unknown) {
      shareError = toSafeUserMessage(err, "Failed to load shared links.");
    } finally {
      sharesLoading = false;
    }
  }

  $effect(() => {
    if (open && projectId) {
      untrack(() => {
        void loadShares();
      });
    }
  });

  async function createShareLink(e: SubmitEvent) {
    e.preventDefault();
    if (!projectId) return;
    shareCreating = true;
    shareError = "";
    try {
      const created = await api.createShare(projectId, {
        title: shareTitle.trim() || `${projectName || "Project"} Analytics`,
        range: shareRange,
      });
      shares = [created, ...shares];
    } catch (err: unknown) {
      shareError = toSafeUserMessage(err, "Failed to create share link.");
    } finally {
      shareCreating = false;
    }
  }

  async function revokeShareLink(shareId: string) {
    if (!projectId) return;
    shareError = "";
    try {
      await api.revokeShare(projectId, shareId);
      shares = shares.filter((s) => s.id !== shareId);
    } catch (err: unknown) {
      shareError = toSafeUserMessage(err, "Failed to revoke share link.");
    }
  }
</script>

{#if open}
  <Card class="space-y-4 border border-[var(--border-subtle)]">
    <div class="flex items-center justify-between gap-3">
      <div>
        <h2 class="text-sm font-bold text-[var(--text-primary)]">Public Shareable Dashboards</h2>
        <p class="text-xs text-[var(--text-muted)]">
          Share read-only aggregate metrics with stakeholders (zero PII exposed).
        </p>
      </div>
      <Button variant="secondary" size="sm" onclick={onClose}>Close</Button>
    </div>

    <form onsubmit={createShareLink} class="flex flex-wrap items-center gap-2">
      <input
        type="text"
        bind:value={shareTitle}
        placeholder="Dashboard title (e.g. Public KPIs)"
        maxlength="120"
        class="flex-1 min-w-[200px] px-3 py-1.5 rounded-lg text-xs bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)] text-[var(--text-primary)]"
      />
      <select
        bind:value={shareRange}
        aria-label="Shared dashboard range"
        class="px-2.5 py-1.5 rounded-lg text-xs bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)] text-[var(--text-primary)]"
      >
        <option value="24h">Last 24h</option>
        <option value="7d">Last 7d</option>
        <option value="30d">Last 30d</option>
      </select>
      <Button type="submit" size="sm" disabled={shareCreating}>
        {shareCreating ? "Creating..." : "Create Share Link"}
      </Button>
    </form>

    {#if shareError}
      <p class="text-xs text-rose-600 dark:text-rose-400">{shareError}</p>
    {/if}

    {#if sharesLoading}
      <p class="text-xs text-[var(--text-muted)]">Loading share links...</p>
    {:else if shares.length === 0}
      <p class="text-xs text-[var(--text-muted)]">No active share links yet.</p>
    {:else}
      <div class="divide-y divide-[var(--border-subtle)]">
        {#each shares as s}
          <div class="py-2 flex flex-wrap items-center justify-between gap-2 text-xs">
            <div class="min-w-0">
              <div class="font-semibold text-[var(--text-primary)]">{s.scope_config.title}</div>
              <a
                href="/share/{s.slug}"
                target="_blank"
                rel="noopener noreferrer"
                class="font-mono text-[11px] text-[var(--brand-primary)] hover:underline"
              >
                /share/{s.slug}
              </a>
              <span class="ml-2 text-[11px] text-[var(--text-muted)]">({s.scope_config.range})</span>
            </div>
            <div class="flex items-center gap-2">
              <Button
                variant="secondary"
                size="sm"
                onclick={async () => {
                  const url = `${window.location.origin}/share/${s.slug}`;
                  await copyToClipboard(url);
                  copiedShareSlug = s.slug;
                  setTimeout(() => { copiedShareSlug = null; }, 2000);
                }}
              >
                {copiedShareSlug === s.slug ? "Copied" : "Copy Link"}
              </Button>
              <Button variant="danger" size="sm" onclick={() => revokeShareLink(s.id)}>
                Revoke
              </Button>
            </div>
          </div>
        {/each}
      </div>
    {/if}
  </Card>
{/if}
