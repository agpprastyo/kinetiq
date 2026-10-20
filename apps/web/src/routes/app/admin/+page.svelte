<script lang="ts">
  import { onMount } from "svelte";
  import { userStore } from "$lib/user.svelte";
  import {
    superadminApi,
    dlqApi,
    type PlatformOverview,
    type TenantDetail,
    type FinancialSummary,
    type AuditLogEntry,
    type DeadLetterItem,
    type DLQSummary
  } from "$lib/api";
  import Modal from "$lib/components/ui/Modal.svelte";
  import {
    ShieldCheck,
    Server,
    Users,
    Building2,
    DollarSign,
    AlertOctagon,
    History,
    RefreshCw,
    Activity,
    Layers,
    PauseCircle,
    PlayCircle,
    Sliders,
    Search,
    CheckCircle2,
    XCircle,
    ExternalLink,
    AlertTriangle,
    Database,
    Zap,
    RotateCcw,
    Trash2
  } from "lucide-svelte";

  type TabType = "telemetry" | "tenants" | "financials" | "dlq" | "audit";
  let activeTab = $state<TabType>("telemetry");

  // Telemetry & Overview State
  let loadingOverview = $state(true);
  let overview = $state<PlatformOverview | null>(null);
  let overviewError = $state<string | null>(null);

  // Tenants Governance State
  let loadingTenants = $state(false);
  let tenants = $state<TenantDetail[]>([]);
  let tenantSearch = $state("");
  let selectedTenantForQuota = $state<TenantDetail | null>(null);
  let newQuotaInput = $state<number>(100000);
  let newPlanInput = $state<string>("starter");
  let savingQuota = $state(false);

  // Project Emergency Actions
  let projectModalOpen = $state(false);
  let targetProjectId = $state("");
  let projectActionStatus = $state<"active" | "paused">("paused");
  let projectActionReason = $state("");
  let executingProjectAction = $state(false);

  // Financials State
  let loadingFinancials = $state(false);
  let financials = $state<FinancialSummary | null>(null);
  let reconcilingTxId = $state<string | null>(null);

  // DLQ Resilience State
  let loadingDLQ = $state(false);
  let dlqItems = $state<DeadLetterItem[]>([]);
  let dlqSummary = $state<DLQSummary | null>(null);
  let replayingId = $state<number | null>(null);
  let replayingAll = $state(false);
  let purgingAll = $state(false);

  // Audit Logs State
  let loadingAudit = $state(false);
  let auditLogs = $state<AuditLogEntry[]>([]);

  // Toast / notification feedback
  let feedbackMessage = $state<{ type: "success" | "error"; text: string } | null>(null);

  function setFeedback(type: "success" | "error", text: string) {
    feedbackMessage = { type, text };
    setTimeout(() => {
      feedbackMessage = null;
    }, 4000);
  }

  // Verification: is current user platform admin/owner?
  let isSuperadmin = $derived(
    userStore.current?.role === "owner" || userStore.current?.role === "admin"
  );

  async function loadOverview() {
    loadingOverview = true;
    overviewError = null;
    try {
      overview = await superadminApi.getOverview();
    } catch (e: any) {
      overviewError = e.message || "Failed to load platform overview";
    } finally {
      loadingOverview = false;
    }
  }

  async function loadTenants() {
    loadingTenants = true;
    try {
      const res = await superadminApi.listTenants(100, 0);
      tenants = res.tenants || [];
    } catch (e: any) {
      setFeedback("error", e.message || "Failed to load tenants");
    } finally {
      loadingTenants = false;
    }
  }

  async function loadFinancials() {
    loadingFinancials = true;
    try {
      financials = await superadminApi.getFinancials(50);
    } catch (e: any) {
      setFeedback("error", e.message || "Failed to load financials");
    } finally {
      loadingFinancials = false;
    }
  }

  async function loadDLQ() {
    loadingDLQ = true;
    try {
      const res = await dlqApi.listDeadLetters(50, 0);
      dlqItems = res.items || [];
      dlqSummary = res.summary || null;
    } catch (e: any) {
      setFeedback("error", e.message || "Failed to load DLQ records");
    } finally {
      loadingDLQ = false;
    }
  }

  async function loadAuditLogs() {
    loadingAudit = true;
    try {
      const res = await superadminApi.listAuditLogs(100, 0);
      auditLogs = res.logs || [];
    } catch (e: any) {
      setFeedback("error", e.message || "Failed to load audit logs");
    } finally {
      loadingAudit = false;
    }
  }

  function handleTabChange(tab: TabType) {
    activeTab = tab;
    if (tab === "telemetry" && !overview) loadOverview();
    if (tab === "tenants") loadTenants();
    if (tab === "financials") loadFinancials();
    if (tab === "dlq") loadDLQ();
    if (tab === "audit") loadAuditLogs();
  }

  async function handleSaveQuota() {
    if (!selectedTenantForQuota) return;
    savingQuota = true;
    try {
      await superadminApi.overrideTenantQuota(selectedTenantForQuota.organization_id, {
        monthly_event_quota: Number(newQuotaInput),
        plan: newPlanInput
      });
      setFeedback("success", `Quota for ${selectedTenantForQuota.organization_name} updated successfully.`);
      selectedTenantForQuota = null;
      loadTenants();
    } catch (e: any) {
      setFeedback("error", e.message || "Failed to update quota");
    } finally {
      savingQuota = false;
    }
  }

  async function handleExecuteProjectStatus() {
    if (!targetProjectId.trim()) return;
    executingProjectAction = true;
    try {
      await superadminApi.setProjectStatus(targetProjectId.trim(), {
        status: projectActionStatus,
        reason: projectActionReason || "Administrative override by platform owner"
      });
      setFeedback("success", `Project ${targetProjectId} marked as ${projectActionStatus}.`);
      projectModalOpen = false;
      targetProjectId = "";
      projectActionReason = "";
      loadOverview();
    } catch (e: any) {
      setFeedback("error", e.message || "Failed to update project status");
    } finally {
      executingProjectAction = false;
    }
  }

  async function handleReconcile(orderId: string, status: string) {
    reconcilingTxId = orderId;
    try {
      await superadminApi.reconcileTransaction(orderId, status);
      setFeedback("success", `Order ${orderId} reconciled to ${status}.`);
      loadFinancials();
    } catch (e: any) {
      setFeedback("error", e.message || "Failed to reconcile transaction");
    } finally {
      reconcilingTxId = null;
    }
  }

  async function handleReplayDLQ(id: number) {
    replayingId = id;
    try {
      await dlqApi.replayDeadLetter(id);
      setFeedback("success", `Dead letter record #${id} replayed onto stream.`);
      loadDLQ();
    } catch (e: any) {
      setFeedback("error", e.message || "Failed to replay message");
    } finally {
      replayingId = null;
    }
  }

  async function handleReplayAllDLQ() {
    replayingAll = true;
    try {
      const res = await dlqApi.replayAllDeadLetters();
      setFeedback("success", `Replayed ${res.count} dead letters onto stream.`);
      loadDLQ();
    } catch (e: any) {
      setFeedback("error", e.message || "Failed to replay all messages");
    } finally {
      replayingAll = false;
    }
  }

  async function handlePurgeAllDLQ() {
    if (!confirm("Are you sure you want to permanently purge all dead letters in the queue?")) return;
    purgingAll = true;
    try {
      await dlqApi.purgeAllDeadLetters();
      setFeedback("success", "Purged all dead letter records.");
      loadDLQ();
    } catch (e: any) {
      setFeedback("error", e.message || "Failed to purge DLQ");
    } finally {
      purgingAll = false;
    }
  }

  let filteredTenants = $derived(
    tenants.filter(
      (t) =>
        t.organization_name.toLowerCase().includes(tenantSearch.toLowerCase()) ||
        t.slug.toLowerCase().includes(tenantSearch.toLowerCase()) ||
        t.organization_id.toLowerCase().includes(tenantSearch.toLowerCase())
    )
  );

  onMount(() => {
    loadOverview();
  });
</script>

<svelte:head>
  <title>Mission Control — Tilik Internal Control Plane</title>
</svelte:head>

<div class="max-w-7xl mx-auto space-y-8 animate-fade-in pb-16">
  <!-- Feedback Banner -->
  {#if feedbackMessage}
    <div
      class="p-4 rounded-2xl flex items-center justify-between text-sm shadow-md transition-all {feedbackMessage.type === 'success' ? 'bg-emerald-500/10 border border-emerald-500/30 text-emerald-400' : 'bg-red-500/10 border border-red-500/30 text-red-400'}"
    >
      <div class="flex items-center gap-2">
        {#if feedbackMessage.type === "success"}
          <CheckCircle2 class="w-5 h-5 shrink-0" />
        {:else}
          <AlertOctagon class="w-5 h-5 shrink-0" />
        {/if}
        <span>{feedbackMessage.text}</span>
      </div>
      <button onclick={() => (feedbackMessage = null)} class="opacity-75 hover:opacity-100 cursor-pointer text-xs">Dismiss</button>
    </div>
  {/if}

  <!-- Header & Access Badge -->
  <div class="flex flex-col md:flex-row md:items-center justify-between gap-4 border-b border-[var(--border-subtle)] pb-6">
    <div class="space-y-1">
      <div class="flex items-center gap-3">
        <div class="w-10 h-10 rounded-2xl bg-amber-500/10 border border-amber-500/20 flex items-center justify-center text-amber-400">
          <ShieldCheck class="w-5 h-5" />
        </div>
        <div>
          <div class="flex items-center gap-2">
            <h1 class="text-2xl font-bold tracking-tight text-[var(--text-primary)]">Tilik Mission Control</h1>
            <span class="px-2.5 py-0.5 rounded-full text-[10px] font-bold tracking-wider uppercase bg-amber-500/15 text-amber-400 border border-amber-500/30">
              Platform Owner
            </span>
          </div>
          <p class="text-sm text-[var(--text-secondary)]">Internal governance, cluster telemetry, tenant limits, and financial reconciliation.</p>
        </div>
      </div>
    </div>

    <!-- Quick Emergency Pause Button -->
    <div class="flex items-center gap-3">
      <button
        onclick={() => {
          projectActionStatus = "paused";
          projectModalOpen = true;
        }}
        class="inline-flex items-center gap-2 px-4 py-2 rounded-xl text-xs font-semibold bg-rose-500/15 hover:bg-rose-500/25 text-rose-400 border border-rose-500/30 transition-all cursor-pointer shadow-xs"
      >
        <PauseCircle class="w-4 h-4" />
        Emergency Project Control
      </button>

      <button
        onclick={() => {
          if (activeTab === "telemetry") loadOverview();
          if (activeTab === "tenants") loadTenants();
          if (activeTab === "financials") loadFinancials();
          if (activeTab === "dlq") loadDLQ();
          if (activeTab === "audit") loadAuditLogs();
        }}
        class="inline-flex items-center gap-2 px-3.5 py-2 rounded-xl text-xs font-medium bg-[var(--bg-surface)] hover:bg-[var(--bg-surface-elevated)] border border-[var(--border-subtle)] text-[var(--text-secondary)] hover:text-[var(--text-primary)] transition-all cursor-pointer"
        title="Refresh Data"
      >
        <RefreshCw class="w-3.5 h-3.5 {loadingOverview || loadingTenants || loadingFinancials || loadingDLQ || loadingAudit ? 'animate-spin' : ''}" />
        Sync
      </button>
    </div>
  </div>

  {#if !isSuperadmin}
    <!-- Unauthorized Fallback Banner -->
    <div class="p-8 rounded-3xl bg-amber-500/5 border border-amber-500/20 text-center space-y-4">
      <div class="w-12 h-12 rounded-full bg-amber-500/10 text-amber-400 flex items-center justify-center mx-auto">
        <AlertTriangle class="w-6 h-6" />
      </div>
      <div class="max-w-md mx-auto space-y-1">
        <h3 class="text-base font-semibold text-[var(--text-primary)]">Restricted Access</h3>
        <p class="text-xs text-[var(--text-secondary)]">
          You are signed in as <span class="font-mono text-[var(--text-primary)]">{userStore.current?.email || 'Guest'}</span> with role
          <span class="font-mono text-amber-400">{userStore.current?.role || 'user'}</span>. Platform Mission Control requires owner or admin permissions.
        </p>
      </div>
    </div>
  {:else}
    <!-- Tab Controls Pill -->
    <div class="flex items-center gap-1.5 p-1 rounded-2xl bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)] overflow-x-auto">
      <button
        onclick={() => handleTabChange("telemetry")}
        class="flex items-center gap-2 px-4 py-2 rounded-xl text-xs font-medium transition-all cursor-pointer whitespace-nowrap {activeTab === 'telemetry' ? 'bg-[var(--bg-surface)] text-[var(--text-primary)] font-semibold shadow-xs' : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)]'}"
      >
        <Server class="w-4 h-4 text-emerald-400" />
        Cluster Telemetry
      </button>

      <button
        onclick={() => handleTabChange("tenants")}
        class="flex items-center gap-2 px-4 py-2 rounded-xl text-xs font-medium transition-all cursor-pointer whitespace-nowrap {activeTab === 'tenants' ? 'bg-[var(--bg-surface)] text-[var(--text-primary)] font-semibold shadow-xs' : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)]'}"
      >
        <Building2 class="w-4 h-4 text-blue-400" />
        Workspaces & Quotas
      </button>

      <button
        onclick={() => handleTabChange("financials")}
        class="flex items-center gap-2 px-4 py-2 rounded-xl text-xs font-medium transition-all cursor-pointer whitespace-nowrap {activeTab === 'financials' ? 'bg-[var(--bg-surface)] text-[var(--text-primary)] font-semibold shadow-xs' : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)]'}"
      >
        <DollarSign class="w-4 h-4 text-amber-400" />
        Financials & Revenue
      </button>

      <button
        onclick={() => handleTabChange("dlq")}
        class="flex items-center gap-2 px-4 py-2 rounded-xl text-xs font-medium transition-all cursor-pointer whitespace-nowrap {activeTab === 'dlq' ? 'bg-[var(--bg-surface)] text-[var(--text-primary)] font-semibold shadow-xs' : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)]'}"
      >
        <AlertOctagon class="w-4 h-4 text-rose-400" />
        DLQ & Resilience
      </button>

      <button
        onclick={() => handleTabChange("audit")}
        class="flex items-center gap-2 px-4 py-2 rounded-xl text-xs font-medium transition-all cursor-pointer whitespace-nowrap {activeTab === 'audit' ? 'bg-[var(--bg-surface)] text-[var(--text-primary)] font-semibold shadow-xs' : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)]'}"
      >
        <History class="w-4 h-4 text-purple-400" />
        Audit Trail
      </button>
    </div>

    <!-- TAB 1: CLUSTER TELEMETRY & SYSTEM HEALTH -->
    {#if activeTab === "telemetry"}
      <div class="space-y-6">
        {#if loadingOverview}
          <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
            {#each Array(4) as _}
              <div class="h-32 rounded-3xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] animate-pulse"></div>
            {/each}
          </div>
        {:else if overviewError}
          <div class="p-6 rounded-2xl bg-red-500/10 border border-red-500/20 text-red-400 text-sm">
            {overviewError}
          </div>
        {:else if overview}
          <!-- Metrics Cards -->
          <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
            <div class="p-5 rounded-3xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] space-y-3">
              <div class="flex items-center justify-between text-xs text-[var(--text-secondary)]">
                <span>Total Ingested Events</span>
                <Zap class="w-4 h-4 text-amber-400" />
              </div>
              <div class="text-3xl font-extrabold text-[var(--text-primary)] font-mono">
                {overview.total_events.toLocaleString()}
              </div>
              <div class="text-[11px] text-[var(--text-muted)] flex items-center gap-1.5">
                <span class="w-2 h-2 rounded-full bg-emerald-400"></span>
                Permanent storage retention
              </div>
            </div>

            <div class="p-5 rounded-3xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] space-y-3">
              <div class="flex items-center justify-between text-xs text-[var(--text-secondary)]">
                <span>Redis Stream Lag</span>
                <Activity class="w-4 h-4 text-emerald-400" />
              </div>
              <div class="text-3xl font-extrabold text-[var(--text-primary)] font-mono">
                {overview.live_stream_lag.toLocaleString()}
              </div>
              <div class="text-[11px] text-[var(--text-muted)]">
                Queue lag on <code class="text-emerald-400">events:stream</code>
              </div>
            </div>

            <div class="p-5 rounded-3xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] space-y-3">
              <div class="flex items-center justify-between text-xs text-[var(--text-secondary)]">
                <span>Registered Workspaces</span>
                <Building2 class="w-4 h-4 text-blue-400" />
              </div>
              <div class="text-3xl font-extrabold text-[var(--text-primary)] font-mono">
                {overview.total_organizations}
              </div>
              <div class="text-[11px] text-[var(--text-muted)]">
                Across {overview.total_projects} projects & {overview.total_users} users
              </div>
            </div>

            <div class="p-5 rounded-3xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] space-y-3">
              <div class="flex items-center justify-between text-xs text-[var(--text-secondary)]">
                <span>Dead Letters (DLQ)</span>
                <AlertOctagon class="w-4 h-4 text-rose-400" />
              </div>
              <div class="text-3xl font-extrabold text-[var(--text-primary)] font-mono">
                {overview.total_dead_letters}
              </div>
              <div class="text-[11px] text-[var(--text-muted)]">
                Poison pill or failed events
              </div>
            </div>
          </div>

          <!-- Deep Infrastructure Health Panels -->
          <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
            <!-- PostgreSQL Connection Pool Status -->
            <div class="p-6 rounded-3xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] space-y-4">
              <div class="flex items-center justify-between">
                <div class="flex items-center gap-2.5">
                  <Database class="w-4 h-4 text-blue-400" />
                  <h3 class="text-sm font-semibold text-[var(--text-primary)]">PostgreSQL Pgxpool Health</h3>
                </div>
                <span class="px-2.5 py-0.5 rounded-full text-[10px] font-semibold bg-emerald-500/10 text-emerald-400 border border-emerald-500/20">
                  {overview.system_health}
                </span>
              </div>

              <div class="grid grid-cols-2 sm:grid-cols-4 gap-3 pt-2">
                <div class="p-3 rounded-2xl bg-[var(--bg-surface-muted)] text-center">
                  <div class="text-xs text-[var(--text-secondary)]">Acquired</div>
                  <div class="text-lg font-bold text-[var(--text-primary)] font-mono">{overview.database_stats.acquired_conns}</div>
                </div>
                <div class="p-3 rounded-2xl bg-[var(--bg-surface-muted)] text-center">
                  <div class="text-xs text-[var(--text-secondary)]">Idle</div>
                  <div class="text-lg font-bold text-[var(--text-primary)] font-mono">{overview.database_stats.idle_conns}</div>
                </div>
                <div class="p-3 rounded-2xl bg-[var(--bg-surface-muted)] text-center">
                  <div class="text-xs text-[var(--text-secondary)]">Total Active</div>
                  <div class="text-lg font-bold text-[var(--text-primary)] font-mono">{overview.database_stats.total_conns}</div>
                </div>
                <div class="p-3 rounded-2xl bg-[var(--bg-surface-muted)] text-center">
                  <div class="text-xs text-[var(--text-secondary)]">Max Limit</div>
                  <div class="text-lg font-bold text-[var(--text-primary)] font-mono">{overview.database_stats.max_conns}</div>
                </div>
              </div>

              <!-- Connection Bar -->
              <div class="space-y-1.5 pt-2">
                <div class="flex justify-between text-xs text-[var(--text-secondary)]">
                  <span>Pool Capacity Used</span>
                  <span>{Math.round((overview.database_stats.total_conns / Math.max(overview.database_stats.max_conns, 1)) * 100)}%</span>
                </div>
                <div class="w-full h-2 rounded-full bg-[var(--bg-surface-muted)] overflow-hidden">
                  <div
                    class="h-full bg-blue-500 rounded-full transition-all"
                    style="width: {(overview.database_stats.total_conns / Math.max(overview.database_stats.max_conns, 1)) * 100}%"
                  ></div>
                </div>
              </div>
            </div>

            <!-- Ingestion Stream Consumers & Workers -->
            <div class="p-6 rounded-3xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] space-y-4">
              <div class="flex items-center justify-between">
                <div class="flex items-center gap-2.5">
                  <Server class="w-4 h-4 text-emerald-400" />
                  <h3 class="text-sm font-semibold text-[var(--text-primary)]">Stream Consumers & Workers</h3>
                </div>
                <span class="px-2.5 py-0.5 rounded-full text-[10px] font-semibold bg-blue-500/10 text-blue-400 border border-blue-500/20">
                  Redis Stream: events:stream
                </span>
              </div>

              <div class="space-y-3 pt-2">
                <div class="flex items-center justify-between p-3.5 rounded-2xl bg-[var(--bg-surface-muted)]">
                  <div class="space-y-0.5">
                    <div class="text-xs font-semibold text-[var(--text-primary)]">Active Worker Threads</div>
                    <div class="text-[11px] text-[var(--text-secondary)]">Consumer group participants reading batches</div>
                  </div>
                  <div class="text-lg font-bold text-[var(--brand-primary)] font-mono">
                    {overview.active_workers_count}
                  </div>
                </div>

                <div class="flex items-center justify-between p-3.5 rounded-2xl bg-[var(--bg-surface-muted)]">
                  <div class="space-y-0.5">
                    <div class="text-xs font-semibold text-[var(--text-primary)]">Snapshot Timestamp</div>
                    <div class="text-[11px] text-[var(--text-secondary)]">Live cluster synchronization time</div>
                  </div>
                  <div class="text-xs font-mono text-[var(--text-secondary)]">
                    {new Date(overview.timestamp).toLocaleTimeString()}
                  </div>
                </div>
              </div>
            </div>
          </div>
        {/if}
      </div>
    {/if}

    <!-- TAB 2: WORKSPACES & QUOTAS GOVERNANCE -->
    {#if activeTab === "tenants"}
      <div class="space-y-6">
        <!-- Search bar -->
        <div class="flex flex-col sm:flex-row items-center justify-between gap-4">
          <div class="relative w-full sm:w-80">
            <Search class="w-4 h-4 absolute left-3.5 top-1/2 -translate-y-1/2 text-[var(--text-muted)]" />
            <input
              type="text"
              placeholder="Search tenant name, slug, ID..."
              bind:value={tenantSearch}
              class="w-full pl-10 pr-4 py-2 rounded-xl text-xs bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-[var(--text-primary)] focus:outline-none focus:border-[var(--brand-primary)]"
            />
          </div>
          <div class="text-xs text-[var(--text-secondary)]">
            Showing <span class="font-semibold text-[var(--text-primary)]">{filteredTenants.length}</span> workspaces
          </div>
        </div>

        <!-- Tenants Table -->
        <div class="rounded-3xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] overflow-hidden shadow-xs">
          <div class="overflow-x-auto">
            <table class="w-full text-left text-xs border-collapse">
              <thead>
                <tr class="border-b border-[var(--border-subtle)] bg-[var(--bg-surface-muted)]/50 text-[var(--text-secondary)] uppercase tracking-wider text-[10px]">
                  <th class="py-3 px-4">Workspace / Organization</th>
                  <th class="py-3 px-4">Plan Tier</th>
                  <th class="py-3 px-4">Monthly Quota</th>
                  <th class="py-3 px-4">Current Usage</th>
                  <th class="py-3 px-4">Usage %</th>
                  <th class="py-3 px-4">Projects</th>
                  <th class="py-3 px-4 text-right">Action</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-[var(--border-subtle)]">
                {#if loadingTenants}
                  <tr>
                    <td colspan="7" class="py-8 text-center text-xs text-[var(--text-muted)]">Loading workspaces...</td>
                  </tr>
                {:else if filteredTenants.length === 0}
                  <tr>
                    <td colspan="7" class="py-8 text-center text-xs text-[var(--text-muted)]">No workspaces found matching query.</td>
                  </tr>
                {:else}
                  {#each filteredTenants as t}
                    <tr class="hover:bg-[var(--bg-surface-muted)]/40 transition-colors">
                      <td class="py-3.5 px-4">
                        <div class="font-semibold text-[var(--text-primary)]">{t.organization_name}</div>
                        <div class="text-[11px] text-[var(--text-muted)] font-mono">{t.slug} • {t.organization_id}</div>
                      </td>
                      <td class="py-3.5 px-4">
                        <span class="px-2.5 py-0.5 rounded-full text-[10px] font-semibold uppercase tracking-wider {t.plan === 'enterprise' ? 'bg-purple-500/15 text-purple-400 border border-purple-500/30' : t.plan === 'growth' ? 'bg-blue-500/15 text-blue-400 border border-blue-500/30' : 'bg-emerald-500/15 text-emerald-400 border border-emerald-500/30'}">
                          {t.plan}
                        </span>
                      </td>
                      <td class="py-3.5 px-4 font-mono font-medium text-[var(--text-primary)]">
                        {t.monthly_event_quota.toLocaleString()}
                      </td>
                      <td class="py-3.5 px-4 font-mono text-[var(--text-secondary)]">
                        {t.current_month_usage.toLocaleString()}
                      </td>
                      <td class="py-3.5 px-4">
                        <div class="flex items-center gap-2">
                          <div class="w-16 h-1.5 rounded-full bg-[var(--bg-surface-muted)] overflow-hidden">
                            <div
                              class="h-full rounded-full {t.usage_percentage >= 90 ? 'bg-rose-500' : t.usage_percentage >= 70 ? 'bg-amber-500' : 'bg-emerald-500'}"
                              style="width: {Math.min(t.usage_percentage, 100)}%"
                            ></div>
                          </div>
                          <span class="text-[11px] font-mono {t.usage_percentage >= 90 ? 'text-rose-400 font-bold' : 'text-[var(--text-secondary)]'}">
                            {t.usage_percentage.toFixed(1)}%
                          </span>
                        </div>
                      </td>
                      <td class="py-3.5 px-4 text-[var(--text-secondary)] font-mono">
                        {t.total_projects}
                      </td>
                      <td class="py-3.5 px-4 text-right">
                        <button
                          onclick={() => {
                            selectedTenantForQuota = t;
                            newQuotaInput = t.monthly_event_quota;
                            newPlanInput = t.plan;
                          }}
                          class="px-2.5 py-1 rounded-lg text-xs font-semibold bg-[var(--bg-surface-muted)] hover:bg-[var(--brand-soft)] hover:text-[var(--brand-primary)] border border-[var(--border-subtle)] text-[var(--text-secondary)] transition-all cursor-pointer"
                        >
                          Override Quota
                        </button>
                      </td>
                    </tr>
                  {/each}
                {/if}
              </tbody>
            </table>
          </div>
        </div>
      </div>
    {/if}

    <!-- TAB 3: FINANCIALS & REVENUE -->
    {#if activeTab === "financials"}
      <div class="space-y-6">
        {#if loadingFinancials}
          <div class="grid grid-cols-1 sm:grid-cols-4 gap-4">
            {#each Array(4) as _}
              <div class="h-28 rounded-3xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] animate-pulse"></div>
            {/each}
          </div>
        {:else if financials}
          <div class="grid grid-cols-1 sm:grid-cols-4 gap-4">
            <div class="p-5 rounded-3xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] space-y-2">
              <div class="text-xs text-[var(--text-secondary)]">Revenue (Midtrans IDR)</div>
              <div class="text-2xl font-extrabold text-[var(--text-primary)] font-mono">
                Rp {financials.total_revenue_idr.toLocaleString("id-ID")}
              </div>
              <div class="text-[11px] text-[var(--text-muted)]">Settled & Paid</div>
            </div>

            <div class="p-5 rounded-3xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] space-y-2">
              <div class="text-xs text-[var(--text-secondary)]">Revenue (Stripe USD)</div>
              <div class="text-2xl font-extrabold text-[var(--text-primary)] font-mono">
                ${financials.total_revenue_usd.toLocaleString("en-US", { minimumFractionDigits: 2 })}
              </div>
              <div class="text-[11px] text-[var(--text-muted)]">International Cards</div>
            </div>

            <div class="p-5 rounded-3xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] space-y-2">
              <div class="text-xs text-[var(--text-secondary)]">Paid Transactions</div>
              <div class="text-2xl font-extrabold text-emerald-400 font-mono">
                {financials.paid_transactions_count}
              </div>
              <div class="text-[11px] text-[var(--text-muted)]">Success checkouts</div>
            </div>

            <div class="p-5 rounded-3xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] space-y-2">
              <div class="text-xs text-[var(--text-secondary)]">Pending Orders</div>
              <div class="text-2xl font-extrabold text-amber-400 font-mono">
                {financials.pending_transactions_count}
              </div>
              <div class="text-[11px] text-[var(--text-muted)]">Awaiting IPN / settlement</div>
            </div>
          </div>

          <!-- Transaction Ledger -->
          <div class="rounded-3xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] overflow-hidden shadow-xs">
            <div class="p-4 border-b border-[var(--border-subtle)] flex items-center justify-between">
              <h3 class="text-sm font-semibold text-[var(--text-primary)]">Recent Payment Orders</h3>
              <span class="text-xs text-[var(--text-muted)]">{financials.recent_transactions.length} orders shown</span>
            </div>
            <div class="overflow-x-auto">
              <table class="w-full text-left text-xs border-collapse">
                <thead>
                  <tr class="border-b border-[var(--border-subtle)] bg-[var(--bg-surface-muted)]/50 text-[var(--text-secondary)] uppercase tracking-wider text-[10px]">
                    <th class="py-3 px-4">Order ID</th>
                    <th class="py-3 px-4">Workspace</th>
                    <th class="py-3 px-4">Provider</th>
                    <th class="py-3 px-4">Plan</th>
                    <th class="py-3 px-4">Amount</th>
                    <th class="py-3 px-4">Status</th>
                    <th class="py-3 px-4">Date</th>
                    <th class="py-3 px-4 text-right">Manual Reconcile</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-[var(--border-subtle)]">
                  {#if financials.recent_transactions.length === 0}
                    <tr>
                      <td colspan="8" class="py-8 text-center text-xs text-[var(--text-muted)]">No transactions recorded yet.</td>
                    </tr>
                  {:else}
                    {#each financials.recent_transactions as tx}
                      <tr class="hover:bg-[var(--bg-surface-muted)]/40 transition-colors">
                        <td class="py-3 px-4 font-mono font-semibold text-[var(--text-primary)]">{tx.order_id}</td>
                        <td class="py-3 px-4 text-[var(--text-secondary)]">{tx.organization_name || tx.organization_id || "Personal"}</td>
                        <td class="py-3 px-4 uppercase text-[10px] font-semibold text-[var(--text-secondary)]">{tx.provider}</td>
                        <td class="py-3 px-4 capitalize">{tx.plan}</td>
                        <td class="py-3 px-4 font-mono font-bold text-[var(--text-primary)]">
                          {tx.currency} {tx.amount.toLocaleString()}
                        </td>
                        <td class="py-3 px-4">
                          <span class="px-2.5 py-0.5 rounded-full text-[10px] font-semibold uppercase {tx.status === 'paid' || tx.status === 'settled' ? 'bg-emerald-500/15 text-emerald-400 border border-emerald-500/30' : tx.status === 'pending' ? 'bg-amber-500/15 text-amber-400 border border-amber-500/30' : 'bg-red-500/15 text-red-400 border border-red-500/30'}">
                            {tx.status}
                          </span>
                        </td>
                        <td class="py-3 px-4 text-[var(--text-muted)] font-mono text-[11px]">
                          {new Date(tx.created_at).toLocaleString()}
                        </td>
                        <td class="py-3 px-4 text-right">
                          {#if tx.status !== "settled" && tx.status !== "paid"}
                            <button
                              onclick={() => handleReconcile(tx.order_id, "settled")}
                              disabled={reconcilingTxId === tx.order_id}
                              class="px-2.5 py-1 rounded-lg text-xs font-semibold bg-emerald-500/15 hover:bg-emerald-500/25 text-emerald-400 border border-emerald-500/30 transition-all cursor-pointer disabled:opacity-50"
                            >
                              {reconcilingTxId === tx.order_id ? "Reconciling..." : "Force Settle"}
                            </button>
                          {:else}
                            <span class="text-[11px] text-emerald-500 font-medium">Reconciled</span>
                          {/if}
                        </td>
                      </tr>
                    {/each}
                  {/if}
                </tbody>
              </table>
            </div>
          </div>
        {/if}
      </div>
    {/if}

    <!-- TAB 4: DLQ RESILIENCE & REPLAY -->
    {#if activeTab === "dlq"}
      <div class="space-y-6">
        <!-- Controls & Summary -->
        <div class="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4">
          <div>
            <h2 class="text-base font-bold text-[var(--text-primary)]">Dead-Letter Queue (DLQ) Management</h2>
            <p class="text-xs text-[var(--text-secondary)]">Inspect poison pills, view fatal schema errors, and replay dropped records onto the ingestion stream.</p>
          </div>

          <div class="flex items-center gap-2">
            <button
              onclick={handleReplayAllDLQ}
              disabled={replayingAll || dlqItems.length === 0}
              class="inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-xl text-xs font-semibold bg-emerald-500/15 hover:bg-emerald-500/25 text-emerald-400 border border-emerald-500/30 transition-all cursor-pointer disabled:opacity-50"
            >
              <RotateCcw class="w-3.5 h-3.5 {replayingAll ? 'animate-spin' : ''}" />
              {replayingAll ? "Replaying..." : "Replay All"}
            </button>

            <button
              onclick={handlePurgeAllDLQ}
              disabled={purgingAll || dlqItems.length === 0}
              class="inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-xl text-xs font-semibold bg-rose-500/15 hover:bg-rose-500/25 text-rose-400 border border-rose-500/30 transition-all cursor-pointer disabled:opacity-50"
            >
              <Trash2 class="w-3.5 h-3.5" />
              {purgingAll ? "Purging..." : "Purge All"}
            </button>
          </div>
        </div>

        <!-- DLQ Table -->
        <div class="rounded-3xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] overflow-hidden shadow-xs">
          <div class="overflow-x-auto">
            <table class="w-full text-left text-xs border-collapse">
              <thead>
                <tr class="border-b border-[var(--border-subtle)] bg-[var(--bg-surface-muted)]/50 text-[var(--text-secondary)] uppercase tracking-wider text-[10px]">
                  <th class="py-3 px-4">DLQ ID</th>
                  <th class="py-3 px-4">Event ID / Project</th>
                  <th class="py-3 px-4">Failure Reason</th>
                  <th class="py-3 px-4">Attempts</th>
                  <th class="py-3 px-4">Failed At</th>
                  <th class="py-3 px-4 text-right">Actions</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-[var(--border-subtle)]">
                {#if loadingDLQ}
                  <tr>
                    <td colspan="6" class="py-8 text-center text-xs text-[var(--text-muted)]">Loading dead letter items...</td>
                  </tr>
                {:else if dlqItems.length === 0}
                  <tr>
                    <td colspan="6" class="py-12 text-center text-xs text-[var(--text-muted)] space-y-2">
                      <div class="w-10 h-10 rounded-full bg-emerald-500/10 text-emerald-400 flex items-center justify-center mx-auto">
                        <CheckCircle2 class="w-5 h-5" />
                      </div>
                      <div>Queue is healthy. No dead-letter messages recorded.</div>
                    </td>
                  </tr>
                {:else}
                  {#each dlqItems as item}
                    <tr class="hover:bg-[var(--bg-surface-muted)]/40 transition-colors">
                      <td class="py-3.5 px-4 font-mono font-bold text-[var(--text-primary)]">#{item.id}</td>
                      <td class="py-3.5 px-4 space-y-0.5">
                        <div class="font-mono text-[11px] text-[var(--text-primary)]">{item.event_id || 'N/A'}</div>
                        <div class="text-[10px] text-[var(--text-muted)]">{item.project_name || item.project_id || 'Global'}</div>
                      </td>
                      <td class="py-3.5 px-4 text-rose-400 font-mono text-[11px] max-w-xs truncate" title={item.reason}>
                        {item.reason}
                      </td>
                      <td class="py-3.5 px-4 font-mono text-[var(--text-secondary)]">{item.attempts}</td>
                      <td class="py-3.5 px-4 font-mono text-[11px] text-[var(--text-muted)]">
                        {new Date(item.failed_at).toLocaleString()}
                      </td>
                      <td class="py-3.5 px-4 text-right">
                        <button
                          onclick={() => handleReplayDLQ(item.id)}
                          disabled={replayingId === item.id}
                          class="px-2.5 py-1 rounded-lg text-xs font-semibold bg-[var(--brand-soft)] hover:bg-[var(--brand-primary)] hover:text-white text-[var(--brand-primary)] border border-emerald-500/20 transition-all cursor-pointer disabled:opacity-50"
                        >
                          {replayingId === item.id ? "Replaying..." : "Replay"}
                        </button>
                      </td>
                    </tr>
                  {/each}
                {/if}
              </tbody>
            </table>
          </div>
        </div>
      </div>
    {/if}

    <!-- TAB 5: AUDIT TRAIL -->
    {#if activeTab === "audit"}
      <div class="space-y-6">
        <div>
          <h2 class="text-base font-bold text-[var(--text-primary)]">Platform Administrative Audit Trail</h2>
          <p class="text-xs text-[var(--text-secondary)]">Immutable historical log of all superadmin quota overrides, emergency project pauses, and financial settlements.</p>
        </div>

        <div class="rounded-3xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] overflow-hidden shadow-xs">
          <div class="overflow-x-auto">
            <table class="w-full text-left text-xs border-collapse">
              <thead>
                <tr class="border-b border-[var(--border-subtle)] bg-[var(--bg-surface-muted)]/50 text-[var(--text-secondary)] uppercase tracking-wider text-[10px]">
                  <th class="py-3 px-4">Action</th>
                  <th class="py-3 px-4">Actor</th>
                  <th class="py-3 px-4">Target Type & ID</th>
                  <th class="py-3 px-4">Details</th>
                  <th class="py-3 px-4">Timestamp</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-[var(--border-subtle)]">
                {#if loadingAudit}
                  <tr>
                    <td colspan="5" class="py-8 text-center text-xs text-[var(--text-muted)]">Loading audit records...</td>
                  </tr>
                {:else if auditLogs.length === 0}
                  <tr>
                    <td colspan="5" class="py-8 text-center text-xs text-[var(--text-muted)]">No administrative actions logged yet.</td>
                  </tr>
                {:else}
                  {#each auditLogs as log}
                    <tr class="hover:bg-[var(--bg-surface-muted)]/40 transition-colors">
                      <td class="py-3 px-4 font-mono font-bold {log.action.includes('PAUSE') ? 'text-rose-400' : log.action.includes('QUOTA') ? 'text-blue-400' : 'text-purple-400'}">
                        {log.action}
                      </td>
                      <td class="py-3 px-4">
                        <div class="font-semibold text-[var(--text-primary)]">{log.actor_email || log.actor_id}</div>
                      </td>
                      <td class="py-3 px-4 space-y-0.5">
                        <span class="px-2 py-0.5 rounded-full text-[10px] font-semibold bg-[var(--bg-surface-muted)] text-[var(--text-secondary)] border border-[var(--border-subtle)]">
                          {log.target_type}
                        </span>
                        <div class="font-mono text-[11px] text-[var(--text-muted)] truncate max-w-[180px]">{log.target_id}</div>
                      </td>
                      <td class="py-3 px-4 font-mono text-[11px] text-[var(--text-secondary)] max-w-sm truncate" title={JSON.stringify(log.details)}>
                        {JSON.stringify(log.details)}
                      </td>
                      <td class="py-3 px-4 font-mono text-[11px] text-[var(--text-muted)]">
                        {new Date(log.created_at).toLocaleString()}
                      </td>
                    </tr>
                  {/each}
                {/if}
              </tbody>
            </table>
          </div>
        </div>
      </div>
    {/if}
  {/if}
</div>

<!-- Modal 1: Override Tenant Quota -->
<Modal
  open={!!selectedTenantForQuota}
  title="Override Workspace Quota"
  oncancel={() => (selectedTenantForQuota = null)}
>
  {#if selectedTenantForQuota}
    <div class="space-y-4">
      <div class="p-4 rounded-2xl bg-[var(--bg-surface-muted)] space-y-1">
        <div class="text-xs font-semibold text-[var(--text-primary)]">{selectedTenantForQuota.organization_name}</div>
        <div class="text-[11px] text-[var(--text-secondary)] font-mono">Org ID: {selectedTenantForQuota.organization_id}</div>
      </div>

      <div class="space-y-1.5">
        <label for="tenant-plan-select" class="text-xs font-medium text-[var(--text-secondary)]">Plan Tier</label>
        <select
          id="tenant-plan-select"
          bind:value={newPlanInput}
          class="w-full px-3.5 py-2.5 rounded-xl text-xs bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-[var(--text-primary)] focus:outline-none focus:border-[var(--brand-primary)]"
        >
          <option value="starter">Starter (Free)</option>
          <option value="growth">Growth (Pro)</option>
          <option value="enterprise">Enterprise</option>
        </select>
      </div>

      <div class="space-y-1.5">
        <label for="tenant-quota-input" class="text-xs font-medium text-[var(--text-secondary)]">Monthly Event Quota</label>
        <input
          id="tenant-quota-input"
          type="number"
          min="0"
          step="10000"
          bind:value={newQuotaInput}
          class="w-full px-3.5 py-2.5 rounded-xl text-xs font-mono bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-[var(--text-primary)] focus:outline-none focus:border-[var(--brand-primary)]"
        />
        <div class="text-[11px] text-[var(--text-muted)]">Set custom monthly quota regardless of standard plan defaults.</div>
      </div>

      <div class="flex items-center justify-end gap-2.5 pt-4 border-t border-[var(--border-subtle)]">
        <button
          type="button"
          onclick={() => (selectedTenantForQuota = null)}
          class="px-4 py-2 rounded-xl text-xs font-medium text-[var(--text-secondary)] hover:text-[var(--text-primary)]"
        >
          Cancel
        </button>
        <button
          type="button"
          onclick={handleSaveQuota}
          disabled={savingQuota}
          class="px-4 py-2 rounded-xl text-xs font-semibold bg-[var(--brand-primary)] text-white hover:opacity-90 disabled:opacity-50 cursor-pointer shadow-xs"
        >
          {savingQuota ? "Saving..." : "Save Override"}
        </button>
      </div>
    </div>
  {/if}
</Modal>

<!-- Modal 2: Emergency Project Control (Force Pause / Resume) -->
<Modal
  open={projectModalOpen}
  title="Emergency Project Status Control"
  oncancel={() => (projectModalOpen = false)}
>
  <div class="space-y-4">
    <div class="p-3.5 rounded-2xl bg-amber-500/10 border border-amber-500/20 text-amber-400 text-xs flex items-start gap-2">
      <AlertTriangle class="w-4 h-4 shrink-0 mt-0.5" />
      <div>Pausing a project rejects new ingestion events immediately (HTTP 403 / PROJECT_PAUSED). Resuming re-opens ingestion instantly.</div>
    </div>

    <div class="space-y-1.5">
      <label for="project-id-input" class="text-xs font-medium text-[var(--text-secondary)]">Target Project UUID</label>
      <input
        id="project-id-input"
        type="text"
        placeholder="e.g. 1b9d6bcd-bbfd-4b2d-9b5d-ab8dfbbd4bed"
        bind:value={targetProjectId}
        class="w-full px-3.5 py-2.5 rounded-xl text-xs font-mono bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-[var(--text-primary)] focus:outline-none focus:border-[var(--brand-primary)]"
      />
    </div>

    <div class="space-y-1.5">
      <label for="project-action-select" class="text-xs font-medium text-[var(--text-secondary)]">Target Status</label>
      <select
        id="project-action-select"
        bind:value={projectActionStatus}
        class="w-full px-3.5 py-2.5 rounded-xl text-xs bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-[var(--text-primary)] focus:outline-none focus:border-[var(--brand-primary)]"
      >
        <option value="paused">Force Pause (Emergency Halt)</option>
        <option value="active">Resume Active (Allow Ingestion)</option>
      </select>
    </div>

    <div class="space-y-1.5">
      <label for="project-action-reason" class="text-xs font-medium text-[var(--text-secondary)]">Audit Reason</label>
      <input
        id="project-action-reason"
        type="text"
        placeholder="e.g. Abusive DDoS event flooding detected"
        bind:value={projectActionReason}
        class="w-full px-3.5 py-2.5 rounded-xl text-xs bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-[var(--text-primary)] focus:outline-none focus:border-[var(--brand-primary)]"
      />
    </div>

    <div class="flex items-center justify-end gap-2.5 pt-4 border-t border-[var(--border-subtle)]">
      <button
        type="button"
        onclick={() => (projectModalOpen = false)}
        class="px-4 py-2 rounded-xl text-xs font-medium text-[var(--text-secondary)] hover:text-[var(--text-primary)]"
      >
        Cancel
      </button>
      <button
        type="button"
        onclick={handleExecuteProjectStatus}
        disabled={executingProjectAction || !targetProjectId.trim()}
        class="px-4 py-2 rounded-xl text-xs font-semibold {projectActionStatus === 'paused' ? 'bg-rose-500 hover:bg-rose-600' : 'bg-emerald-500 hover:bg-emerald-600'} text-white disabled:opacity-50 cursor-pointer shadow-xs"
      >
        {executingProjectAction ? "Executing..." : `Confirm ${projectActionStatus.toUpperCase()}`}
      </button>
    </div>
  </div>
</Modal>
