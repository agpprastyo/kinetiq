<script lang="ts">
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { api, toSafeUserMessage, type Project, type ProjectApiKey } from "$lib/api";
  import { copyToClipboard } from "$lib/utils";
  import Card from "$lib/components/ui/Card.svelte";
  import Button from "$lib/components/ui/Button.svelte";
  import Badge from "$lib/components/ui/Badge.svelte";
  import Modal from "$lib/components/ui/Modal.svelte";
  import {
    KeyRound,
    RefreshCw,
    Copy,
    Check,
    AlertTriangle,
    ShieldAlert,
    Plus,
    Trash2,
    Save,
    Globe,
    Clock,
    ShieldCheck,
    Gauge,
    ArrowLeft,
    Send,
    Terminal
  } from "lucide-svelte";

  const projectId = $derived(page.params.projectId as string);

  let project = $state<Project | null>(null);
  let allProjects = $state<Project[]>([]);
  let apiKeys = $state<ProjectApiKey[]>([]);
  let loading = $state(true);
  let error = $state<string | null>(null);

  // Project General & Governance form states
  let projectName = $state("");
  let projectStatus = $state<"active" | "paused">("active");
  let retentionDays = $state(90);
  let allowedOriginsText = $state("*");
  let rateLimitPerSec = $state(1000);
  let anonymizeIp = $state(false);

  let savingSettings = $state(false);
  let settingsMessage = $state<{ type: "success" | "error"; text: string } | null>(null);

  // Multi-API Key states
  let isCreateKeyModalOpen = $state(false);
  let newKeyName = $state("");
  let newKeyEnv = $state<"live" | "test">("live");
  let creatingKey = $state(false);
  let newlyCreatedPlainKey = $state<string | null>(null);
  let newlyCreatedKeyLabel = $state("");
  let copiedKey = $state(false);
  let copiedProjectId = $state(false);
  let testingKey = $state(false);
  let testKeySuccess = $state(false);

  // Revoke & Rotate Modal states
  let keyToRevoke = $state<ProjectApiKey | null>(null);
  let revokingKey = $state(false);
  let isRotateModalOpen = $state(false);
  let rotating = $state(false);

  // Danger Zone states
  let isPurgeModalOpen = $state(false);
  let purging = $state(false);
  let purgeResultMessage = $state<string | null>(null);

  let isDeleteModalOpen = $state(false);
  let deleteConfirmInput = $state("");
  let deletingProject = $state(false);

  function normalizeAllowedOrigins(raw: unknown): string {
    if (Array.isArray(raw)) {
      return raw.length > 0 ? raw.join(", ") : "*";
    }
    if (typeof raw === "string" && raw.trim().length > 0) {
      return raw.trim();
    }
    return "*";
  }

  async function loadProjectAndKeys() {
    if (!projectId) return;
    loading = true;
    error = null;
    try {
      const [proj, keys, projectsList] = await Promise.all([
        api.getProject(projectId),
        api.listApiKeys(projectId).catch(() => []),
        api.getProjects().catch(() => []),
      ]);
      project = proj;
      apiKeys = Array.isArray(keys) ? keys : [];
      allProjects = Array.isArray(projectsList) ? projectsList : [];

      projectName = proj.name || "";
      projectStatus = proj.status === "paused" ? "paused" : "active";
      retentionDays = proj.retention_days ?? 90;
      allowedOriginsText = normalizeAllowedOrigins(proj.allowed_origins);
      rateLimitPerSec = proj.rate_limit_per_sec ?? 1000;
      anonymizeIp = Boolean(proj.anonymize_ip);
    } catch (e: any) {
      error = toSafeUserMessage(e, "Unable to load project settings right now.");
    } finally {
      loading = false;
    }
  }

  const duplicateNameConflict = $derived(
    projectName.trim().length > 0 &&
      allProjects.some(
        (p) =>
          p.id !== projectId &&
          p.name.trim().toLowerCase() === projectName.trim().toLowerCase()
      )
  );

  async function handleSaveSettings(e: SubmitEvent) {
    e.preventDefault();
    if (!projectId) return;
    settingsMessage = null;

    const trimmedName = projectName.trim();
    if (!trimmedName) {
      settingsMessage = { type: "error", text: "Project name cannot be empty." };
      return;
    }
    if (duplicateNameConflict) {
      settingsMessage = {
        type: "error",
        text: `Another project named "${trimmedName}" already exists. Project names must be unique.`
      };
      return;
    }

    savingSettings = true;
    try {
      const originsString = allowedOriginsText
        .split(",")
        .map((s) => s.trim())
        .filter(Boolean)
        .join(", ");

      const updated = await api.updateProject(projectId, {
        name: trimmedName,
        status: projectStatus,
        retention_days: Number(retentionDays),
        allowed_origins: originsString || "*",
        rate_limit_per_sec: Number(rateLimitPerSec),
        anonymize_ip: Boolean(anonymizeIp),
      });
      project = updated;
      settingsMessage = {
        type: "success",
        text: "Project settings and name updated successfully."
      };
    } catch (err: any) {
      settingsMessage = {
        type: "error",
        text: toSafeUserMessage(err, "Unable to save project settings.")
      };
    } finally {
      savingSettings = false;
    }
  }

  async function handleCreateApiKey() {
    if (!projectId) return;
    const label = newKeyName.trim() || "API Key";
    creatingKey = true;
    try {
      const res = await api.createApiKey(projectId, label, newKeyEnv);
      newlyCreatedPlainKey = res.api_key || res.raw_key || null;
      newlyCreatedKeyLabel = res.key?.name || res.name || label;
      testKeySuccess = false;
      isCreateKeyModalOpen = false;
      newKeyName = "";
      apiKeys = await api.listApiKeys(projectId);
    } catch (err: any) {
      settingsMessage = {
        type: "error",
        text: toSafeUserMessage(err, "Unable to create new API key.")
      };
      isCreateKeyModalOpen = false;
    } finally {
      creatingKey = false;
    }
  }

  async function handleConfirmRevokeKey() {
    if (!projectId || !keyToRevoke) return;
    revokingKey = true;
    try {
      await api.revokeApiKey(projectId, keyToRevoke.id);
      keyToRevoke = null;
      apiKeys = await api.listApiKeys(projectId);
    } catch (err: any) {
      settingsMessage = {
        type: "error",
        text: toSafeUserMessage(err, "Unable to revoke API key.")
      };
      keyToRevoke = null;
    } finally {
      revokingKey = false;
    }
  }

  async function confirmRotateAllKeys() {
    if (!projectId) return;
    rotating = true;
    try {
      const res = await api.rotateKey(projectId);
      project = res.project;
      newlyCreatedPlainKey = res.api_key;
      newlyCreatedKeyLabel = "Rotated Default Key";
      testKeySuccess = false;
      isRotateModalOpen = false;
      apiKeys = await api.listApiKeys(projectId);
    } catch (e: any) {
      settingsMessage = {
        type: "error",
        text: toSafeUserMessage(e, "Unable to rotate API keys right now.")
      };
      isRotateModalOpen = false;
    } finally {
      rotating = false;
    }
  }

  async function handleCopyPlainKey() {
    if (!newlyCreatedPlainKey) return;
    const ok = await copyToClipboard(newlyCreatedPlainKey);
    if (ok) {
      copiedKey = true;
      setTimeout(() => (copiedKey = false), 2000);
    }
  }

  async function handleCopyProjectId() {
    if (!project) return;
    const ok = await copyToClipboard(project.id);
    if (ok) {
      copiedProjectId = true;
      setTimeout(() => (copiedProjectId = false), 2000);
    }
  }

  async function handleSendTestWithNewKey() {
    if (!newlyCreatedPlainKey) return;
    testingKey = true;
    try {
      await api.sendTestEvent(newlyCreatedPlainKey, "api_key_verified", {
        key_label: newlyCreatedKeyLabel,
        source: "project_settings"
      });
      testKeySuccess = true;
      apiKeys = await api.listApiKeys(projectId);
    } catch (e: any) {
      settingsMessage = {
        type: "error",
        text: toSafeUserMessage(e, "Unable to send test event.")
      };
    } finally {
      testingKey = false;
    }
  }

  async function handleConfirmPurge() {
    if (!projectId) return;
    purging = true;
    purgeResultMessage = null;
    try {
      const res = await api.purgeEvents(projectId);
      const count = res.purged_count ?? res.purged_events ?? 0;
      isPurgeModalOpen = false;
      purgeResultMessage = `Successfully purged ${count.toLocaleString()} events from this project.`;
    } catch (e: any) {
      settingsMessage = {
        type: "error",
        text: toSafeUserMessage(e, "Unable to purge events right now.")
      };
      isPurgeModalOpen = false;
    } finally {
      purging = false;
    }
  }

  async function handleConfirmDeleteProject() {
    if (!projectId || !project) return;
    if (deleteConfirmInput.trim() !== project.name) return;
    deletingProject = true;
    try {
      await api.deleteProject(projectId);
      isDeleteModalOpen = false;
      goto("/app");
    } catch (e: any) {
      settingsMessage = {
        type: "error",
        text: toSafeUserMessage(e, "Unable to delete project right now.")
      };
      isDeleteModalOpen = false;
    } finally {
      deletingProject = false;
    }
  }

  $effect(() => {
    if (projectId) {
      loadProjectAndKeys();
    }
  });

  const activeKeysCount = $derived(apiKeys.filter((k) => !k.revoked_at).length);
  const primaryActivePrefix = $derived(
    apiKeys.find((k) => !k.revoked_at)?.key_prefix || "tlk_live_••••"
  );
</script>

<svelte:head>
  <title>{project ? `${project.name} Settings` : "Project Settings"} — Tilik</title>
</svelte:head>

<div class="space-y-6 w-full">
  <!-- Header -->
  <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
    <div>
      <a
        href="/app/projects/{projectId}"
        class="inline-flex items-center gap-1.5 text-xs font-medium text-[var(--text-secondary)] hover:text-[var(--brand-primary)] transition-colors"
      >
        <ArrowLeft class="w-3.5 h-3.5" />
        Back to Project Overview
      </a>
      <h1 class="text-2xl sm:text-3xl font-extrabold tracking-tight text-[var(--text-primary)] mt-1">
        Project Settings & API Keys
      </h1>
      <p class="text-xs sm:text-sm text-[var(--text-secondary)] mt-0.5">
        Per-project configuration for <strong>{project?.name || "this project"}</strong>: rename project, manage multiple API keys, retention TTL, and privacy guardrails.
      </p>
    </div>
  </div>

  {#if loading}
    <div class="p-16 text-center text-xs font-mono text-[var(--text-muted)]">
      LOADING PROJECT SETTINGS...
    </div>
  {:else if error}
    <div class="p-6 rounded-2xl border border-rose-500/25 bg-rose-500/10 text-rose-600 dark:text-rose-400 text-sm flex items-center justify-between">
      <span>{error}</span>
      <Button variant="secondary" size="sm" onclick={loadProjectAndKeys}>Try Again</Button>
    </div>
  {:else if project}
    <!-- Balanced 12-Column Bento Split (Eliminates right-side empty hole cleanly) -->
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
      <!-- LEFT COLUMN (8 cols): Multi-API Keys Table + General & Governance Form -->
      <div class="lg:col-span-8 space-y-6">
        <!-- 1. MULTI-API KEY MANAGEMENT CARD -->
        <Card class="space-y-5">
          <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-[var(--border-subtle)]">
            <div>
              <div class="flex items-center gap-2">
                <KeyRound class="w-4 h-4 text-[var(--brand-primary)]" />
                <h2 class="text-base font-bold text-[var(--text-primary)]">
                  Ingestion API Keys
                </h2>
                <Badge variant="emerald">{activeKeysCount} Active</Badge>
              </div>
              <p class="text-xs text-[var(--text-secondary)] mt-0.5">
                Issue separate keys per service or environment (<code class="font-mono text-[var(--brand-primary)]">tlk_live_...</code> / <code class="font-mono">tlk_test_...</code>) and revoke individual keys without downtime.
              </p>
            </div>

            <div class="flex items-center gap-2 shrink-0">
              <Button
                variant="secondary"
                size="sm"
                onclick={() => (isRotateModalOpen = true)}
                title="Revoke all active keys and issue a new default key"
              >
                <RefreshCw class="w-3.5 h-3.5" />
                Rotate All
              </Button>
              <Button
                variant="primary"
                size="sm"
                onclick={() => {
                  newKeyName = "";
                  newKeyEnv = "live";
                  isCreateKeyModalOpen = true;
                }}
              >
                <Plus class="w-3.5 h-3.5" />
                Create API Key
              </Button>
            </div>
          </div>

          {#if newlyCreatedPlainKey}
            <!-- One-time Secret Key Banner -->
            <div class="p-4 rounded-2xl border border-emerald-500/30 bg-[var(--brand-soft)]/50 space-y-3">
              <div class="flex items-start justify-between gap-3">
                <div class="flex items-start gap-2.5">
                  <AlertTriangle class="w-4 h-4 shrink-0 mt-0.5 text-[var(--brand-primary)]" />
                  <div class="text-xs text-[var(--text-primary)] leading-relaxed">
                    <strong>Copy your new API key ({newlyCreatedKeyLabel}) now!</strong> We only store its SHA-256 hash and will never show the full plaintext key again.
                  </div>
                </div>
                <button
                  type="button"
                  onclick={() => (newlyCreatedPlainKey = null)}
                  class="text-xs text-[var(--text-muted)] hover:text-[var(--text-primary)] cursor-pointer"
                >
                  Dismiss
                </button>
              </div>

              <div class="flex flex-wrap items-center gap-2 bg-[var(--bg-surface)] p-2.5 rounded-2xl border border-[var(--border-subtle)]">
                <code class="font-mono text-xs font-bold text-[var(--brand-primary)] break-all select-all flex-1 px-2">
                  {newlyCreatedPlainKey}
                </code>
                <Button variant="secondary" size="sm" onclick={handleCopyPlainKey}>
                  {#if copiedKey}
                    <Check class="w-3.5 h-3.5 text-[var(--brand-primary)]" />
                    Copied!
                  {:else}
                    <Copy class="w-3.5 h-3.5" />
                    Copy Key
                  {/if}
                </Button>
                {#if testKeySuccess}
                  <Badge variant="emerald" pulse={true}>
                    <Check class="w-3 h-3 mr-1" />
                    Verified!
                  </Badge>
                {:else}
                  <Button variant="primary" size="sm" onclick={handleSendTestWithNewKey} loading={testingKey}>
                    <Send class="w-3.5 h-3.5" />
                    Send Test Event
                  </Button>
                {/if}
              </div>
            </div>
          {/if}

          <!-- Keys Table -->
          <div class="overflow-x-auto">
            <table class="w-full text-left text-xs">
              <thead class="border-b border-[var(--border-subtle)] text-[11px] font-semibold uppercase tracking-wider text-[var(--text-muted)]">
                <tr>
                  <th class="pb-3 pr-4">Key Name</th>
                  <th class="pb-3 px-3">Env</th>
                  <th class="pb-3 px-3">Token Prefix</th>
                  <th class="pb-3 px-3">Created</th>
                  <th class="pb-3 px-3">Last Used</th>
                  <th class="pb-3 px-3">Status</th>
                  <th class="pb-3 pl-3 text-right">Action</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-[var(--border-subtle)]">
                {#if apiKeys.length === 0}
                  <tr>
                    <td colspan="7" class="py-8 text-center text-[var(--text-muted)]">
                      No API keys found. Click "Create API Key" to issue a key.
                    </td>
                  </tr>
                {:else}
                  {#each apiKeys as k (k.id)}
                    {@const isRevoked = Boolean(k.revoked_at)}
                    <tr class="hover:bg-[var(--bg-surface-muted)]/50 transition-colors {isRevoked ? 'opacity-55' : ''}">
                      <td class="py-3.5 pr-4 font-bold text-[var(--text-primary)]">
                        {k.name}
                      </td>
                      <td class="py-3.5 px-3">
                        <Badge variant={k.environment === "test" ? "amber" : "emerald"}>
                          {k.environment}
                        </Badge>
                      </td>
                      <td class="py-3.5 px-3 font-mono text-[11px] text-[var(--text-secondary)]">
                        <code class="px-2 py-0.5 rounded-md bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)]">
                          {k.key_prefix}••••
                        </code>
                      </td>
                      <td class="py-3.5 px-3 font-mono text-[11px] text-[var(--text-muted)]">
                        {new Date(k.created_at).toLocaleDateString([], { month: "short", day: "numeric", year: "numeric" })}
                      </td>
                      <td class="py-3.5 px-3 font-mono text-[11px] text-[var(--text-muted)]">
                        {#if k.last_used_at}
                          {new Date(k.last_used_at).toLocaleString([], { month: "short", day: "numeric", hour: "2-digit", minute: "2-digit" })}
                        {:else}
                          Never used
                        {/if}
                      </td>
                      <td class="py-3.5 px-3">
                        {#if isRevoked}
                          <Badge variant="rose">Revoked</Badge>
                        {:else}
                          <Badge variant="emerald" pulse={true}>Active</Badge>
                        {/if}
                      </td>
                      <td class="py-3.5 pl-3 text-right">
                        {#if !isRevoked}
                          <button
                            type="button"
                            onclick={() => (keyToRevoke = k)}
                            class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-[11px] font-semibold text-rose-600 hover:bg-rose-500/10 transition-colors cursor-pointer"
                          >
                            <Trash2 class="w-3 h-3" />
                            Revoke
                          </button>
                        {:else}
                          <span class="text-[11px] font-mono text-[var(--text-muted)]">
                            Revoked
                          </span>
                        {/if}
                      </td>
                    </tr>
                  {/each}
                {/if}
              </tbody>
            </table>
          </div>
        </Card>

        <!-- 2. PROJECT IDENTITY, RETENTION & GOVERNANCE SETTINGS FORM -->
        <Card>
          <form onsubmit={handleSaveSettings} class="space-y-6">
            <div class="pb-4 border-b border-[var(--border-subtle)] flex items-center justify-between">
              <div>
                <h2 class="text-base font-bold text-[var(--text-primary)]">
                  Project Identity & Ingestion Governance
                </h2>
                <p class="text-xs text-[var(--text-secondary)] mt-0.5">
                  Configure project name, ingestion state, data retention TTL, CORS origins, rate limits, and UU PDP privacy controls.
                </p>
              </div>
            </div>

            {#if settingsMessage}
              <div
                class="p-3.5 rounded-2xl text-xs font-medium flex items-center gap-2 {settingsMessage.type === 'success' ? 'bg-[var(--brand-soft)] text-[var(--brand-primary)] border border-emerald-500/20' : 'bg-rose-500/10 text-rose-600 dark:text-rose-400 border border-rose-500/25'}"
              >
                {#if settingsMessage.type === "success"}
                  <Check class="w-4 h-4 shrink-0" />
                {:else}
                  <AlertTriangle class="w-4 h-4 shrink-0" />
                {/if}
                <span>{settingsMessage.text}</span>
              </div>
            {/if}

            <div class="grid grid-cols-1 md:grid-cols-2 gap-5">
              <!-- Project Name (Unique) -->
              <div class="space-y-1.5">
                <label for="projNameInput" class="text-xs font-semibold text-[var(--text-secondary)] flex items-center justify-between">
                  <span>Project Name</span>
                  <span class="text-[10px] text-[var(--text-muted)]">Unique per workspace</span>
                </label>
                <input
                  id="projNameInput"
                  type="text"
                  bind:value={projectName}
                  class="w-full px-4 py-2.5 rounded-2xl bg-[var(--bg-surface-muted)] border {duplicateNameConflict ? 'border-rose-500' : 'border-[var(--border-subtle)] focus:border-[var(--brand-primary)]'} text-sm font-semibold text-[var(--text-primary)] focus:outline-none transition-colors"
                  required
                />
                {#if duplicateNameConflict}
                  <p class="text-[11px] text-rose-600 font-medium">
                    A project with this name already exists in your workspace.
                  </p>
                {/if}
              </div>

              <!-- Ingestion Pipeline Status -->
              <div class="space-y-1.5">
                <label for="projStatusSelect" class="text-xs font-semibold text-[var(--text-secondary)]">
                  Ingestion Pipeline Status
                </label>
                <select
                  id="projStatusSelect"
                  bind:value={projectStatus}
                  class="w-full px-4 py-2.5 rounded-2xl bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)] text-sm font-medium text-[var(--text-primary)] focus:outline-none focus:border-[var(--brand-primary)]"
                >
                  <option value="active">Active — Accepting incoming events</option>
                  <option value="paused">Paused — Temporarily drop incoming events</option>
                </select>
              </div>

              <!-- Data Retention TTL -->
              <div class="space-y-1.5">
                <label for="retentionSelect" class="text-xs font-semibold text-[var(--text-secondary)] flex items-center gap-1.5">
                  <Clock class="w-3.5 h-3.5 text-[var(--brand-primary)]" />
                  Event Data Retention (TTL)
                </label>
                <select
                  id="retentionSelect"
                  bind:value={retentionDays}
                  class="w-full px-4 py-2.5 rounded-2xl bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)] text-sm font-medium text-[var(--text-primary)] focus:outline-none focus:border-[var(--brand-primary)]"
                >
                  <option value={30}>30 Days (Starter)</option>
                  <option value={90}>90 Days (Standard Default)</option>
                  <option value={180}>180 Days (Growth)</option>
                  <option value={365}>365 Days (Enterprise Compliance)</option>
                </select>
              </div>

              <!-- Ingestion Rate Limit -->
              <div class="space-y-1.5">
                <label for="rateLimitInput" class="text-xs font-semibold text-[var(--text-secondary)] flex items-center gap-1.5">
                  <Gauge class="w-3.5 h-3.5 text-[var(--brand-primary)]" />
                  Max Ingestion Rate Limit (events / sec)
                </label>
                <input
                  id="rateLimitInput"
                  type="number"
                  min="10"
                  max="100000"
                  step="50"
                  bind:value={rateLimitPerSec}
                  class="w-full px-4 py-2.5 rounded-2xl bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)] text-sm font-mono text-[var(--text-primary)] focus:outline-none focus:border-[var(--brand-primary)]"
                />
              </div>

              <!-- CORS Allowed Origins -->
              <div class="space-y-1.5 md:col-span-2">
                <label for="corsInput" class="text-xs font-semibold text-[var(--text-secondary)] flex items-center gap-1.5">
                  <Globe class="w-3.5 h-3.5 text-[var(--brand-primary)]" />
                  Browser SDK Allowed CORS Origins (comma-separated)
                </label>
                <input
                  id="corsInput"
                  type="text"
                  bind:value={allowedOriginsText}
                  placeholder="*, https://app.yourdomain.id, http://localhost:5173"
                  class="w-full px-4 py-2.5 rounded-2xl bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)] text-xs font-mono text-[var(--text-primary)] focus:outline-none focus:border-[var(--brand-primary)]"
                />
                <p class="text-[11px] text-[var(--text-muted)]">
                  Use <code class="font-mono">*</code> to allow all browser origins or specify exact domains to prevent unauthorized frontend quota abuse.
                </p>
              </div>

              <!-- Privacy / IP Anonymization Toggle -->
              <div class="md:col-span-2 p-4 rounded-2xl bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)] flex items-center justify-between gap-4">
                <div class="flex items-start gap-3">
                  <div class="w-9 h-9 rounded-full bg-[var(--brand-soft)] text-[var(--brand-primary)] flex items-center justify-center shrink-0 mt-0.5">
                    <ShieldCheck class="w-4 h-4" />
                  </div>
                  <div>
                    <div class="text-sm font-bold text-[var(--text-primary)]">
                      Client IP Anonymization (UU PDP Indonesia & GDPR Compliance)
                    </div>
                    <p class="text-xs text-[var(--text-secondary)] mt-0.5">
                      Mask the last octet of IPv4 addresses and zero out IPv6 host bits in memory before persisting events to PostgreSQL.
                    </p>
                  </div>
                </div>
                <input
                  type="checkbox"
                  bind:checked={anonymizeIp}
                  class="w-5 h-5 accent-[var(--brand-primary)] rounded cursor-pointer shrink-0"
                />
              </div>
            </div>

            <div class="flex justify-end pt-2">
              <Button
                type="submit"
                variant="primary"
                size="md"
                loading={savingSettings}
                disabled={duplicateNameConflict || !projectName.trim()}
              >
                <Save class="w-4 h-4" />
                Save Project Settings
              </Button>
            </div>
          </form>
        </Card>
      </div>

      <!-- RIGHT COLUMN (4 cols): Project Metadata Summary, Quick SDK Reference & Danger Zone -->
      <div class="lg:col-span-4 space-y-6">
        <!-- Project Metadata & SDK Quick Card -->
        <div class="rounded-[24px] bg-gradient-to-br from-[#127852] via-[#106B49] to-[#0C5439] text-white p-6 shadow-[var(--shadow-bento)] space-y-4">
          <div class="flex items-center justify-between">
            <span class="text-xs font-semibold text-emerald-100">Project Summary</span>
            <span class="px-2.5 py-0.5 rounded-full text-[10px] font-mono uppercase bg-white/15 text-emerald-100">
              {project.status}
            </span>
          </div>

          <div>
            <h3 class="text-xl font-extrabold tracking-tight">{project.name}</h3>
            <div class="mt-2 p-2.5 rounded-xl bg-black/20 flex items-center justify-between text-[11px] font-mono text-emerald-100">
              <span class="truncate">{project.id}</span>
              <button
                type="button"
                onclick={handleCopyProjectId}
                class="ml-2 p-1 rounded hover:bg-white/10 text-white shrink-0 cursor-pointer"
                title="Copy Project UUID"
              >
                {#if copiedProjectId}
                  <Check class="w-3.5 h-3.5 text-emerald-300" />
                {:else}
                  <Copy class="w-3.5 h-3.5" />
                {/if}
              </button>
            </div>
          </div>

          <div class="space-y-2 pt-1">
            <div class="text-[11px] font-semibold text-emerald-100 flex items-center gap-1.5">
              <Terminal class="w-3.5 h-3.5" />
              Quick Ingestion Endpoint
            </div>
            <pre class="p-3 rounded-xl bg-black/25 text-[11px] font-mono text-emerald-100 overflow-x-auto leading-relaxed">POST /api/v1/ingest
Authorization: Bearer {primaryActivePrefix}••••</pre>
          </div>
        </div>

        <!-- Danger Zone Card -->
        <Card class="border-rose-500/25 space-y-4">
          <div>
            <h2 class="text-sm font-bold text-rose-600 dark:text-rose-400 flex items-center gap-2">
              <ShieldAlert class="w-4 h-4" />
              Danger Zone
            </h2>
            <p class="text-xs text-[var(--text-secondary)] mt-0.5">
              Irreversible actions scoped strictly to <strong>{project.name}</strong>.
            </p>
          </div>

          {#if purgeResultMessage}
            <div class="p-3 rounded-2xl bg-amber-500/10 border border-amber-500/25 text-xs font-medium text-amber-700 dark:text-amber-300">
              {purgeResultMessage}
            </div>
          {/if}

          <div class="divide-y divide-[var(--border-subtle)]">
            <!-- Purge Events -->
            <div class="py-3.5 first:pt-0 space-y-2.5">
              <div>
                <div class="text-xs font-bold text-[var(--text-primary)]">Purge All Telemetry Events</div>
                <p class="text-[11px] text-[var(--text-secondary)] mt-0.5">
                  Delete all recorded events while keeping project settings and API keys active.
                </p>
              </div>
              <Button variant="secondary" size="sm" onclick={() => (isPurgeModalOpen = true)} class="w-full">
                Purge Project Events
              </Button>
            </div>

            <!-- Delete Project -->
            <div class="py-3.5 last:pb-0 space-y-2.5">
              <div>
                <div class="text-xs font-bold text-rose-600 dark:text-rose-400">Delete Project Permanently</div>
                <p class="text-[11px] text-[var(--text-secondary)] mt-0.5">
                  Deletes this project, revokes all its API keys, and erases historical events.
                </p>
              </div>
              <Button
                variant="danger"
                size="sm"
                onclick={() => {
                  deleteConfirmInput = "";
                  isDeleteModalOpen = true;
                }}
                class="w-full"
              >
                <Trash2 class="w-3.5 h-3.5" />
                Delete Project
              </Button>
            </div>
          </div>
        </Card>
      </div>
    </div>
  {/if}
</div>

<!-- Create New Multi-API Key Modal -->
<Modal
  open={isCreateKeyModalOpen}
  title="Create New Ingestion API Key"
  description="Issue a dedicated API key for a specific microservice, mobile app, or staging environment."
  confirmText="Generate API Key"
  confirmVariant="primary"
  confirmLoading={creatingKey}
  onconfirm={handleCreateApiKey}
  oncancel={() => (isCreateKeyModalOpen = false)}
>
  <div class="space-y-4">
    <div class="space-y-1.5">
      <label for="keyLabelInput" class="text-xs font-semibold text-[var(--text-secondary)]">
        Key Name / Description
      </label>
      <input
        id="keyLabelInput"
        type="text"
        bind:value={newKeyName}
        placeholder="e.g. Production Android SDK, Next.js Web App"
        class="w-full px-3.5 py-2 rounded-2xl bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)] text-xs text-[var(--text-primary)] focus:outline-none focus:border-[var(--brand-primary)]"
      />
    </div>

    <div class="space-y-1.5">
      <label for="keyEnvSelect" class="text-xs font-semibold text-[var(--text-secondary)]">
        Environment Prefix
      </label>
      <select
        id="keyEnvSelect"
        bind:value={newKeyEnv}
        class="w-full px-3.5 py-2 rounded-2xl bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)] text-xs text-[var(--text-primary)] focus:outline-none focus:border-[var(--brand-primary)]"
      >
        <option value="live">Production Live (tlk_live_...)</option>
        <option value="test">Staging / Test (tlk_test_...)</option>
      </select>
    </div>
  </div>
</Modal>

<!-- Revoke Single API Key Modal -->
<Modal
  open={Boolean(keyToRevoke)}
  title="Revoke API Key?"
  confirmText="Revoke Key"
  confirmVariant="danger"
  confirmLoading={revokingKey}
  onconfirm={handleConfirmRevokeKey}
  oncancel={() => (keyToRevoke = null)}
>
  <p class="text-xs text-[var(--text-secondary)] leading-relaxed">
    Are you sure you want to revoke <strong>{keyToRevoke?.name}</strong> (<code class="font-mono">{keyToRevoke?.key_prefix}••••</code>)? Any application using this specific key will immediately receive <code class="font-mono">401 Unauthorized</code> responses, while your other active keys will continue working normally.
  </p>
</Modal>

<!-- Rotate All Keys Modal -->
<Modal
  open={isRotateModalOpen}
  title="Rotate All API Keys?"
  confirmText="Rotate All Keys"
  confirmVariant="danger"
  confirmLoading={rotating}
  onconfirm={confirmRotateAllKeys}
  oncancel={() => (isRotateModalOpen = false)}
>
  <div class="space-y-3">
    <div class="flex items-start gap-3 p-3 rounded-2xl bg-rose-500/10 border border-rose-500/20 text-rose-600 dark:text-rose-400">
      <ShieldAlert class="w-5 h-5 shrink-0 mt-0.5" />
      <div class="text-xs leading-relaxed">
        <strong>Warning:</strong> All existing active keys for <strong>{project?.name}</strong> will be immediately revoked and replaced by a single new default key.
      </div>
    </div>
  </div>
</Modal>

<!-- Purge All Events Confirmation Modal -->
<Modal
  open={isPurgeModalOpen}
  title="Purge All Project Events?"
  confirmText="Yes, Purge All Events"
  confirmVariant="danger"
  confirmLoading={purging}
  onconfirm={handleConfirmPurge}
  oncancel={() => (isPurgeModalOpen = false)}
>
  <p class="text-xs text-[var(--text-secondary)] leading-relaxed">
    This will permanently delete all historical telemetry events for <strong>{project?.name}</strong>. Your project configuration and API keys will remain intact.
  </p>
</Modal>

<!-- Delete Project Permanently Modal -->
<Modal
  open={isDeleteModalOpen}
  title="Delete Project Permanently?"
  confirmText="Delete Project"
  confirmVariant="danger"
  confirmLoading={deletingProject}
  onconfirm={handleConfirmDeleteProject}
  oncancel={() => (isDeleteModalOpen = false)}
>
  <div class="space-y-3">
    <p class="text-xs text-[var(--text-secondary)] leading-relaxed">
      This action cannot be undone. Type <strong class="text-[var(--text-primary)] font-mono">{project?.name}</strong> below to confirm permanent deletion:
    </p>
    <input
      type="text"
      bind:value={deleteConfirmInput}
      placeholder={project?.name}
      class="w-full px-3.5 py-2 rounded-2xl bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)] text-xs font-mono text-[var(--text-primary)] focus:outline-none focus:border-rose-500"
    />
  </div>
</Modal>
