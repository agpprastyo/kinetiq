<script lang="ts">
  import { onMount } from "svelte";
  import Card from "$lib/components/ui/Card.svelte";
  import Button from "$lib/components/ui/Button.svelte";

  let feedback = $state<{ type: "success" | "error"; message: string } | null>(null);

  interface BackupPolicy {
    enabled: boolean;
    schedule: string;
    retentionDays: number;
    retentionCount: number;
    backupDir: string;
    lastRunAt?: string;
    lastStatus?: string;
    lastError?: string;
  }

  interface BackupFile {
    name: string;
    sizeBytes: number;
    createdAt: string;
    sha256?: string;
  }

  let policy = $state<BackupPolicy>({
    enabled: false,
    schedule: "daily",
    retentionDays: 14,
    retentionCount: 10,
    backupDir: "./backups",
  });
  let files = $state<BackupFile[]>([]);
  let loading = $state(true);
  let saving = $state(false);
  let runningBackup = $state(false);
  let pruning = $state(false);

  async function loadData() {
    loading = true;
    try {
      const [polRes, filesRes] = await Promise.all([
        fetch("/api/v1/admin/backup/policy", { credentials: "include" }),
        fetch("/api/v1/admin/backup/files", { credentials: "include" }),
      ]);
      if (polRes.ok) {
        policy = await polRes.json();
      }
      if (filesRes.ok) {
        const data = await filesRes.json();
        files = data.items ?? [];
      }
    } catch {
      feedback = { type: "error", message: "Failed to load backup settings" };
    } finally {
      loading = false;
    }
  }

  async function savePolicy(e: Event) {
    e.preventDefault();
    saving = true;
    try {
      const res = await fetch("/api/v1/admin/backup/policy", {
        method: "PUT",
        credentials: "include",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(policy),
      });
      if (!res.ok) {
        const err = await res.json().catch(() => ({}));
        throw new Error(err.error || "Failed to save policy");
      }
      policy = await res.json();
      feedback = { type: "success", message: "Backup policy saved" };
    } catch (err: any) {
      feedback = { type: "error", message: err.message || "Failed to save backup policy" };
    } finally {
      saving = false;
    }
  }

  async function runBackupNow() {
    runningBackup = true;
    try {
      const res = await fetch("/api/v1/admin/backup/run", {
        method: "POST",
        credentials: "include",
      });
      if (!res.ok) {
        const err = await res.json().catch(() => ({}));
        throw new Error(err.error || "Backup failed");
      }
      const created: BackupFile = await res.json();
      feedback = { type: "success", message: `Backup created: ${created.name}` };
      await loadData();
    } catch (err: any) {
      feedback = { type: "error", message: err.message || "Backup failed" };
    } finally {
      runningBackup = false;
    }
  }

  async function pruneNow() {
    pruning = true;
    try {
      const res = await fetch("/api/v1/admin/backup/prune", {
        method: "POST",
        credentials: "include",
      });
      if (!res.ok) {
        const err = await res.json().catch(() => ({}));
        throw new Error(err.error || "Prune failed");
      }
      const result = await res.json();
      feedback = { type: "success", message: `Pruned ${result.deleted?.length ?? 0} old backup(s)` };
      await loadData();
    } catch (err: any) {
      feedback = { type: "error", message: err.message || "Prune failed" };
    } finally {
      pruning = false;
    }
  }

  async function deleteFile(name: string) {
    try {
      const res = await fetch(`/api/v1/admin/backup/files/${encodeURIComponent(name)}`, {
        method: "DELETE",
        credentials: "include",
      });
      if (!res.ok) {
        throw new Error("Failed to delete backup");
      }
      feedback = { type: "success", message: `Deleted ${name}` };
      files = files.filter((f) => f.name !== name);
    } catch (err: any) {
      feedback = { type: "error", message: err.message || "Failed to delete backup" };
    }
  }

  function formatBytes(bytes: number): string {
    if (bytes < 1024) return `${bytes} B`;
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
    return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
  }

  onMount(loadData);
</script>

<div class="space-y-6">
  {#if feedback}
    <div
      class="px-4 py-2.5 rounded-lg text-xs font-medium {feedback.type === 'success'
        ? 'bg-emerald-500/10 text-emerald-400 border border-emerald-500/30'
        : 'bg-rose-500/10 text-rose-400 border border-rose-500/30'}"
    >
      {feedback.message}
    </div>
  {/if}
  <Card>
    <form onsubmit={savePolicy} class="space-y-5">
      <div class="flex flex-wrap items-center justify-between gap-3 pb-4 border-b border-[var(--border-subtle)]">
        <div>
          <h2 class="text-base font-bold text-[var(--text-primary)]">
            Postgres Backup &amp; Retention
          </h2>
          <p class="text-xs text-[var(--text-secondary)] mt-0.5">
            Configure automated compressed backups (<code class="font-mono">.sql.gz</code>) and retention limits.
          </p>
        </div>
        <div class="flex items-center gap-2">
          <Button type="button" variant="secondary" disabled={pruning || loading} onclick={pruneNow}>
            {pruning ? "Pruning..." : "Prune Old"}
          </Button>
          <Button type="button" disabled={runningBackup || loading} onclick={runBackupNow}>
            {runningBackup ? "Backing up..." : "Backup Now"}
          </Button>
        </div>
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <label class="flex items-center gap-2.5 text-xs font-medium text-[var(--text-primary)] sm:col-span-2">
          <input type="checkbox" bind:checked={policy.enabled} class="rounded border-[var(--border-subtle)]" />
          Enable automated scheduled backups
        </label>

        <div class="space-y-1.5">
          <label for="backupSchedule" class="text-xs font-semibold text-[var(--text-secondary)]">
            Schedule
          </label>
          <select
            id="backupSchedule"
            bind:value={policy.schedule}
            class="w-full px-3 py-2 text-xs rounded-lg bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-[var(--text-primary)]"
          >
            <option value="daily">Daily (02:00 UTC)</option>
            <option value="weekly">Weekly (Sunday 02:00 UTC)</option>
          </select>
        </div>

        <div class="space-y-1.5">
          <label for="retentionDays" class="text-xs font-semibold text-[var(--text-secondary)]">
            Retention Days (0 = unlimited)
          </label>
          <input
            id="retentionDays"
            type="number"
            min="0"
            bind:value={policy.retentionDays}
            class="w-full px-3 py-2 text-xs rounded-lg bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-[var(--text-primary)]"
          />
        </div>

        <div class="space-y-1.5">
          <label for="retentionCount" class="text-xs font-semibold text-[var(--text-secondary)]">
            Max Backups to Keep (0 = unlimited)
          </label>
          <input
            id="retentionCount"
            type="number"
            min="0"
            bind:value={policy.retentionCount}
            class="w-full px-3 py-2 text-xs rounded-lg bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-[var(--text-primary)]"
          />
        </div>

        <div class="space-y-1.5">
          <span class="text-xs font-semibold text-[var(--text-secondary)]">Backup Directory</span>
          <div class="px-3 py-2 text-xs font-mono rounded-lg bg-[var(--bg-elevated)] border border-[var(--border-subtle)] text-[var(--text-secondary)]">
            {policy.backupDir}
          </div>
        </div>
      </div>

      <div class="flex items-center justify-between pt-2">
        <div class="text-xs text-[var(--text-secondary)]">
          {#if policy.lastRunAt}
            Last run: <span class="font-medium text-[var(--text-primary)]">{new Date(policy.lastRunAt).toLocaleString()}</span>
            ({policy.lastStatus})
          {:else}
            No backups recorded yet.
          {/if}
        </div>
        <Button type="submit" disabled={saving || loading}>
          {saving ? "Saving..." : "Save Policy"}
        </Button>
      </div>
    </form>
  </Card>

  <Card>
    <div class="pb-3 border-b border-[var(--border-subtle)]">
      <h3 class="text-sm font-bold text-[var(--text-primary)]">Available Backups</h3>
    </div>
    {#if loading}
      <p class="text-xs text-[var(--text-secondary)] py-4">Loading backups...</p>
    {:else if files.length === 0}
      <p class="text-xs text-[var(--text-secondary)] py-4">No backup files found.</p>
    {:else}
      <div class="overflow-x-auto">
        <table class="w-full text-left text-xs">
          <thead>
            <tr class="border-b border-[var(--border-subtle)] text-[var(--text-secondary)]">
              <th class="py-2 pr-3 font-semibold">Filename</th>
              <th class="py-2 px-3 font-semibold">Size</th>
              <th class="py-2 px-3 font-semibold">Created</th>
              <th class="py-2 pl-3 text-right font-semibold">Action</th>
            </tr>
          </thead>
          <tbody>
            {#each files as f (f.name)}
              <tr class="border-b border-[var(--border-subtle)]/50">
                <td class="py-2 pr-3 font-mono text-[var(--text-primary)]">{f.name}</td>
                <td class="py-2 px-3 text-[var(--text-secondary)]">{formatBytes(f.sizeBytes)}</td>
                <td class="py-2 px-3 text-[var(--text-secondary)]">{new Date(f.createdAt).toLocaleString()}</td>
                <td class="py-2 pl-3 text-right">
                  <button
                    type="button"
                    class="text-rose-500 hover:underline font-medium"
                    onclick={() => deleteFile(f.name)}
                  >
                    Delete
                  </button>
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  </Card>
</div>
