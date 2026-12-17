<script lang="ts">
  import { onMount } from "svelte";
  import { API_BASE_URL } from "$lib/api";
  import Card from "$lib/components/ui/Card.svelte";
  import Button from "$lib/components/ui/Button.svelte";

  function extractErrorMessage(err: any, fallback: string): string {
    if (!err) return fallback;
    if (typeof err.error === "string" && err.error) return err.error;
    if (typeof err.error?.message === "string" && err.error.message) return err.error.message;
    if (typeof err.message === "string" && err.message) return err.message;
    return fallback;
  }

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
    remoteKey?: string;
  }

  let policy = $state<BackupPolicy>({
    enabled: false,
    schedule: "daily",
    retentionDays: 14,
    retentionCount: 10,
    backupDir: "./backups",
  });
  interface WorkspaceStorageConfig {
    provider: "s3" | "r2" | "gcs" | "minio";
    bucket_name: string;
    endpoint_url: string;
    region: string;
    access_key_id: string;
    secret_access_key: string;
    prefix_path: string;
    configured?: boolean;
  }

  let storage = $state<WorkspaceStorageConfig>({
    provider: "s3",
    bucket_name: "",
    endpoint_url: "",
    region: "us-east-1",
    access_key_id: "",
    secret_access_key: "",
    prefix_path: "kinetiq",
    configured: false,
  });
  let savingStorage = $state(false);
  let testingStorage = $state(false);

  let files = $state<BackupFile[]>([]);
  let loading = $state(true);
  let saving = $state(false);
  let runningBackup = $state(false);
  let pruning = $state(false);

  async function loadData() {
    loading = true;
    try {
      const [polRes, filesRes, storageRes] = await Promise.all([
        fetch(`${API_BASE_URL}/admin/backup/policy`, { credentials: "include" }),
        fetch(`${API_BASE_URL}/admin/backup/files`, { credentials: "include" }),
        fetch(`${API_BASE_URL}/admin/storage`, { credentials: "include" }),
      ]);
      if (polRes.ok) {
        policy = await polRes.json();
      }
      if (filesRes.ok) {
        const data = await filesRes.json();
        files = data.items ?? [];
      }
      if (storageRes.ok) {
        const s = await storageRes.json();
        if (s) {
          storage = {
            provider: s.provider || "s3",
            bucket_name: s.bucket_name || "",
            endpoint_url: s.endpoint_url || "",
            region: s.region || "us-east-1",
            access_key_id: s.access_key_id || "",
            secret_access_key: s.secret_access_key || "",
            prefix_path: s.prefix_path || "kinetiq",
            configured: Boolean(s.configured),
          };
        }
      }
    } catch {
      feedback = { type: "error", message: "Failed to load backup settings" };
    } finally {
      loading = false;
    }
  }

  async function saveStorageConfig(e: Event) {
    e.preventDefault();
    savingStorage = true;
    feedback = null;
    try {
      const res = await fetch(`${API_BASE_URL}/admin/storage`, {
        method: "PUT",
        credentials: "include",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(storage),
      });
      if (!res.ok) {
        const err = await res.json().catch(() => ({}));
        throw new Error(extractErrorMessage(err, "Failed to save storage configuration"));
      }
      storage = await res.json();
      feedback = { type: "success", message: "Workspace object storage configuration saved" };
    } catch (err: any) {
      feedback = { type: "error", message: err.message || "Failed to save storage configuration" };
    } finally {
      savingStorage = false;
    }
  }

  async function testStorageConfig() {
    testingStorage = true;
    feedback = null;
    try {
      const res = await fetch(`${API_BASE_URL}/admin/storage/test`, {
        method: "POST",
        credentials: "include",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(storage),
      });
      if (!res.ok) {
        const err = await res.json().catch(() => ({}));
        throw new Error(extractErrorMessage(err, "Storage connection test failed"));
      }
      const data = await res.json();
      feedback = { type: "success", message: data.message || "Storage connection verified" };
    } catch (err: any) {
      feedback = { type: "error", message: err.message || "Storage connection test failed" };
    } finally {
      testingStorage = false;
    }
  }

  async function savePolicy(e: Event) {
    e.preventDefault();
    saving = true;
    try {
      const res = await fetch(`${API_BASE_URL}/admin/backup/policy`, {
        method: "PUT",
        credentials: "include",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(policy),
      });
      if (!res.ok) {
        const err = await res.json().catch(() => ({}));
        throw new Error(extractErrorMessage(err, "Failed to save policy"));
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
      const res = await fetch(`${API_BASE_URL}/admin/backup/run`, {
        method: "POST",
        credentials: "include",
      });
      if (!res.ok) {
        const err = await res.json().catch(() => ({}));
        throw new Error(extractErrorMessage(err, "Backup failed"));
      }
      const created: BackupFile = await res.json();
      feedback = {
        type: "success",
        message: created.remoteKey
          ? `Backup created and uploaded to storage: ${created.name}`
          : `Backup created: ${created.name}`,
      };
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
      const res = await fetch(`${API_BASE_URL}/admin/backup/prune`, {
        method: "POST",
        credentials: "include",
      });
      if (!res.ok) {
        const err = await res.json().catch(() => ({}));
        throw new Error(extractErrorMessage(err, "Prune failed"));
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

  async function downloadFile(name: string) {
    try {
      const res = await fetch(`${API_BASE_URL}/admin/backup/files/${encodeURIComponent(name)}`, {
        credentials: "include",
      });
      if (!res.ok) {
        const err = await res.json().catch(() => ({}));
        throw new Error(extractErrorMessage(err, "Failed to download backup"));
      }
      const blob = await res.blob();
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = name;
      document.body.appendChild(a);
      a.click();
      window.URL.revokeObjectURL(url);
      document.body.removeChild(a);
    } catch (err: any) {
      feedback = { type: "error", message: err.message || "Failed to download backup" };
    }
  }

  async function deleteFile(name: string) {
    try {
      const res = await fetch(`${API_BASE_URL}/admin/backup/files/${encodeURIComponent(name)}`, {
        method: "DELETE",
        credentials: "include",
      });
      if (!res.ok) {
        const err = await res.json().catch(() => ({}));
        throw new Error(extractErrorMessage(err, "Failed to delete backup"));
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
                <td class="py-2 pl-3 text-right space-x-3 whitespace-nowrap">
                  <button
                    type="button"
                    class="text-[var(--brand-primary)] hover:underline font-medium cursor-pointer"
                    onclick={() => downloadFile(f.name)}
                  >
                    Download
                  </button>
                  <button
                    type="button"
                    class="text-rose-500 hover:underline font-medium cursor-pointer"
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

  <Card class="p-6 space-y-5">
    <div class="flex items-center justify-between flex-wrap gap-2">
      <div>
        <h3 class="text-base font-semibold text-[var(--text-primary)]">Object Storage (S3 / R2 / GCS / MinIO)</h3>
        <p class="text-xs text-[var(--text-secondary)]">
          Shared workspace storage credentials used by both Postgres backups and project event exports.
        </p>
      </div>
      <span class="px-2.5 py-0.5 rounded-full text-[11px] font-medium {storage.configured ? 'bg-emerald-500/15 text-emerald-600 dark:text-emerald-400' : 'bg-[var(--bg-surface-muted)] text-[var(--text-secondary)]'}">
        {storage.configured ? "Configured" : "Not configured"}
      </span>
    </div>

    <form onsubmit={saveStorageConfig} class="grid grid-cols-1 md:grid-cols-2 gap-4">
      <div class="space-y-1">
        <label for="wsStorageProvider" class="text-xs font-medium text-[var(--text-secondary)]">Storage Provider</label>
        <select
          id="wsStorageProvider"
          bind:value={storage.provider}
          class="w-full px-3 py-2 text-sm rounded-lg border border-[var(--border-subtle)] bg-[var(--bg-surface)] text-[var(--text-primary)]"
        >
          <option value="s3">Amazon S3</option>
          <option value="r2">Cloudflare R2</option>
          <option value="gcs">Google Cloud Storage (S3 API)</option>
          <option value="minio">MinIO / Self-Hosted</option>
        </select>
      </div>

      <div class="space-y-1">
        <label for="wsStorageBucket" class="text-xs font-medium text-[var(--text-secondary)]">Bucket Name</label>
        <input
          id="wsStorageBucket"
          type="text"
          bind:value={storage.bucket_name}
          placeholder="my-kinetiq-storage"
          class="w-full px-3 py-2 text-sm rounded-lg border border-[var(--border-subtle)] bg-[var(--bg-surface)] text-[var(--text-primary)] font-mono"
        />
      </div>

      <div class="space-y-1">
        <label for="wsStorageRegion" class="text-xs font-medium text-[var(--text-secondary)]">Region</label>
        <input
          id="wsStorageRegion"
          type="text"
          bind:value={storage.region}
          placeholder="us-east-1"
          class="w-full px-3 py-2 text-sm rounded-lg border border-[var(--border-subtle)] bg-[var(--bg-surface)] text-[var(--text-primary)] font-mono"
        />
      </div>

      <div class="space-y-1">
        <label for="wsStorageEndpoint" class="text-xs font-medium text-[var(--text-secondary)]">
          Custom Endpoint URL {storage.provider === "r2" || storage.provider === "minio" ? "(Required)" : "(Optional)"}
        </label>
        <input
          id="wsStorageEndpoint"
          type="text"
          bind:value={storage.endpoint_url}
          placeholder="https://<account-id>.r2.cloudflarestorage.com"
          class="w-full px-3 py-2 text-sm rounded-lg border border-[var(--border-subtle)] bg-[var(--bg-surface)] text-[var(--text-primary)] font-mono"
        />
      </div>

      <div class="space-y-1">
        <label for="wsStorageAccessKey" class="text-xs font-medium text-[var(--text-secondary)]">Access Key ID</label>
        <input
          id="wsStorageAccessKey"
          type="text"
          bind:value={storage.access_key_id}
          placeholder="AKIAIOSFODNN7EXAMPLE"
          class="w-full px-3 py-2 text-sm rounded-lg border border-[var(--border-subtle)] bg-[var(--bg-surface)] text-[var(--text-primary)] font-mono"
        />
      </div>

      <div class="space-y-1">
        <label for="wsStorageSecretKey" class="text-xs font-medium text-[var(--text-secondary)]">Secret Access Key</label>
        <input
          id="wsStorageSecretKey"
          type="password"
          bind:value={storage.secret_access_key}
          placeholder="••••••••••••••••••••••••"
          class="w-full px-3 py-2 text-sm rounded-lg border border-[var(--border-subtle)] bg-[var(--bg-surface)] text-[var(--text-primary)] font-mono"
        />
      </div>

      <div class="space-y-1 md:col-span-2">
        <label for="wsStoragePrefix" class="text-xs font-medium text-[var(--text-secondary)]">Prefix Path</label>
        <input
          id="wsStoragePrefix"
          type="text"
          bind:value={storage.prefix_path}
          placeholder="kinetiq"
          class="w-full px-3 py-2 text-sm rounded-lg border border-[var(--border-subtle)] bg-[var(--bg-surface)] text-[var(--text-primary)] font-mono"
        />
      </div>

      <div class="md:col-span-2 flex flex-wrap gap-2 pt-2">
        <Button type="button" variant="secondary" onclick={testStorageConfig} disabled={testingStorage}>
          {testingStorage ? "Testing..." : "Test Connection"}
        </Button>
        <Button type="submit" variant="primary" disabled={savingStorage}>
          {savingStorage ? "Saving..." : "Save Storage Config"}
        </Button>
      </div>
    </form>
  </Card>
</div>
