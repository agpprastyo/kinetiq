<script lang="ts">
  import { onMount } from "svelte";
  import { page } from "$app/state";
  import { api, type Project } from "$lib/api";
  import { copyToClipboard } from "$lib/utils";
  import Card from "$lib/components/ui/Card.svelte";
  import Button from "$lib/components/ui/Button.svelte";
  import Badge from "$lib/components/ui/Badge.svelte";
  import Modal from "$lib/components/ui/Modal.svelte";
  import {
    Key,
    RefreshCw,
    Copy,
    Check,
    AlertTriangle,
    ShieldAlert,
    FolderKanban
  } from "lucide-svelte";

  const projectId = $derived(page.params.projectId);

  let project = $state<Project | null>(null);
  let loading = $state(true);
  let error = $state<string | null>(null);

  let isRotateModalOpen = $state(false);
  let rotating = $state(false);
  let newApiKey = $state<string | null>(null);
  let copied = $state(false);

  async function loadProject() {
    if (!projectId) return;
    loading = true;
    error = null;
    try {
      project = await api.getProject(projectId);
    } catch (e: any) {
      error = e.message || "Failed to load project";
    } finally {
      loading = false;
    }
  }

  async function confirmRotateKey() {
    if (!projectId) return;
    rotating = true;
    try {
      const res = await api.rotateKey(projectId);
      project = res.project;
      newApiKey = res.api_key;
      isRotateModalOpen = false;
    } catch (e: any) {
      alert("Error rotating API key: " + (e.message || "Unknown error"));
    } finally {
      rotating = false;
    }
  }

  async function handleCopyKey() {
    if (!newApiKey) return;
    const success = await copyToClipboard(newApiKey);
    if (success) {
      copied = true;
      setTimeout(() => (copied = false), 2000);
    }
  }

  $effect(() => {
    if (projectId) {
      loadProject();
    }
  });
</script>

<svelte:head>
  <title>{project ? `${project.name} Settings` : "Settings"} - StreamPulse</title>
</svelte:head>

<div class="space-y-6">
  <!-- Page Header -->
  <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 pb-4 border-b border-[var(--border-subtle)]">
    <div>
      <h1 class="text-xl font-bold tracking-tight text-[var(--text-primary)]">Project Settings</h1>
      <p class="text-xs text-[var(--text-muted)] mt-1">Manage project credentials, configuration, and API keys</p>
    </div>
  </div>

  {#if loading}
    <div class="p-12 text-center text-xs font-mono text-[var(--text-muted)] animate-pulse">
      LOADING PROJECT SETTINGS...
    </div>
  {:else if error}
    <div class="p-6 rounded-xl border border-rose-500/20 bg-rose-500/5 text-rose-500 text-sm">
      {error}
    </div>
  {:else if project}
    <div class="grid grid-cols-1 gap-6 max-w-4xl">
      <!-- General Info -->
      <Card>
        <div class="space-y-4">
          <div>
            <h3 class="text-sm font-semibold text-[var(--text-primary)]">General Information</h3>
            <p class="text-xs text-[var(--text-muted)] mt-0.5">Basic project identifiers and current ingestion status</p>
          </div>
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-2">
            <div>
              <span class="text-xs font-medium text-[var(--text-muted)] block mb-1">Project Name</span>
              <div class="text-sm font-semibold text-[var(--text-primary)] flex items-center gap-2">
                <FolderKanban class="w-4 h-4 text-indigo-500" />
                {project.name}
              </div>
            </div>
            <div>
              <span class="text-xs font-medium text-[var(--text-muted)] block mb-1">Status</span>
              <Badge variant={project.status === "active" ? "emerald" : "neutral"}>
                {project.status.toUpperCase()}
              </Badge>
            </div>
          </div>

          <div>
            <span class="text-xs font-medium text-[var(--text-muted)] block mb-1">Project ID</span>
            <div class="flex items-center gap-2">
              <code class="px-2.5 py-1.5 rounded-md bg-[var(--bg-canvas)] border border-[var(--border-subtle)] font-mono text-xs text-[var(--text-secondary)] select-all">
                {project.id}
              </code>
            </div>
          </div>
        </div>
      </Card>

      <!-- API Key Management -->
      <Card>
        <div class="space-y-5">
          <div>
            <h3 class="text-sm font-semibold text-[var(--text-primary)]">API Keys & Ingestion</h3>
            <p class="text-xs text-[var(--text-muted)] mt-0.5">Credentials used by SDKs and HTTP clients to send events</p>
          </div>
          {#if newApiKey}
            <!-- Success Banner showing new key once -->
            <div class="p-4 rounded-xl border border-amber-500/30 bg-amber-500/10 text-amber-500 space-y-3">
              <div class="flex items-start gap-2">
                <AlertTriangle class="w-4 h-4 shrink-0 mt-0.5 text-amber-500" />
                <div class="text-xs font-medium leading-relaxed">
                  <strong>Save your new API key now!</strong> This key will not be displayed again. Old API keys have been revoked and will be rejected immediately.
                </div>
              </div>

              <div class="flex items-center gap-2 bg-[var(--bg-canvas)] p-2 rounded-lg border border-amber-500/20">
                <code class="font-mono text-xs text-[var(--text-primary)] break-all select-all flex-1">
                  {newApiKey}
                </code>
                <Button variant="secondary" size="sm" onclick={handleCopyKey}>
                  {#if copied}
                    <Check class="w-3.5 h-3.5 text-emerald-500" />
                    Copied
                  {:else}
                    <Copy class="w-3.5 h-3.5" />
                    Copy
                  {/if}
                </Button>
              </div>
            </div>
          {/if}

          <div class="p-4 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface-elevated)] space-y-3">
            <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
              <div class="space-y-1">
                <div class="flex items-center gap-2">
                  <Key class="w-4 h-4 text-indigo-500" />
                  <span class="text-sm font-semibold text-[var(--text-primary)]">Live Ingestion Key</span>
                </div>
                <p class="text-xs text-[var(--text-muted)]">
                  Use this key in your SDK initialization (<code class="text-[var(--text-secondary)]">StreamPulse("sp_live_...")</code>).
                </p>
              </div>

              <Button
                variant="outline"
                size="sm"
                onclick={() => (isRotateModalOpen = true)}
                class="shrink-0"
              >
                <RefreshCw class="w-3.5 h-3.5" />
                Rotate API Key
              </Button>
            </div>
          </div>
        </div>
      </Card>
    </div>
  {/if}
</div>

<!-- Key Rotation Confirmation Modal -->
<Modal
  open={isRotateModalOpen}
  title="Rotate API Key?"
  confirmText="Rotate Key Immediately"
  confirmVariant="danger"
  confirmLoading={rotating}
  onconfirm={confirmRotateKey}
  oncancel={() => (isRotateModalOpen = false)}
>
  <div class="space-y-3">
    <div class="flex items-start gap-3 p-3 rounded-lg bg-rose-500/10 border border-rose-500/20 text-rose-500">
      <ShieldAlert class="w-5 h-5 shrink-0 mt-0.5" />
      <div class="text-xs leading-relaxed">
        <strong>Warning:</strong> All existing active keys for <strong>{project?.name}</strong> will be immediately revoked. Any running backend services or SDK clients sending events with the old key will fail until updated.
      </div>
    </div>
    <p class="text-xs text-[var(--text-muted)]">
      Are you sure you want to proceed with this rotation?
    </p>
  </div>
</Modal>
