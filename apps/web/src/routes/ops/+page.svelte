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
    type DLQSummary,
    type PlatformStaffMember
  } from "$lib/api";
  import Modal from "$lib/components/ui/Modal.svelte";
  import TelemetrySection from "./components/TelemetrySection.svelte";
  import TenantsSection from "./components/TenantsSection.svelte";
  import FinancialsSection from "./components/FinancialsSection.svelte";
  import DLQSection from "./components/DLQSection.svelte";
  import StaffSection from "./components/StaffSection.svelte";
  import RolesSection from "./components/RolesSection.svelte";
  import BackupRetentionSection from "./BackupRetentionSection.svelte";
  import {
    rbacApi,
    type CustomRole,
    type GranularPermission
  } from "$lib/api";
  import {
    Server,
    Users,
    Building2,
    DollarSign,
    AlertOctagon,
    History,
    RefreshCw,
    PauseCircle,
    Shield,
    Database
  } from "lucide-svelte";

  type TabType = "telemetry" | "tenants" | "financials" | "dlq" | "audit" | "staff" | "roles" | "backup";
  let activeTab = $state<TabType>("telemetry");

  let staffRole = $derived((userStore.current as any)?.staffRole || "support");
  let isSuperadmin = $derived(staffRole === "superadmin");
  let canManageTech = $derived(staffRole === "superadmin" || staffRole === "ops");
  let canManageFinance = $derived(staffRole === "superadmin" || staffRole === "finance");

  // Telemetry & Overview State
  let loadingOverview = $state(true);
  let overview = $state<PlatformOverview | null>(null);

  // Tenants Governance State
  let loadingTenants = $state(false);
  let tenants = $state<TenantDetail[]>([]);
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
  let dlqNextCursor = $state<string | null>(null);
  let loadingMoreDLQ = $state(false);
  let replayingId = $state<number | null>(null);
  let replayingAll = $state(false);
  let purgingAll = $state(false);

  // Audit Logs State
  let loadingAudit = $state(false);
  let auditLogs = $state<AuditLogEntry[]>([]);

  // Staff Management State
  let loadingStaff = $state(false);
  let staffList = $state<PlatformStaffMember[]>([]);
  let grantModalOpen = $state(false);
  let newStaffEmail = $state("");
  let newStaffRole = $state("ops");
  let newStaffRoleId = $state<string | null>(null);
  let grantingStaff = $state(false);

  // Platform Custom Roles State
  let loadingRoles = $state(false);
  let platformRolesList = $state<CustomRole[]>([]);
  const opsAvailableResources = [
    { resource: "telemetry", label: "Cluster Telemetry", actions: ["read"] },
    { resource: "tenants", label: "Tenants & Organizations", actions: ["read", "update"] },
    { resource: "projects", label: "Projects Control", actions: ["read", "update"] },
    { resource: "dlq", label: "Dead-Letter Queue", actions: ["read", "replay", "purge"] },
    { resource: "financials", label: "Financials & Revenue", actions: ["read", "reconcile"] },
    { resource: "audit_logs", label: "Audit Logs", actions: ["read"] },
    { resource: "staff", label: "Platform Staff RBAC", actions: ["create", "read", "update", "delete"] },
  ];

  // Toast / notification feedback
  let feedbackMessage = $state<{ type: "success" | "error"; text: string } | null>(null);

  function setFeedback(type: "success" | "error", text: string) {
    feedbackMessage = { type, text };
    setTimeout(() => {
      feedbackMessage = null;
    }, 4000);
  }

  async function loadOverview() {
    loadingOverview = true;
    try {
      overview = await superadminApi.getOverview();
    } catch (e: any) {
      setFeedback("error", e.message || "Failed to load platform overview");
    } finally {
      loadingOverview = false;
    }
  }

  async function loadTenants() {
    loadingTenants = true;
    try {
      const res = await superadminApi.listTenants(100, 1);
      tenants = res.items || [];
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
      const res = await dlqApi.listDeadLetters(50);
      dlqItems = res.items || [];
      dlqSummary = res.summary || null;
      dlqNextCursor = res.pagination?.next_cursor ?? null;
    } catch (e: any) {
      setFeedback("error", e.message || "Failed to load DLQ records");
    } finally {
      loadingDLQ = false;
    }
  }

  async function loadMoreDLQ() {
    if (!dlqNextCursor || loadingMoreDLQ) return;
    loadingMoreDLQ = true;
    try {
      const res = await dlqApi.listDeadLetters(50, dlqNextCursor);
      dlqItems = [...dlqItems, ...(res.items || [])];
      dlqSummary = res.summary || dlqSummary;
      dlqNextCursor = res.pagination?.next_cursor ?? null;
    } catch (e: any) {
      setFeedback("error", e.message || "Failed to load more DLQ records");
    } finally {
      loadingMoreDLQ = false;
    }
  }

  async function loadAuditLogs() {
    loadingAudit = true;
    try {
      const res = await superadminApi.listAuditLogs(100, 1);
      auditLogs = res.items || [];
    } catch (e: any) {
      setFeedback("error", e.message || "Failed to load audit logs");
    } finally {
      loadingAudit = false;
    }
  }

  async function loadStaff() {
    loadingStaff = true;
    try {
      const res = await superadminApi.listStaff();
      staffList = res.staff || [];
    } catch (e: any) {
      setFeedback("error", e.message || "Failed to load platform staff");
    } finally {
      loadingStaff = false;
    }
  }

  async function loadRoles() {
    loadingRoles = true;
    try {
      const res = await rbacApi.listOpsRoles();
      platformRolesList = res.roles || [];
    } catch (e: any) {
      setFeedback("error", e.message || "Failed to load platform roles");
    } finally {
      loadingRoles = false;
    }
  }

  function handleTabChange(tab: TabType) {
    activeTab = tab;
    if (tab === "telemetry" && !overview) loadOverview();
    if (tab === "tenants") loadTenants();
    if (tab === "financials") loadFinancials();
    if (tab === "dlq") loadDLQ();
    if (tab === "audit") loadAuditLogs();
    if (tab === "staff") {
      loadStaff();
      loadRoles();
    }
    if (tab === "roles") loadRoles();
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
        reason: projectActionReason || "Administrative override by platform operator"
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

  async function handleSavePlatformRole(role: { id?: string; name: string; description?: string; permissions: GranularPermission[] }) {
    try {
      if (role.id) {
        await rbacApi.updateOpsRole(role.id, {
          description: role.description,
          permissions: role.permissions,
        });
        setFeedback("success", `Updated role ${role.name}.`);
      } else {
        await rbacApi.createOpsRole({
          name: role.name,
          description: role.description,
          permissions: role.permissions,
        });
        setFeedback("success", `Created role ${role.name}.`);
      }
      loadRoles();
    } catch (e: any) {
      setFeedback("error", e.message || "Failed to save platform role");
    }
  }

  async function handleDeletePlatformRole(roleId: string, name: string) {
    if (!confirm(`Delete custom platform role "${name}"?`)) return;
    try {
      await rbacApi.deleteOpsRole(roleId);
      setFeedback("success", `Deleted role ${name}.`);
      loadRoles();
    } catch (e: any) {
      setFeedback("error", e.message || "Failed to delete platform role");
    }
  }

  async function handleGrantStaff() {
    if (!newStaffEmail.trim()) return;
    grantingStaff = true;
    try {
      const res = await fetch("http://localhost:3001/api/ops/staff/grant", {
        method: "POST",
        credentials: "include",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          email: newStaffEmail.trim(),
          staffRole: newStaffRole,
          platformRoleId: newStaffRoleId,
        }),
      });
      if (!res.ok) {
        const err = await res.json().catch(() => ({}));
        throw new Error(err?.error?.message || "Failed to grant staff role");
      }
      setFeedback("success", `Granted ${newStaffRole} role to ${newStaffEmail}.`);
      grantModalOpen = false;
      newStaffEmail = "";
      newStaffRoleId = null;
      loadStaff();
    } catch (e: any) {
      setFeedback("error", e.message || "Failed to grant staff role");
    } finally {
      grantingStaff = false;
    }
  }

  async function handleRevokeStaff(userId: string, email: string) {
    if (!confirm(`Revoke platform staff access for ${email}?`)) return;
    try {
      await superadminApi.revokeStaff(userId);
      setFeedback("success", `Revoked staff access for ${email}.`);
      loadStaff();
    } catch (e: any) {
      setFeedback("error", e.message || "Failed to revoke staff access");
    }
  }

  // Phase 7: Impersonation & Emergency 2FA Handlers
  let reset2FAModalOpen = $state(false);
  let resetting2FA = $state(false);
  let targetTenantFor2FA = $state<TenantDetail | null>(null);
  let reset2FAReason = $state("");

  function openReset2FAModal(tenant: TenantDetail) {
    targetTenantFor2FA = tenant;
    reset2FAReason = "";
    reset2FAModalOpen = true;
  }

  async function handleExecuteReset2FA() {
    if (!targetTenantFor2FA?.owner_user_id) return;
    if (!reset2FAReason.trim()) {
      setFeedback("error", "Mandatory justification reason is required for 2FA emergency reset.");
      return;
    }
    resetting2FA = true;
    try {
      const res = await superadminApi.resetUser2FA(targetTenantFor2FA.owner_user_id, reset2FAReason.trim());
      setFeedback("success", res.message || "2FA successfully deactivated.");
      reset2FAModalOpen = false;
      targetTenantFor2FA = null;
      loadTenants();
    } catch (e: any) {
      setFeedback("error", e.message || "Failed to reset 2FA.");
    } finally {
      resetting2FA = false;
    }
  }

  async function handleImpersonateTenant(tenant: TenantDetail) {
    if (!tenant.owner_user_id) {
      setFeedback("error", "No owner user associated with this workspace.");
      return;
    }
    if (!confirm(`Enter impersonation mode for tenant owner "${tenant.owner_email || tenant.organization_name}"? All actions will be logged in the audit trail.`)) {
      return;
    }
    try {
      const res = await superadminApi.impersonateUser(tenant.owner_user_id);
      // Store impersonation metadata in sessionStorage for layout banner
      sessionStorage.setItem("kinetiq_impersonated_target", JSON.stringify(res.targetUser));
      sessionStorage.setItem("kinetiq_impersonated_by", JSON.stringify(res.actor));
      window.location.href = "/app";
    } catch (e: any) {
      setFeedback("error", e.message || "Failed to initiate impersonation.");
    }
  }

  onMount(() => {
    loadOverview();
  });
</script>

<div class="space-y-6">
  {#if feedbackMessage}
    <div
      class="p-4 rounded-2xl flex items-center justify-between text-xs font-mono shadow-lg transition-all {feedbackMessage.type === 'success' ? 'bg-emerald-500/15 border border-emerald-500/40 text-emerald-400' : 'bg-rose-500/15 border border-rose-500/40 text-rose-400'}"
    >
      <div class="flex items-center gap-2">
        <span class="font-bold">{feedbackMessage.type === 'success' ? '[SUCCESS]' : '[ERROR]'}</span>
        <span>{feedbackMessage.text}</span>
      </div>
      <button onclick={() => (feedbackMessage = null)} class="opacity-75 hover:opacity-100 cursor-pointer">✕</button>
    </div>
  {/if}

  <div class="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4 border-b border-zinc-800 pb-5">
    <div class="space-y-1">
      <h1 class="text-xl font-bold tracking-tight text-white font-mono">PLATFORM OPERATIONS CONTROL</h1>
      <p class="text-xs text-zinc-400 font-mono">Operator: <span class="text-emerald-400">{userStore.current?.email}</span> [{staffRole}]</p>
    </div>

    <div class="flex items-center gap-3">
      {#if canManageTech}
        <button
          onclick={() => {
            projectActionStatus = "paused";
            projectModalOpen = true;
          }}
          class="inline-flex items-center gap-2 px-3.5 py-2 rounded-xl text-xs font-mono font-bold bg-rose-500/15 hover:bg-rose-500/25 text-rose-400 border border-rose-500/30 transition-all cursor-pointer"
        >
          <PauseCircle class="w-4 h-4" />
          Emergency Project Halt
        </button>
      {/if}

      <button
        onclick={() => {
          if (activeTab === "telemetry") loadOverview();
          if (activeTab === "tenants") loadTenants();
          if (activeTab === "financials") loadFinancials();
          if (activeTab === "dlq") loadDLQ();
          if (activeTab === "audit") loadAuditLogs();
          if (activeTab === "staff") loadStaff();
        }}
        class="inline-flex items-center gap-2 px-3 py-2 rounded-xl text-xs font-mono bg-zinc-900 hover:bg-zinc-800 border border-zinc-800 text-zinc-300 hover:text-white transition-all cursor-pointer"
        title="Sync Metrics"
      >
        <RefreshCw class="w-3.5 h-3.5 {loadingOverview || loadingTenants || loadingFinancials || loadingDLQ || loadingAudit || loadingStaff ? 'animate-spin' : ''}" />
        Sync
      </button>
    </div>
  </div>

  <div class="flex items-center gap-1.5 p-1 rounded-2xl bg-zinc-950 border border-zinc-800 overflow-x-auto font-mono">
    <button
      onclick={() => handleTabChange("telemetry")}
      class="flex items-center gap-2 px-4 py-2 rounded-xl text-xs font-medium transition-all cursor-pointer whitespace-nowrap {activeTab === 'telemetry' ? 'bg-zinc-900 text-emerald-400 font-bold border border-zinc-700' : 'text-zinc-400 hover:text-zinc-200'}"
    >
      <Server class="w-3.5 h-3.5" />
      Cluster Telemetry
    </button>

    <button
      onclick={() => handleTabChange("tenants")}
      class="flex items-center gap-2 px-4 py-2 rounded-xl text-xs font-medium transition-all cursor-pointer whitespace-nowrap {activeTab === 'tenants' ? 'bg-zinc-900 text-blue-400 font-bold border border-zinc-700' : 'text-zinc-400 hover:text-zinc-200'}"
    >
      <Building2 class="w-3.5 h-3.5" />
      Workspaces & Quotas
    </button>

    <button
      onclick={() => handleTabChange("financials")}
      class="flex items-center gap-2 px-4 py-2 rounded-xl text-xs font-medium transition-all cursor-pointer whitespace-nowrap {activeTab === 'financials' ? 'bg-zinc-900 text-amber-400 font-bold border border-zinc-700' : 'text-zinc-400 hover:text-zinc-200'}"
    >
      <DollarSign class="w-3.5 h-3.5" />
      Financials & Revenue
    </button>

    <button
      onclick={() => handleTabChange("dlq")}
      class="flex items-center gap-2 px-4 py-2 rounded-xl text-xs font-medium transition-all cursor-pointer whitespace-nowrap {activeTab === 'dlq' ? 'bg-zinc-900 text-rose-400 font-bold border border-zinc-700' : 'text-zinc-400 hover:text-zinc-200'}"
    >
      <AlertOctagon class="w-3.5 h-3.5" />
      DLQ & Resilience
    </button>

    <button
      onclick={() => handleTabChange("audit")}
      class="flex items-center gap-2 px-4 py-2 rounded-xl text-xs font-medium transition-all cursor-pointer whitespace-nowrap {activeTab === 'audit' ? 'bg-zinc-900 text-purple-400 font-bold border border-zinc-700' : 'text-zinc-400 hover:text-zinc-200'}"
    >
      <History class="w-3.5 h-3.5" />
      Audit Trail
    </button>

    {#if isSuperadmin}
      <button
        onclick={() => handleTabChange("staff")}
        class="flex items-center gap-2 px-4 py-2 rounded-xl text-xs font-medium transition-all cursor-pointer whitespace-nowrap {activeTab === 'staff' ? 'bg-zinc-900 text-emerald-300 font-bold border border-zinc-700' : 'text-zinc-400 hover:text-zinc-200'}"
      >
        <Users class="w-3.5 h-3.5" />
        Ops Staff RBAC
      </button>

      <button
        onclick={() => handleTabChange("roles")}
        class="flex items-center gap-2 px-4 py-2 rounded-xl text-xs font-medium transition-all cursor-pointer whitespace-nowrap {activeTab === 'roles' ? 'bg-zinc-900 text-cyan-400 font-bold border border-zinc-700' : 'text-zinc-400 hover:text-zinc-200'}"
      >
        <Shield class="w-3.5 h-3.5" />
        Staff Custom Roles
      </button>
    {/if}

    {#if canManageTech}
      <button
        onclick={() => handleTabChange("backup")}
        class="flex items-center gap-2 px-4 py-2 rounded-xl text-xs font-medium transition-all cursor-pointer whitespace-nowrap {activeTab === 'backup' ? 'bg-zinc-900 text-teal-400 font-bold border border-zinc-700' : 'text-zinc-400 hover:text-zinc-200'}"
      >
        <Database class="w-3.5 h-3.5" />
        Backup &amp; Retention
      </button>
    {/if}
  </div>

  {#if activeTab === "telemetry"}
    <TelemetrySection {overview} loading={loadingOverview} />
  {/if}

  {#if activeTab === "tenants"}
    <TenantsSection
      {tenants}
      loading={loadingTenants}
      {isSuperadmin}
      onSelectForQuota={(t) => {
        selectedTenantForQuota = t;
        newQuotaInput = t.monthly_event_quota;
        newPlanInput = t.plan;
      }}
      onImpersonate={handleImpersonateTenant}
      onEmergencyReset2FA={openReset2FAModal}
    />
  {/if}

  {#if activeTab === "financials"}
    <FinancialsSection
      {financials}
      loading={loadingFinancials}
      {canManageFinance}
      {reconcilingTxId}
      onReconcile={handleReconcile}
    />
  {/if}

  {#if activeTab === "dlq"}
    <DLQSection
      {dlqItems}
      loading={loadingDLQ}
      {canManageTech}
      {replayingId}
      {replayingAll}
      {purgingAll}
      hasMore={dlqNextCursor !== null}
      loadingMore={loadingMoreDLQ}
      onLoadMore={loadMoreDLQ}
      onReplay={handleReplayDLQ}
      onReplayAll={handleReplayAllDLQ}
      onPurgeAll={handlePurgeAllDLQ}
    />
  {/if}

  {#if activeTab === "backup" && canManageTech}
    <BackupRetentionSection />
  {/if}

  {#if activeTab === "audit"}
    <div class="space-y-4 font-mono">
      <h2 class="text-sm font-bold text-white">Operations Audit Trail</h2>
      <div class="rounded-2xl border border-zinc-800 bg-zinc-950 overflow-hidden">
        <div class="overflow-x-auto">
          <table class="w-full text-left text-xs border-collapse">
            <thead>
              <tr class="border-b border-zinc-800 bg-zinc-900/60 text-zinc-400 text-[10px] uppercase">
                <th class="py-3 px-4">Action</th>
                <th class="py-3 px-4">Operator</th>
                <th class="py-3 px-4">Target</th>
                <th class="py-3 px-4">Details</th>
                <th class="py-3 px-4">Timestamp</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-zinc-800/60">
              {#if loadingAudit}
                <tr>
                  <td colspan="5" class="py-8 text-center text-zinc-500">Loading audit trail...</td>
                </tr>
              {:else if auditLogs.length === 0}
                <tr>
                  <td colspan="5" class="py-8 text-center text-zinc-500">No actions recorded.</td>
                </tr>
              {:else}
                {#each auditLogs as log}
                  <tr class="hover:bg-zinc-900/40 transition-colors">
                    <td class="py-3.5 px-4 font-bold text-white">{log.action}</td>
                    <td class="py-3.5 px-4 text-zinc-300">{log.actor_email || log.actor_id}</td>
                    <td class="py-3.5 px-4 text-zinc-400">{log.target_type} / {log.target_id}</td>
                    <td class="py-3.5 px-4 text-zinc-500 max-w-sm truncate">{JSON.stringify(log.details)}</td>
                    <td class="py-3.5 px-4 text-zinc-500 text-[11px]">{new Date(log.created_at).toLocaleString()}</td>
                  </tr>
                {/each}
              {/if}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  {/if}

  {#if activeTab === "staff" && isSuperadmin}
    <StaffSection
      {staffList}
      roles={platformRolesList}
      loading={loadingStaff}
      onOpenGrantModal={() => (grantModalOpen = true)}
      onRevokeStaff={handleRevokeStaff}
    />
  {/if}

  {#if activeTab === "roles" && isSuperadmin}
    <RolesSection
      roles={platformRolesList}
      loading={loadingRoles}
      {isSuperadmin}
      availableResources={opsAvailableResources}
      onSaveRole={handleSavePlatformRole}
      onDeleteRole={handleDeletePlatformRole}
    />
  {/if}
</div>

<!-- Modal: Add Staff Operator -->
<Modal
  open={grantModalOpen}
  title="Grant Platform Staff Access"
  oncancel={() => (grantModalOpen = false)}
>
  <div class="space-y-4 font-mono">
    <div class="p-3 rounded-xl bg-zinc-900 border border-zinc-800 text-zinc-400 text-xs">
      Target user must already have registered an account on Kinetiq. This action elevates their privileges to platform staff.
    </div>

    <div class="space-y-1.5">
      <label for="grant-email" class="text-xs text-zinc-400">User Email</label>
      <input
        id="grant-email"
        type="email"
        placeholder="operator@kinetiq.dev"
        bind:value={newStaffEmail}
        class="w-full px-3.5 py-2 rounded-xl text-xs bg-zinc-950 border border-zinc-800 text-white focus:outline-none focus:border-emerald-500"
      />
    </div>

    <div class="space-y-1.5">
      <label for="grant-role" class="text-xs text-zinc-400">Assigned Staff Role</label>
      <select
        id="grant-role"
        bind:value={newStaffRole}
        onchange={(e) => {
          const selected = platformRolesList.find((r) => r.name === (e.target as HTMLSelectElement).value);
          newStaffRoleId = selected && !selected.isSystem ? selected.id : null;
        }}
        class="w-full px-3.5 py-2 rounded-xl text-xs bg-zinc-950 border border-zinc-800 text-white focus:outline-none focus:border-emerald-500"
      >
        <optgroup label="System Roles">
          <option value="ops">ops (Telemetry, Cluster, DLQ)</option>
          <option value="finance">finance (Midtrans/Stripe Settlements)</option>
          <option value="support">support (Tenant Inspection Read-Only)</option>
          <option value="superadmin">superadmin (Full Root Platform Authority)</option>
        </optgroup>
        {#if platformRolesList.filter((r) => !r.isSystem).length > 0}
          <optgroup label="Custom Roles">
            {#each platformRolesList.filter((r) => !r.isSystem) as r}
              <option value={r.name}>{r.name} ({r.description || 'Custom Policy'})</option>
            {/each}
          </optgroup>
        {/if}
      </select>
    </div>

    <div class="flex items-center justify-end gap-2.5 pt-4 border-t border-zinc-800">
      <button
        type="button"
        onclick={() => (grantModalOpen = false)}
        class="px-4 py-2 rounded-xl text-xs text-zinc-400 hover:text-white"
      >
        Cancel
      </button>
      <button
        type="button"
        onclick={handleGrantStaff}
        disabled={grantingStaff || !newStaffEmail.trim()}
        class="px-4 py-2 rounded-xl text-xs font-bold bg-emerald-500 text-black hover:bg-emerald-400 disabled:opacity-50 cursor-pointer"
      >
        {grantingStaff ? "Granting..." : "Confirm Grant"}
      </button>
    </div>
  </div>
</Modal>

<!-- Modal: Override Tenant Quota -->
<Modal
  open={!!selectedTenantForQuota}
  title="Override Workspace Quota"
  oncancel={() => (selectedTenantForQuota = null)}
>
  {#if selectedTenantForQuota}
    <div class="space-y-4 font-mono">
      <div class="p-3 rounded-xl bg-zinc-900 border border-zinc-800 text-xs">
        <div class="font-bold text-white">{selectedTenantForQuota.organization_name}</div>
        <div class="text-zinc-500 text-[10px]">{selectedTenantForQuota.organization_id}</div>
      </div>

      <div class="space-y-1.5">
        <label for="quota-plan" class="text-xs text-zinc-400">Plan Tier</label>
        <select
          id="quota-plan"
          bind:value={newPlanInput}
          class="w-full px-3.5 py-2 rounded-xl text-xs bg-zinc-950 border border-zinc-800 text-white focus:outline-none focus:border-emerald-500"
        >
          <option value="starter">Starter</option>
          <option value="growth">Growth</option>
          <option value="enterprise">Enterprise</option>
        </select>
      </div>

      <div class="space-y-1.5">
        <label for="quota-events" class="text-xs text-zinc-400">Monthly Event Quota</label>
        <input
          id="quota-events"
          type="number"
          min="0"
          step="10000"
          bind:value={newQuotaInput}
          class="w-full px-3.5 py-2 rounded-xl text-xs bg-zinc-950 border border-zinc-800 text-white focus:outline-none focus:border-emerald-500"
        />
      </div>

      <div class="flex items-center justify-end gap-2.5 pt-4 border-t border-zinc-800">
        <button
          type="button"
          onclick={() => (selectedTenantForQuota = null)}
          class="px-4 py-2 rounded-xl text-xs text-zinc-400 hover:text-white"
        >
          Cancel
        </button>
        <button
          type="button"
          onclick={handleSaveQuota}
          disabled={savingQuota}
          class="px-4 py-2 rounded-xl text-xs font-bold bg-emerald-500 text-black hover:bg-emerald-400 disabled:opacity-50 cursor-pointer"
        >
          {savingQuota ? "Saving..." : "Save Override"}
        </button>
      </div>
    </div>
  {/if}
</Modal>

<!-- Modal: Emergency Project Halt -->
<Modal
  open={projectModalOpen}
  title="Emergency Project Status Control"
  oncancel={() => (projectModalOpen = false)}
>
  <div class="space-y-4 font-mono">
    <div class="p-3 rounded-xl bg-rose-500/10 border border-rose-500/20 text-rose-400 text-xs">
      Emergency halt drops all incoming events for this project instantly with HTTP 403.
    </div>

    <div class="space-y-1.5">
      <label for="halt-id" class="text-xs text-zinc-400">Project UUID</label>
      <input
        id="halt-id"
        type="text"
        placeholder="uuid..."
        bind:value={targetProjectId}
        class="w-full px-3.5 py-2 rounded-xl text-xs bg-zinc-950 border border-zinc-800 text-white focus:outline-none focus:border-rose-500"
      />
    </div>

    <div class="space-y-1.5">
      <label for="halt-status" class="text-xs text-zinc-400">Action</label>
      <select
        id="halt-status"
        bind:value={projectActionStatus}
        class="w-full px-3.5 py-2 rounded-xl text-xs bg-zinc-950 border border-zinc-800 text-white focus:outline-none focus:border-rose-500"
      >
        <option value="paused">Force Pause (Emergency Halt)</option>
        <option value="active">Resume Active (Allow Ingestion)</option>
      </select>
    </div>

    <div class="space-y-1.5">
      <label for="halt-reason" class="text-xs text-zinc-400">Audit Reason</label>
      <input
        id="halt-reason"
        type="text"
        placeholder="Reason for audit log..."
        bind:value={projectActionReason}
        class="w-full px-3.5 py-2 rounded-xl text-xs bg-zinc-950 border border-zinc-800 text-white focus:outline-none focus:border-rose-500"
      />
    </div>

    <div class="flex items-center justify-end gap-2.5 pt-4 border-t border-zinc-800">
      <button
        type="button"
        onclick={() => (projectModalOpen = false)}
        class="px-4 py-2 rounded-xl text-xs text-zinc-400 hover:text-white"
      >
        Cancel
      </button>
      <button
        type="button"
        onclick={handleExecuteProjectStatus}
        disabled={executingProjectAction || !targetProjectId.trim()}
        class="px-4 py-2 rounded-xl text-xs font-bold {projectActionStatus === 'paused' ? 'bg-rose-500 text-white hover:bg-rose-400' : 'bg-emerald-500 text-black hover:bg-emerald-400'} disabled:opacity-50 cursor-pointer"
      >
        {executingProjectAction ? "Executing..." : `Confirm ${projectActionStatus.toUpperCase()}`}
      </button>
    </div>
  </div>
</Modal>

<!-- Modal: Emergency 2FA Reset -->
<Modal
  open={reset2FAModalOpen}
  title="Emergency 2FA Account Recovery"
  oncancel={() => (reset2FAModalOpen = false)}
>
  <div class="space-y-4 font-mono">
    <div class="p-3 rounded-xl bg-amber-500/10 border border-amber-500/20 text-amber-400 text-xs leading-relaxed">
      ⚠️ <strong>Emergency Security Action:</strong> This will instantly deactivate 2-factor authentication and clear all security keys for <strong>{targetTenantFor2FA?.owner_email}</strong>. Mandatory reason is recorded in platform audit logs.
    </div>

    <div class="space-y-1.5">
      <label for="reset-2fa-reason" class="text-xs text-zinc-400">Mandatory Justification / Ticket ID</label>
      <input
        id="reset-2fa-reason"
        type="text"
        placeholder="e.g. Support ticket #1024 - User lost authenticator..."
        bind:value={reset2FAReason}
        class="w-full px-3.5 py-2 rounded-xl text-xs bg-zinc-950 border border-zinc-800 text-white focus:outline-none focus:border-rose-500"
      />
    </div>

    <div class="flex items-center justify-end gap-2.5 pt-4 border-t border-zinc-800">
      <button
        type="button"
        onclick={() => (reset2FAModalOpen = false)}
        class="px-4 py-2 rounded-xl text-xs text-zinc-400 hover:text-white"
      >
        Cancel
      </button>
      <button
        type="button"
        onclick={handleExecuteReset2FA}
        disabled={resetting2FA || !reset2FAReason.trim()}
        class="px-4 py-2 rounded-xl text-xs font-bold bg-rose-500 hover:bg-rose-400 text-white disabled:opacity-50 cursor-pointer"
      >
        {resetting2FA ? "Resetting..." : "Confirm Emergency Reset"}
      </button>
    </div>
  </div>
</Modal>
