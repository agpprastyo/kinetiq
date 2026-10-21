<script lang="ts">
  import { onMount } from "svelte";
  import { page } from "$app/state";
  import {
    workspaceApi,
    type WorkspaceInfo,
    type WorkspaceMember,
    type WorkspaceInvitation,
    type OutboxEmailItem,
    type PlatformAdminUser,
  } from "$lib/auth-client";
  import {
    api,
    billingApi,
    dlqApi,
    rbacApi,
    toSafeUserMessage,
    type Project,
    type PaymentTransaction,
    type DeadLetterItem,
    type DLQSummary,
    type CustomRole,
    type GranularPermission
  } from "$lib/api";
  import { getUserAvatar, userStore } from "$lib/user.svelte";
  import { copyToClipboard } from "$lib/utils";
  import Card from "$lib/components/ui/Card.svelte";
  import Button from "$lib/components/ui/Button.svelte";
  import Badge from "$lib/components/ui/Badge.svelte";
  import WorkspaceRolesSection from "./WorkspaceRolesSection.svelte";
  import {
    Building2,
    Users,
    UserPlus,
    CreditCard,
    ShieldCheck,
    Shield,
    Mail,
    Copy,
    Check,
    Trash2,
    AlertTriangle,
    FolderKanban,
    Globe,
    Sparkles,
    Save,
    ExternalLink,
    RefreshCw,
    Activity,
    Code,
    DatabaseZap
  } from "lucide-svelte";

  type SectionType = "team" | "roles" | "general" | "admin" | "dlq";
  let activeSection = $state<SectionType>("team");

  let workspace = $state<WorkspaceInfo | null>(null);
  let members = $state<WorkspaceMember[]>([]);
  let invitations = $state<WorkspaceInvitation[]>([]);
  let outbox = $state<OutboxEmailItem[]>([]);
  let projects = $state<Project[]>([]);
  let adminUsers = $state<PlatformAdminUser[]>([]);

  // DLQ Backoffice State
  let dlqItems = $state<DeadLetterItem[]>([]);
  let dlqSummary = $state<DLQSummary>({ total_items: 0, pending_items: 0, replayed_items: 0 });
  let dlqLoading = $state(false);
  let dlqActionLoading = $state<number | "all" | "purge-all" | null>(null);
  let inspectItem = $state<DeadLetterItem | null>(null);

  let loading = $state(true);
  let error = $state<string | null>(null);
  let feedback = $state<{ type: "success" | "error"; text: string } | null>(null);

  // Invite form states
  let inviteEmail = $state("");
  let inviteScope = $state<"workspace" | "project">("workspace");
  let inviteProjectId = $state("");
  let inviteRole = $state<"owner" | "admin" | "viewer">("viewer");
  let sendingInvite = $state(false);
  let copiedInviteId = $state<string | null>(null);

  // General & Billing form states
  let wsName = $state("");
  let wsSlug = $state("");
  let wsPlan = $state<"starter" | "growth" | "enterprise">("starter");
  let wsBillingProvider = $state<"midtrans" | "stripe">("midtrans");
  let savingWorkspace = $state(false);
  let checkingOut = $state(false);
  let transactions = $state<PaymentTransaction[]>([]);

  // Workspace Custom Roles State
  let customRoles = $state<CustomRole[]>([]);
  let loadingRoles = $state(false);
  let isOwner = $derived((userStore.current as any)?.role === "owner");
  const wsAvailableResources = [
    { resource: "analytics", label: "Analytics & Funnels", actions: ["read", "export"] },
    { resource: "projects", label: "Projects & Streams", actions: ["create", "read", "update", "delete"] },
    { resource: "api_keys", label: "Project API Keys", actions: ["create", "read", "update", "delete"] },
    { resource: "webhooks", label: "Webhooks Dispatch", actions: ["create", "read", "update", "delete"] },
    { resource: "alerts", label: "Notification Rules", actions: ["create", "read", "update", "delete"] },
    { resource: "members", label: "Team Members", actions: ["create", "read", "update", "delete"] },
    { resource: "billing", label: "Billing & Plans", actions: ["read", "update"] },
  ];

  async function loadRoles() {
    loadingRoles = true;
    try {
      const res = await rbacApi.listWorkspaceRoles();
      customRoles = res.roles || [];
    } catch {
      // ignore
    } finally {
      loadingRoles = false;
    }
  }

  async function handleSaveWorkspaceRole(role: { id?: string; name: string; description?: string; permissions: GranularPermission[] }) {
    try {
      if (role.id) {
        await rbacApi.updateWorkspaceRole(role.id, {
          description: role.description,
          permissions: role.permissions,
        });
        feedback = { type: "success", text: `Updated role ${role.name}.` };
      } else {
        await rbacApi.createWorkspaceRole({
          name: role.name,
          description: role.description,
          permissions: role.permissions,
        });
        feedback = { type: "success", text: `Created custom role ${role.name}.` };
      }
      loadRoles();
    } catch (err: any) {
      feedback = { type: "error", text: err.message || "Failed to save role" };
    }
  }

  async function handleDeleteWorkspaceRole(roleId: string, name: string) {
    if (!confirm(`Delete custom workspace role "${name}"?`)) return;
    try {
      await rbacApi.deleteWorkspaceRole(roleId);
      feedback = { type: "success", text: `Deleted custom role ${name}.` };
      loadRoles();
    } catch (err: any) {
      feedback = { type: "error", text: err.message || "Failed to delete role" };
    }
  }

  async function loadAll() {
    loading = true;
    error = null;
    try {
      const [overview, projList, usersRes, txList] = await Promise.all([
        workspaceApi.getOverview(),
        api.getProjects().catch(() => []),
        workspaceApi.listAdminUsers().catch(() => ({ users: [] })),
        billingApi.listTransactions().catch(() => []),
      ]);

      workspace = overview.workspace;
      members = overview.members || [];
      invitations = overview.invitations || [];
      outbox = overview.outbox || [];
      projects = projList || [];
      adminUsers = usersRes.users || [];
      transactions = txList || [];

      wsName = workspace.name;
      wsSlug = workspace.slug;
      wsPlan = workspace.plan;
      wsBillingProvider = workspace.billingProvider;

      if (projects.length > 0 && !inviteProjectId) {
        inviteProjectId = projects[0].id;
      }

      // Check if URL has ?accept_invite=<id>
      const acceptId = page.url.searchParams.get("accept_invite") || page.url.searchParams.get("invite");
      if (acceptId) {
        const pending = invitations.find((i) => i.id === acceptId && i.status === "pending");
        if (pending) {
          await handleAcceptInvite(acceptId);
        }
      }
    } catch (err: any) {
      error = toSafeUserMessage(err, "Unable to load workspace settings.");
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    loadAll();
  });

  async function handleCreateInvite(e: SubmitEvent) {
    e.preventDefault();
    feedback = null;
    if (!inviteEmail.trim()) {
      feedback = { type: "error", text: "Please enter an email address to invite." };
      return;
    }
    if (inviteScope === "project" && !inviteProjectId) {
      feedback = { type: "error", text: "Please select a project for this project-scoped invitation." };
      return;
    }

    sendingInvite = true;
    try {
      await workspaceApi.createInvitation({
        email: inviteEmail.trim(),
        role: inviteRole,
        scopeType: inviteScope,
        projectId: inviteScope === "project" ? inviteProjectId : null,
      });
      inviteEmail = "";
      await loadAll();
      feedback = {
        type: "success",
        text: `Invitation created (${inviteScope === "project" ? "Project Scope" : "Workspace Scope"} · ${inviteRole.toUpperCase()}). You can copy the invite link or activate it below.`
      };
    } catch (err: any) {
      feedback = {
        type: "error",
        text: toSafeUserMessage(err, "Unable to create invitation.")
      };
    } finally {
      sendingInvite = false;
    }
  }

  async function handleAcceptInvite(inviteId: string) {
    feedback = null;
    try {
      await workspaceApi.acceptInvitation(inviteId);
      await loadAll();
      feedback = { type: "success", text: "Invitation accepted and member added to active RBAC registry." };
    } catch (err: any) {
      feedback = { type: "error", text: toSafeUserMessage(err, "Unable to accept invitation.") };
    }
  }

  async function handleRevokeInvite(inviteId: string) {
    feedback = null;
    try {
      await workspaceApi.revokeInvitation(inviteId);
      invitations = invitations.filter((i) => i.id !== inviteId);
      feedback = { type: "success", text: "Invitation revoked." };
    } catch (err: any) {
      feedback = { type: "error", text: toSafeUserMessage(err, "Unable to revoke invitation.") };
    }
  }

  async function handleCopyInviteUrl(inv: WorkspaceInvitation) {
    const ok = await copyToClipboard(inv.inviteUrl);
    if (ok) {
      copiedInviteId = inv.id;
      setTimeout(() => (copiedInviteId = null), 2000);
    }
  }

  async function handleChangeMemberRole(memberId: string, newRole: "owner" | "admin" | "viewer") {
    feedback = null;
    try {
      await workspaceApi.updateMemberRole(memberId, newRole);
      members = members.map((m) => (m.id === memberId ? { ...m, role: newRole } : m));
      feedback = { type: "success", text: "Team member role updated." };
    } catch (err: any) {
      feedback = { type: "error", text: toSafeUserMessage(err, "Unable to update member role.") };
    }
  }

  async function handleRemoveMember(memberId: string) {
    feedback = null;
    try {
      await workspaceApi.removeMember(memberId);
      members = members.filter((m) => m.id !== memberId);
      feedback = { type: "success", text: "Team member removed." };
    } catch (err: any) {
      feedback = { type: "error", text: toSafeUserMessage(err, "Unable to remove team member.") };
    }
  }

  async function handleSaveWorkspace(e: SubmitEvent) {
    e.preventDefault();
    feedback = null;
    if (!wsName.trim()) {
      feedback = { type: "error", text: "Workspace name cannot be empty." };
      return;
    }

    savingWorkspace = true;
    try {
      await workspaceApi.updateWorkspace({
        name: wsName.trim(),
        slug: wsSlug.trim(),
        plan: wsPlan,
        billingProvider: wsBillingProvider,
      });
      await loadAll();
      feedback = { type: "success", text: "Workspace organization, plan, and billing provider saved." };
    } catch (err: any) {
      feedback = { type: "error", text: toSafeUserMessage(err, "Unable to update workspace settings.") };
    } finally {
      savingWorkspace = false;
    }
  }

  async function handleInitiateCheckout(plan: "growth" | "enterprise") {
    checkingOut = true;
    feedback = null;
    try {
      const res = await billingApi.createCheckout({
        plan,
        provider: wsBillingProvider,
      });
      if (res.payment_url) {
        window.open(res.payment_url, "_blank");
        feedback = {
          type: "success",
          text: `Checkout session created (${res.order_id}). Payment link opened in a new tab.`
        };
        await loadAll();
      }
    } catch (err: any) {
      feedback = {
        type: "error",
        text: toSafeUserMessage(err, "Failed to initiate payment checkout session.")
      };
    } finally {
      checkingOut = false;
    }
  }

  async function handleToggleUserBan(u: PlatformAdminUser) {
    feedback = null;
    try {
      await workspaceApi.updateAdminUser(u.id, { banned: !u.banned });
      await loadAll();
      feedback = {
        type: "success",
        text: `User ${u.email} ${!u.banned ? "suspended" : "reactivated"}.`
      };
    } catch (err: any) {
      feedback = { type: "error", text: toSafeUserMessage(err, "Unable to update user status.") };
    }
  }

  async function handleToggleUserVerified(u: PlatformAdminUser) {
    feedback = null;
    try {
      await workspaceApi.updateAdminUser(u.id, { emailVerified: !u.emailVerified });
      await loadAll();
      feedback = { type: "success", text: `Updated email verification status for ${u.email}.` };
    } catch (err: any) {
      feedback = { type: "error", text: toSafeUserMessage(err, "Unable to update verification status.") };
    }
  }

  async function fetchDLQ() {
    dlqLoading = true;
    try {
      const res = await dlqApi.listDeadLetters(100, 0);
      dlqItems = res.items || [];
      dlqSummary = res.summary || { total_items: 0, pending_items: 0, replayed_items: 0 };
    } catch (err: any) {
      feedback = { type: "error", text: toSafeUserMessage(err, "Failed to load Dead-Letter Queue items.") };
    } finally {
      dlqLoading = false;
    }
  }

  async function runDLQAction(
    loadingKey: number | "all" | "purge-all",
    action: () => Promise<string>,
    confirmMsg?: string
  ) {
    if (confirmMsg && !confirm(confirmMsg)) return;
    dlqActionLoading = loadingKey;
    feedback = null;
    try {
      const msg = await action();
      await fetchDLQ();
      feedback = { type: "success", text: msg };
    } catch (err: any) {
      feedback = { type: "error", text: toSafeUserMessage(err, "Action failed.") };
    } finally {
      dlqActionLoading = null;
    }
  }

  const handleReplayDLQ = (id: number) =>
    runDLQAction(id, async () => {
      await dlqApi.replayDeadLetter(id);
      return `Dead-letter message #${id} re-enqueued to stream.`;
    });

  const handleReplayAllDLQ = () =>
    runDLQAction(
      "all",
      async () => {
        const res = await dlqApi.replayAllDeadLetters();
        return `Successfully reenqueued ${res.count} dead-letter messages to stream.`;
      },
      "Replay all pending dead-letter messages to ingestion stream?"
    );

  const handlePurgeDLQ = (id: number) =>
    runDLQAction(
      id,
      async () => {
        await dlqApi.purgeDeadLetter(id);
        return `Dead-letter record #${id} purged permanently.`;
      },
      `Permanently purge dead-letter record #${id}?`
    );

  const handlePurgeAllDLQ = () =>
    runDLQAction(
      "purge-all",
      async () => {
        await dlqApi.purgeAllDeadLetters();
        return "All dead-letter items have been purged.";
      },
      "Permanently purge ALL dead-letter queue records? This action cannot be undone."
    );

  const quotaPct = $derived.by(() => {
    if (!workspace || !workspace.monthlyEventQuota) return 0;
    return Math.min(100, (workspace.usedEventsThisMonth / workspace.monthlyEventQuota) * 100);
  });
</script>

<svelte:head>
  <title>Workspace Settings — Tilik</title>
</svelte:head>

<div class="space-y-6 w-full">
  <!-- Header & Sub-Navigation Pills -->
  <div class="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4">
    <div>
      <div class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-[var(--brand-soft)] text-[var(--brand-primary)] text-[11px] font-semibold mb-2">
        <Building2 class="w-3.5 h-3.5" />
        Global Workspace Scope
      </div>
      <h1 class="text-2xl sm:text-3xl font-extrabold tracking-tight text-[var(--text-primary)]">
        Workspace Settings & Team RBAC
      </h1>
      <p class="text-xs sm:text-sm text-[var(--text-secondary)] mt-0.5">
        Manage organization identity, invite team members to your Workspace or specific Projects, and configure billing & quotas.
      </p>
    </div>

    <!-- Section Switcher Pill -->
    <div class="inline-flex items-center gap-1 bg-[var(--bg-surface)] p-1.5 rounded-full border border-[var(--border-subtle)] shadow-[var(--shadow-pill)] self-start">
      <button
        type="button"
        onclick={() => (activeSection = "team")}
        class="px-4 py-1.5 rounded-full text-xs font-semibold transition-all cursor-pointer flex items-center gap-1.5 {activeSection === 'team' ? 'bg-[var(--brand-primary)] text-white' : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)]'}"
      >
        <Users class="w-3.5 h-3.5" />
        Team & Invites ({members.length})
      </button>

      <button
        type="button"
        onclick={() => {
          activeSection = "roles";
          loadRoles();
        }}
        class="px-4 py-1.5 rounded-full text-xs font-semibold transition-all cursor-pointer flex items-center gap-1.5 {activeSection === 'roles' ? 'bg-[var(--brand-primary)] text-white' : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)]'}"
      >
        <Shield class="w-3.5 h-3.5" />
        Custom Roles ({customRoles.length})
      </button>

      <button
        type="button"
        onclick={() => (activeSection = "general")}
        class="px-4 py-1.5 rounded-full text-xs font-semibold transition-all cursor-pointer flex items-center gap-1.5 {activeSection === 'general' ? 'bg-[var(--brand-primary)] text-white' : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)]'}"
      >
        <CreditCard class="w-3.5 h-3.5" />
        Organization & Billing
      </button>

      <button
        type="button"
        onclick={() => (activeSection = "admin")}
        class="px-4 py-1.5 rounded-full text-xs font-semibold transition-all cursor-pointer flex items-center gap-1.5 {activeSection === 'admin' ? 'bg-[var(--brand-primary)] text-white' : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)]'}"
      >
        <ShieldCheck class="w-3.5 h-3.5" />
        Admin & Outbox
      </button>

      <button
        type="button"
        onclick={() => {
          activeSection = "dlq";
          fetchDLQ();
        }}
        class="px-4 py-1.5 rounded-full text-xs font-semibold transition-all cursor-pointer flex items-center gap-1.5 {activeSection === 'dlq' ? 'bg-[var(--brand-primary)] text-white' : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)]'}"
      >
        <DatabaseZap class="w-3.5 h-3.5" />
        Resilience & DLQ
        {#if dlqSummary.pending_items > 0}
          <span class="ml-1 px-1.5 py-0.2 rounded-full text-[10px] bg-rose-500 text-white font-bold">{dlqSummary.pending_items}</span>
        {/if}
      </button>
    </div>
  </div>

  {#if feedback}
    <div
      class="p-4 rounded-2xl text-xs font-medium flex items-center justify-between gap-3 {feedback.type === 'success' ? 'bg-[var(--brand-soft)] text-[var(--brand-primary)] border border-emerald-500/20' : 'bg-rose-500/10 text-rose-600 dark:text-rose-400 border border-rose-500/25'}"
    >
      <div class="flex items-center gap-2">
        {#if feedback.type === "success"}
          <Check class="w-4 h-4 shrink-0" />
        {:else}
          <AlertTriangle class="w-4 h-4 shrink-0" />
        {/if}
        <span>{feedback.text}</span>
      </div>
      <button type="button" onclick={() => (feedback = null)} class="text-xs opacity-70 hover:opacity-100 cursor-pointer">
        Dismiss
      </button>
    </div>
  {/if}

  {#if loading}
    <div class="p-16 text-center text-xs font-mono text-[var(--text-muted)]">
      LOADING WORKSPACE GOVERNANCE...
    </div>
  {:else if error}
    <div class="p-6 rounded-2xl border border-rose-500/25 bg-rose-500/10 text-rose-600 text-sm flex items-center justify-between">
      <span>{error}</span>
      <Button variant="secondary" size="sm" onclick={loadAll}>Retry</Button>
    </div>
  {:else if workspace}
    <!-- Balanced 12-Column Bento Split -->
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
      <!-- LEFT COLUMN (8 cols) -->
      <div class="lg:col-span-8 space-y-6">
        {#if activeSection === "team"}
          <!-- 1. INVITE MEMBER FORM (Supports Workspace OR Project Scope + Role Selection) -->
          <Card class="space-y-5">
            <div class="pb-4 border-b border-[var(--border-subtle)]">
              <h2 class="text-base font-bold text-[var(--text-primary)] flex items-center gap-2">
                <UserPlus class="w-4 h-4 text-[var(--brand-primary)]" />
                Invite Team Member (Workspace or Project Scope)
              </h2>
              <p class="text-xs text-[var(--text-secondary)] mt-0.5">
                Grant access to your entire Workspace (all projects) or restrict a collaborator to a single specific Project with granular RBAC roles.
              </p>
            </div>

            <form onsubmit={handleCreateInvite} class="space-y-4">
              <div class="grid grid-cols-1 md:grid-cols-12 gap-4">
                <!-- Email -->
                <div class="md:col-span-5 space-y-1.5">
                  <label for="invEmail" class="text-xs font-semibold text-[var(--text-secondary)]">
                    Collaborator Email
                  </label>
                  <input
                    id="invEmail"
                    type="email"
                    bind:value={inviteEmail}
                    placeholder="teammate@company.id"
                    class="w-full px-4 py-2.5 rounded-2xl bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)] text-xs text-[var(--text-primary)] focus:outline-none focus:border-[var(--brand-primary)]"
                    required
                  />
                </div>

                <!-- Target Scope (Workspace vs Project) -->
                <div class="md:col-span-4 space-y-1.5">
                  <label for="invScope" class="text-xs font-semibold text-[var(--text-secondary)]">
                    Access Scope
                  </label>
                  <select
                    id="invScope"
                    bind:value={inviteScope}
                    class="w-full px-3.5 py-2.5 rounded-2xl bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)] text-xs font-medium text-[var(--text-primary)] focus:outline-none focus:border-[var(--brand-primary)]"
                  >
                    <option value="workspace">Entire Workspace (All Projects)</option>
                    <option value="project">Specific Project Only</option>
                  </select>
                </div>

                <!-- Role -->
                <div class="md:col-span-3 space-y-1.5">
                  <label for="invRole" class="text-xs font-semibold text-[var(--text-secondary)]">
                    Role Permission
                  </label>
                  <select
                    id="invRole"
                    bind:value={inviteRole}
                    class="w-full px-3.5 py-2.5 rounded-2xl bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)] text-xs font-semibold text-[var(--text-primary)] focus:outline-none focus:border-[var(--brand-primary)]"
                  >
                    <option value="owner">Owner (Full)</option>
                    <option value="admin">Admin (Manage)</option>
                    <option value="viewer">Viewer (Read-Only)</option>
                  </select>
                </div>
              </div>

              {#if inviteScope === "project"}
                <div class="p-4 rounded-2xl bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)] space-y-2">
                  <label for="invProjSelect" class="text-xs font-semibold text-[var(--text-secondary)] flex items-center gap-1.5">
                    <FolderKanban class="w-3.5 h-3.5 text-[var(--brand-primary)]" />
                    Select Target Project
                  </label>
                  {#if projects.length === 0}
                    <p class="text-xs text-rose-600">
                      You don't have any projects yet. Create a project first or invite to the Entire Workspace.
                    </p>
                  {:else}
                    <select
                      id="invProjSelect"
                      bind:value={inviteProjectId}
                      class="w-full px-4 py-2.5 rounded-2xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-xs font-semibold text-[var(--text-primary)] focus:outline-none focus:border-[var(--brand-primary)]"
                    >
                      {#each projects as p}
                        <option value={p.id}>{p.name} ({p.id.slice(0, 8)}...)</option>
                      {/each}
                    </select>
                  {/if}
                </div>
              {/if}

              <div class="flex items-center justify-between pt-1">
                <span class="text-[11px] text-[var(--text-muted)]">
                  Invitations are valid for 7 days and generate a shareable invite link.
                </span>
                <Button type="submit" variant="primary" size="md" loading={sendingInvite}>
                  <UserPlus class="w-4 h-4" />
                  Send Invitation
                </Button>
              </div>
            </form>
          </Card>

          <!-- 2. ACTIVE MEMBERS TABLE -->
          <Card class="space-y-4">
            <div class="pb-3 border-b border-[var(--border-subtle)] flex items-center justify-between">
              <div>
                <h2 class="text-base font-bold text-[var(--text-primary)]">
                  Active Workspace & Project Members
                </h2>
                <p class="text-xs text-[var(--text-secondary)] mt-0.5">
                  Manage roles across global workspace members and project-specific collaborators.
                </p>
              </div>
              <Badge variant="emerald">{members.length} Active</Badge>
            </div>

            <div class="overflow-x-auto">
              <table class="w-full text-left text-xs">
                <thead class="border-b border-[var(--border-subtle)] text-[11px] font-semibold uppercase tracking-wider text-[var(--text-muted)]">
                  <tr>
                    <th class="pb-3 pr-4">Member</th>
                    <th class="pb-3 px-3">Access Scope</th>
                    <th class="pb-3 px-3">Role</th>
                    <th class="pb-3 px-3">Joined</th>
                    <th class="pb-3 pl-3 text-right">Action</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-[var(--border-subtle)]">
                  {#each members as m (m.id)}
                    <tr class="hover:bg-[var(--bg-surface-muted)]/50 transition-colors">
                      <td class="py-3.5 pr-4">
                        <div class="flex items-center gap-2.5">
                          <img
                            src={getUserAvatar({ image: m.image })}
                            alt={m.name}
                            class="w-8 h-8 rounded-full object-cover border border-[var(--border-subtle)]"
                          />
                          <div>
                            <div class="font-bold text-[var(--text-primary)]">{m.name}</div>
                            <div class="text-[11px] font-mono text-[var(--text-muted)]">{m.email}</div>
                          </div>
                        </div>
                      </td>
                      <td class="py-3.5 px-3">
                        {#if m.scopeType === "project"}
                          <Badge variant="amber">
                            Project: {m.projectName || "Scoped"}
                          </Badge>
                        {:else}
                          <Badge variant="emerald">Entire Workspace</Badge>
                        {/if}
                      </td>
                      <td class="py-3.5 px-3">
                        <select
                          value={m.role === "member" ? "viewer" : m.role}
                          onchange={(e) =>
                            handleChangeMemberRole(
                              m.id,
                              (e.currentTarget as HTMLSelectElement).value as any
                            )}
                          class="px-3 py-1 rounded-full bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)] text-xs font-semibold text-[var(--text-primary)] focus:outline-none focus:border-[var(--brand-primary)]"
                        >
                          <option value="owner">Owner</option>
                          <option value="admin">Admin</option>
                          <option value="viewer">Viewer</option>
                        </select>
                      </td>
                      <td class="py-3.5 px-3 font-mono text-[11px] text-[var(--text-muted)]">
                        {new Date(m.createdAt).toLocaleDateString()}
                      </td>
                      <td class="py-3.5 pl-3 text-right">
                        {#if members.length > 1}
                          <button
                            type="button"
                            onclick={() => handleRemoveMember(m.id)}
                            class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-[11px] font-semibold text-rose-600 hover:bg-rose-500/10 cursor-pointer"
                          >
                            <Trash2 class="w-3 h-3" />
                            Remove
                          </button>
                        {:else}
                          <span class="text-[11px] text-[var(--text-muted)] font-mono">Primary Owner</span>
                        {/if}
                      </td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          </Card>

          <!-- 3. PENDING INVITATIONS TABLE -->
          <Card class="space-y-4">
            <div class="pb-3 border-b border-[var(--border-subtle)] flex items-center justify-between">
              <div>
                <h2 class="text-base font-bold text-[var(--text-primary)]">
                  Invitations Registry
                </h2>
                <p class="text-xs text-[var(--text-secondary)] mt-0.5">
                  Share the invitation link with your teammate or click "Accept Now" to test role provisioning locally.
                </p>
              </div>
              <Badge variant="neutral">{invitations.length} total</Badge>
            </div>

            {#if invitations.length === 0}
              <div class="py-8 text-center text-xs text-[var(--text-muted)]">
                No invitations sent yet. Use the form above to invite a collaborator to your Workspace or a specific Project.
              </div>
            {:else}
              <div class="overflow-x-auto">
                <table class="w-full text-left text-xs">
                  <thead class="border-b border-[var(--border-subtle)] text-[11px] font-semibold uppercase tracking-wider text-[var(--text-muted)]">
                    <tr>
                      <th class="pb-3 pr-4">Invited Email</th>
                      <th class="pb-3 px-3">Scope</th>
                      <th class="pb-3 px-3">Role</th>
                      <th class="pb-3 px-3">Status</th>
                      <th class="pb-3 pl-3 text-right">Actions</th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-[var(--border-subtle)]">
                    {#each invitations as inv (inv.id)}
                      <tr class="hover:bg-[var(--bg-surface-muted)]/50 transition-colors">
                        <td class="py-3.5 pr-4 font-mono font-semibold text-[var(--text-primary)]">
                          {inv.email}
                        </td>
                        <td class="py-3.5 px-3">
                          {#if inv.scopeType === "project"}
                            <Badge variant="amber">
                              Project: {inv.projectName || "Specific"}
                            </Badge>
                          {:else}
                            <Badge variant="emerald">Workspace</Badge>
                          {/if}
                        </td>
                        <td class="py-3.5 px-3 uppercase font-mono text-[11px] font-bold text-[var(--text-secondary)]">
                          {inv.role}
                        </td>
                        <td class="py-3.5 px-3">
                          <Badge variant={inv.status === "accepted" ? "emerald" : "neutral"}>
                            {inv.status}
                          </Badge>
                        </td>
                        <td class="py-3.5 pl-3 text-right">
                          <div class="inline-flex items-center gap-1.5">
                            <button
                              type="button"
                              onclick={() => handleCopyInviteUrl(inv)}
                              class="px-2.5 py-1 rounded-full bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)] text-[11px] font-semibold text-[var(--text-primary)] hover:border-[var(--brand-primary)] cursor-pointer inline-flex items-center gap-1"
                            >
                              {#if copiedInviteId === inv.id}
                                <Check class="w-3 h-3 text-[var(--brand-primary)]" />
                                Copied
                              {:else}
                                <Copy class="w-3 h-3" />
                                Copy Link
                              {/if}
                            </button>

                            {#if inv.status === "pending"}
                              <button
                                type="button"
                                onclick={() => handleAcceptInvite(inv.id)}
                                class="px-2.5 py-1 rounded-full bg-[var(--brand-soft)] text-[var(--brand-primary)] text-[11px] font-bold hover:opacity-90 cursor-pointer"
                              >
                                Accept Now
                              </button>
                            {/if}

                            <button
                              type="button"
                              onclick={() => handleRevokeInvite(inv.id)}
                              class="p-1.5 rounded-full text-rose-600 hover:bg-rose-500/10 cursor-pointer"
                              title="Revoke Invitation"
                            >
                              <Trash2 class="w-3.5 h-3.5" />
                            </button>
                          </div>
                        </td>
                      </tr>
                    {/each}
                  </tbody>
                </table>
              </div>
            {/if}
          </Card>
        {:else if activeSection === "roles"}
          <!-- WORKSPACE CUSTOM ROLES & PERMISSION MATRIX -->
          <WorkspaceRolesSection
            roles={customRoles}
            loading={loadingRoles}
            {isOwner}
            availableResources={wsAvailableResources}
            onSaveRole={handleSaveWorkspaceRole}
            onDeleteRole={handleDeleteWorkspaceRole}
          />
        {:else if activeSection === "general"}
          <!-- WORKSPACE GENERAL & POLYMORPHIC BILLING SETTINGS -->
          <Card>
            <form onsubmit={handleSaveWorkspace} class="space-y-6">
              <div class="pb-4 border-b border-[var(--border-subtle)]">
                <h2 class="text-base font-bold text-[var(--text-primary)]">
                  Organization Profile & Billing Plan
                </h2>
                <p class="text-xs text-[var(--text-secondary)] mt-0.5">
                  Configure your global Workspace name, URL slug, subscription tier, and payment gateway adapter (Midtrans Indonesia vs Stripe Global).
                </p>
              </div>

              <div class="grid grid-cols-1 sm:grid-cols-2 gap-5">
                <div class="space-y-1.5">
                  <label for="wsNameInput" class="text-xs font-semibold text-[var(--text-secondary)]">
                    Workspace / Organization Name
                  </label>
                  <input
                    id="wsNameInput"
                    type="text"
                    bind:value={wsName}
                    class="w-full px-4 py-2.5 rounded-2xl bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)] text-sm font-semibold text-[var(--text-primary)] focus:outline-none focus:border-[var(--brand-primary)]"
                    required
                  />
                </div>

                <div class="space-y-1.5">
                  <label for="wsSlugInput" class="text-xs font-semibold text-[var(--text-secondary)]">
                    Workspace Slug
                  </label>
                  <input
                    id="wsSlugInput"
                    type="text"
                    bind:value={wsSlug}
                    class="w-full px-4 py-2.5 rounded-2xl bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)] text-sm font-mono text-[var(--text-primary)] focus:outline-none focus:border-[var(--brand-primary)]"
                    required
                  />
                </div>

                <div class="space-y-1.5">
                  <label for="wsPlanSelect" class="text-xs font-semibold text-[var(--text-secondary)]">
                    Subscription Tier
                  </label>
                  <select
                    id="wsPlanSelect"
                    bind:value={wsPlan}
                    class="w-full px-4 py-2.5 rounded-2xl bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)] text-sm font-semibold text-[var(--text-primary)] focus:outline-none focus:border-[var(--brand-primary)]"
                  >
                    <option value="starter">Starter Free — 100,000 events / month (Rp 0)</option>
                    <option value="growth">Growth Pro — 1,000,000 events / month (Rp 299.000 / $19)</option>
                    <option value="enterprise">Enterprise — 10,000,000 events / month (Custom SLA)</option>
                  </select>
                </div>

                <div class="space-y-1.5">
                  <label for="wsBillingSelect" class="text-xs font-semibold text-[var(--text-secondary)]">
                    Payment Gateway Provider (Polymorphic Adapter)
                  </label>
                  <select
                    id="wsBillingSelect"
                    bind:value={wsBillingProvider}
                    class="w-full px-4 py-2.5 rounded-2xl bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)] text-sm font-semibold text-[var(--text-primary)] focus:outline-none focus:border-[var(--brand-primary)]"
                  >
                    <option value="midtrans">Midtrans Indonesia (QRIS, GoPay, Virtual Account BCA/Mandiri)</option>
                    <option value="stripe">Stripe Global (Credit Card, Apple Pay, USD)</option>
                  </select>
                </div>
              </div>

              <!-- Monthly Event Quota Usage Bar -->
              <div class="p-4 rounded-2xl bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)] space-y-2.5">
                <div class="flex items-center justify-between text-xs">
                  <span class="font-bold text-[var(--text-primary)]">Combined Workspace Monthly Event Quota</span>
                  <span class="font-mono font-bold text-[var(--brand-primary)]">
                    {workspace.usedEventsThisMonth.toLocaleString()} / {workspace.monthlyEventQuota.toLocaleString()} events ({quotaPct.toFixed(1)}%)
                  </span>
                </div>
                <div class="w-full h-2.5 rounded-full bg-[var(--border-subtle)] overflow-hidden">
                  <div
                    class="h-full rounded-full bg-[var(--brand-primary)] transition-all duration-300"
                    style="width: {Math.max(2, quotaPct)}%"
                  ></div>
                </div>
                <p class="text-[11px] text-[var(--text-muted)]">
                  Aggregates ingested events across all {projects.length} project(s) in this Workspace.
                </p>
              </div>

              <div class="flex justify-end">
                <Button type="submit" variant="primary" size="md" loading={savingWorkspace}>
                  <Save class="w-4 h-4" />
                  Save Workspace & Billing Config
                </Button>
              </div>
            </form>
          </Card>

          <!-- 1-CLICK UPGRADE CHECKOUT CARDS -->
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <Card class="p-5 border-[var(--border-subtle)] space-y-3">
              <div class="flex items-start justify-between">
                <div>
                  <Badge variant="emerald">Recommended</Badge>
                  <h3 class="text-base font-bold text-[var(--text-primary)] mt-1.5">Growth Pro</h3>
                  <p class="text-xs text-[var(--text-secondary)]">Ideal for high-growth SaaS and active apps.</p>
                </div>
                <div class="text-right">
                  <div class="text-lg font-black text-[var(--brand-primary)]">
                    {wsBillingProvider === "midtrans" ? "Rp 299.000" : "$19"}
                  </div>
                  <div class="text-[10px] text-[var(--text-muted)]">/ bulan</div>
                </div>
              </div>
              <ul class="text-xs text-[var(--text-secondary)] space-y-1.5 py-2 border-y border-[var(--border-subtle)]">
                <li class="flex items-center gap-1.5">
                  <Check class="w-3.5 h-3.5 text-[var(--brand-primary)]" />
                  <strong>1.000.000</strong> events / bulan
                </li>
                <li class="flex items-center gap-1.5">
                  <Check class="w-3.5 h-3.5 text-[var(--brand-primary)]" />
                  Slack, Discord, Telegram & Webhook alerts
                </li>
                <li class="flex items-center gap-1.5">
                  <Check class="w-3.5 h-3.5 text-[var(--brand-primary)]" />
                  Unlimited projects & team members
                </li>
              </ul>
              <Button
                type="button"
                variant="primary"
                size="sm"
                class="w-full justify-center"
                loading={checkingOut}
                onclick={() => handleInitiateCheckout("growth")}
              >
                <CreditCard class="w-3.5 h-3.5" />
                Upgrade ke Growth Pro ({wsBillingProvider.toUpperCase()})
              </Button>
            </Card>

            <Card class="p-5 border-[var(--border-subtle)] space-y-3">
              <div class="flex items-start justify-between">
                <div>
                  <Badge variant="indigo">Scale & Custom</Badge>
                  <h3 class="text-base font-bold text-[var(--text-primary)] mt-1.5">Enterprise Tier</h3>
                  <p class="text-xs text-[var(--text-secondary)]">Dedicated high throughput and compliance SLA.</p>
                </div>
                <div class="text-right">
                  <div class="text-lg font-black text-purple-600 dark:text-purple-400">
                    {wsBillingProvider === "midtrans" ? "Rp 2.499.000" : "$149"}
                  </div>
                  <div class="text-[10px] text-[var(--text-muted)]">/ bulan</div>
                </div>
              </div>
              <ul class="text-xs text-[var(--text-secondary)] space-y-1.5 py-2 border-y border-[var(--border-subtle)]">
                <li class="flex items-center gap-1.5">
                  <Check class="w-3.5 h-3.5 text-purple-600" />
                  <strong>10.000.000+</strong> events / bulan
                </li>
                <li class="flex items-center gap-1.5">
                  <Check class="w-3.5 h-3.5 text-purple-600" />
                  Prioritized support & Custom SLA
                </li>
                <li class="flex items-center gap-1.5">
                  <Check class="w-3.5 h-3.5 text-purple-600" />
                  Direct database replication access
                </li>
              </ul>
              <Button
                type="button"
                variant="secondary"
                size="sm"
                class="w-full justify-center"
                loading={checkingOut}
                onclick={() => handleInitiateCheckout("enterprise")}
              >
                <Sparkles class="w-3.5 h-3.5 text-purple-600" />
                Upgrade ke Enterprise ({wsBillingProvider.toUpperCase()})
              </Button>
            </Card>
          </div>

          <!-- PAYMENT INVOICES & TRANSACTIONS TABLE -->
          <Card class="space-y-4">
            <div class="pb-3 border-b border-[var(--border-subtle)] flex items-center justify-between">
              <div>
                <h3 class="text-base font-bold text-[var(--text-primary)] flex items-center gap-2">
                  <CreditCard class="w-4 h-4 text-[var(--brand-primary)]" />
                  Payment Invoices & Transactions History
                </h3>
                <p class="text-xs text-[var(--text-secondary)] mt-0.5">
                  List of payment orders, subscriptions, and receipts via Midtrans & Stripe.
                </p>
              </div>
              <Badge variant="neutral">{transactions.length} Transactions</Badge>
            </div>

            {#if transactions.length === 0}
              <div class="py-8 text-center text-xs text-[var(--text-muted)]">
                No billing transactions recorded yet. When you upgrade your plan, payments will appear here.
              </div>
            {:else}
              <div class="overflow-x-auto">
                <table class="w-full text-left text-xs">
                  <thead class="border-b border-[var(--border-subtle)] text-[11px] font-semibold uppercase tracking-wider text-[var(--text-muted)]">
                    <tr>
                      <th class="pb-3 pr-4">Order ID</th>
                      <th class="pb-3 px-3">Gateway</th>
                      <th class="pb-3 px-3">Plan</th>
                      <th class="pb-3 px-3">Amount</th>
                      <th class="pb-3 px-3">Status</th>
                      <th class="pb-3 px-3">Date</th>
                      <th class="pb-3 pl-3 text-right">Receipt / Link</th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-[var(--border-subtle)]">
                    {#each transactions as tx}
                      <tr class="hover:bg-[var(--bg-surface-muted)] transition-colors">
                        <td class="py-3 pr-4 font-mono font-bold text-[var(--text-primary)]">
                          {tx.order_id}
                        </td>
                        <td class="py-3 px-3 capitalize font-semibold text-[var(--text-secondary)]">
                          {tx.provider}
                        </td>
                        <td class="py-3 px-3 uppercase font-mono text-[11px] font-bold text-[var(--brand-primary)]">
                          {tx.plan}
                        </td>
                        <td class="py-3 px-3 font-semibold text-[var(--text-primary)]">
                          {tx.currency === "IDR" ? `Rp ${tx.amount.toLocaleString()}` : `$${tx.amount.toFixed(2)}`}
                        </td>
                        <td class="py-3 px-3">
                          <Badge variant={tx.status === "settled" || tx.status === "paid" ? "emerald" : tx.status === "pending" ? "amber" : "rose"}>
                            {tx.status}
                          </Badge>
                        </td>
                        <td class="py-3 px-3 text-[11px] text-[var(--text-secondary)]">
                          {new Date(tx.created_at).toLocaleDateString()}
                        </td>
                        <td class="py-3 pl-3 text-right">
                          {#if tx.payment_url}
                            <a
                              href={tx.payment_url}
                              target="_blank"
                              rel="noreferrer"
                              class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)] text-[11px] font-semibold text-[var(--text-primary)] hover:border-[var(--brand-primary)]"
                            >
                              <span>{tx.status === "pending" ? "Pay Now" : "Invoice"}</span>
                              <ExternalLink class="w-3 h-3" />
                            </a>
                          {/if}
                        </td>
                      </tr>
                    {/each}
                  </tbody>
                </table>
              </div>
            {/if}
          </Card>
        {:else}
          <!-- PLATFORM ADMIN (BETTER-AUTH ADMIN PLUGIN) & LOCAL DEV OUTBOX -->
          <Card class="space-y-4">
            <div class="pb-3 border-b border-[var(--border-subtle)] flex items-center justify-between">
              <div>
                <h2 class="text-base font-bold text-[var(--text-primary)] flex items-center gap-2">
                  <ShieldCheck class="w-4 h-4 text-[var(--brand-primary)]" />
                  Platform User Directory (Better-Auth Admin Plugin)
                </h2>
                <p class="text-xs text-[var(--text-secondary)] mt-0.5">
                  Inspect registered users, verify email status, check 2FA adoption, or suspend accounts.
                </p>
              </div>
              <Badge variant="emerald">{adminUsers.length} Users</Badge>
            </div>

            <div class="overflow-x-auto">
              <table class="w-full text-left text-xs">
                <thead class="border-b border-[var(--border-subtle)] text-[11px] font-semibold uppercase tracking-wider text-[var(--text-muted)]">
                  <tr>
                    <th class="pb-3 pr-4">User</th>
                    <th class="pb-3 px-3">Email Status</th>
                    <th class="pb-3 px-3">2FA</th>
                    <th class="pb-3 px-3">Status</th>
                    <th class="pb-3 pl-3 text-right">Admin Actions</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-[var(--border-subtle)]">
                  {#each adminUsers as u (u.id)}
                    <tr class="hover:bg-[var(--bg-surface-muted)]/50 transition-colors">
                      <td class="py-3.5 pr-4">
                        <div class="flex items-center gap-2.5">
                          <img
                            src={getUserAvatar({ image: u.image })}
                            alt={u.name}
                            class="w-8 h-8 rounded-full object-cover border border-[var(--border-subtle)]"
                          />
                          <div>
                            <div class="font-bold text-[var(--text-primary)]">{u.name}</div>
                            <div class="text-[11px] font-mono text-[var(--text-muted)]">{u.email}</div>
                          </div>
                        </div>
                      </td>
                      <td class="py-3.5 px-3">
                        <button
                          type="button"
                          onclick={() => handleToggleUserVerified(u)}
                          class="cursor-pointer"
                          title="Click to toggle emailVerified"
                        >
                          {#if u.emailVerified}
                            <Badge variant="emerald">Verified</Badge>
                          {:else}
                            <Badge variant="amber">Unverified</Badge>
                          {/if}
                        </button>
                      </td>
                      <td class="py-3.5 px-3">
                        {#if u.twoFactorEnabled}
                          <Badge variant="emerald">2FA On</Badge>
                        {:else}
                          <Badge variant="neutral">Off</Badge>
                        {/if}
                      </td>
                      <td class="py-3.5 px-3">
                        {#if u.banned}
                          <Badge variant="rose">Suspended</Badge>
                        {:else}
                          <Badge variant="emerald">Active</Badge>
                        {/if}
                      </td>
                      <td class="py-3.5 pl-3 text-right">
                        <button
                          type="button"
                          onclick={() => handleToggleUserBan(u)}
                          class="px-3 py-1 rounded-full text-[11px] font-semibold {u.banned ? 'bg-[var(--brand-soft)] text-[var(--brand-primary)]' : 'text-rose-600 hover:bg-rose-500/10'} cursor-pointer"
                        >
                          {u.banned ? "Reactivate" : "Suspend"}
                        </button>
                      </td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          </Card>

          <!-- Local Dev Email Outbox -->
          <Card class="space-y-4">
            <div class="pb-3 border-b border-[var(--border-subtle)] flex items-center justify-between">
              <div>
                <h2 class="text-base font-bold text-[var(--text-primary)] flex items-center gap-2">
                  <Mail class="w-4 h-4 text-[var(--brand-primary)]" />
                  Transactional Email Outbox (Reset Password, Verify & Invites)
                </h2>
                <p class="text-xs text-[var(--text-secondary)] mt-0.5">
                  Captures outgoing Better-Auth emails so you can test Reset Password, Email Verification, and Invitations locally without an external SMTP server.
                </p>
              </div>
              <Badge variant="neutral">{outbox.length} recent</Badge>
            </div>

            {#if outbox.length === 0}
              <div class="py-6 text-center text-xs text-[var(--text-muted)]">
                No transactional emails dispatched in this session yet.
              </div>
            {:else}
              <div class="space-y-2.5">
                {#each outbox as item (item.id)}
                  <div class="p-3.5 rounded-2xl bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)] flex flex-col sm:flex-row sm:items-center justify-between gap-3">
                    <div class="min-w-0">
                      <div class="flex items-center gap-2">
                        <Badge variant="emerald">{item.type}</Badge>
                        <span class="text-xs font-bold text-[var(--text-primary)] truncate">{item.subject}</span>
                      </div>
                      <div class="text-[11px] font-mono text-[var(--text-muted)] mt-1 truncate">
                        To: {item.to} · {new Date(item.createdAt).toLocaleTimeString()}
                      </div>
                    </div>
                    <a
                      href={item.url}
                      class="px-3 py-1.5 rounded-full bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-xs font-semibold text-[var(--brand-primary)] hover:border-[var(--brand-primary)] inline-flex items-center gap-1.5 shrink-0"
                    >
                      <span>Open Link</span>
                      <ExternalLink class="w-3 h-3" />
                    </a>
                  </div>
                {/each}
              </div>
            {/if}
          </Card>
        {/if}

        <!-- 4. RESILIENCE & DEAD-LETTER QUEUE (DLQ) SECTION -->
        {#if activeSection === "dlq"}
          <!-- DLQ Stats Cards -->
          <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
            <Card class="space-y-1 bg-gradient-to-br from-rose-500/10 to-transparent border-rose-500/20">
              <span class="text-[11px] font-semibold text-rose-600 dark:text-rose-400">Pending Failures</span>
              <div class="text-2xl font-black text-[var(--text-primary)]">{dlqSummary.pending_items}</div>
              <p class="text-[10px] text-[var(--text-muted)]">Unresolved poisoned / failed events</p>
            </Card>

            <Card class="space-y-1 bg-gradient-to-br from-emerald-500/10 to-transparent border-emerald-500/20">
              <span class="text-[11px] font-semibold text-emerald-600 dark:text-emerald-400">Replayed to Stream</span>
              <div class="text-2xl font-black text-[var(--text-primary)]">{dlqSummary.replayed_items}</div>
              <p class="text-[10px] text-[var(--text-muted)]">Recovered & enqueued back</p>
            </Card>

            <Card class="space-y-1 bg-[var(--bg-surface-muted)]">
              <span class="text-[11px] font-semibold text-[var(--text-secondary)]">Total Recorded</span>
              <div class="text-2xl font-black text-[var(--text-primary)]">{dlqSummary.total_items}</div>
              <p class="text-[10px] text-[var(--text-muted)]">Lifetime captured dead letters</p>
            </Card>
          </div>

          <!-- DLQ Management Card -->
          <Card class="space-y-4">
            <div class="pb-3 border-b border-[var(--border-subtle)] flex flex-col sm:flex-row sm:items-center justify-between gap-3">
              <div>
                <h2 class="text-base font-bold text-[var(--text-primary)] flex items-center gap-2">
                  <DatabaseZap class="w-4 h-4 text-rose-500" />
                  Dead-Letter Queue (DLQ) & Poison Message Engine
                </h2>
                <p class="text-xs text-[var(--text-secondary)] mt-0.5">
                  Inspect failed payloads, retry processing after fixing schema or network issues, or purge irrecoverable poison pills.
                </p>
              </div>

              <div class="flex items-center gap-2 shrink-0">
                <Button
                  variant="outline"
                  size="sm"
                  loading={dlqLoading}
                  onclick={fetchDLQ}
                >
                  <RefreshCw class="w-3.5 h-3.5" />
                  Refresh
                </Button>
                <Button
                  variant="primary"
                  size="sm"
                  loading={dlqActionLoading === "all"}
                  disabled={dlqSummary.pending_items === 0}
                  onclick={handleReplayAllDLQ}
                >
                  <RefreshCw class="w-3.5 h-3.5" />
                  Replay All ({dlqSummary.pending_items})
                </Button>
                <Button
                  variant="danger"
                  size="sm"
                  loading={dlqActionLoading === "purge-all"}
                  disabled={dlqItems.length === 0}
                  onclick={handlePurgeAllDLQ}
                >
                  <Trash2 class="w-3.5 h-3.5" />
                  Purge All
                </Button>
              </div>
            </div>

            {#if dlqLoading && dlqItems.length === 0}
              <div class="py-12 text-center text-xs text-[var(--text-muted)] flex flex-col items-center justify-center gap-2">
                <RefreshCw class="w-6 h-6 animate-spin text-[var(--brand-primary)]" />
                Loading Dead-Letter Queue records...
              </div>
            {:else if dlqItems.length === 0}
              <div class="py-12 text-center text-xs text-[var(--text-muted)] space-y-1">
                <div class="font-bold text-[var(--text-primary)] text-sm">Dead-Letter Queue is empty! 🎉</div>
                <p>All ingestion messages processed cleanly. No poisoned payloads detected.</p>
              </div>
            {:else}
              <div class="overflow-x-auto">
                <table class="w-full text-left text-xs">
                  <thead class="border-b border-[var(--border-subtle)] text-[11px] font-semibold uppercase tracking-wider text-[var(--text-muted)]">
                    <tr>
                      <th class="pb-3 pr-3">ID / Time</th>
                      <th class="pb-3 px-3">Project</th>
                      <th class="pb-3 px-3">Failure Reason</th>
                      <th class="pb-3 px-3">Status</th>
                      <th class="pb-3 px-3">Retries</th>
                      <th class="pb-3 pl-3 text-right">Actions</th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-[var(--border-subtle)]">
                    {#each dlqItems as item (item.id)}
                      <tr class="hover:bg-[var(--bg-surface-muted)]/50 transition-colors">
                        <td class="py-3.5 pr-3 font-mono">
                          <span class="font-bold text-[var(--text-primary)]">#{item.id}</span>
                          <div class="text-[10px] text-[var(--text-muted)]">
                            {new Date(item.failed_at).toLocaleString()}
                          </div>
                        </td>
                        <td class="py-3.5 px-3">
                          <span class="font-bold text-[var(--text-primary)]">{item.project_name || "Unknown"}</span>
                          <div class="text-[10px] font-mono text-[var(--text-muted)]">
                            {item.project_id ? item.project_id.slice(0, 8) + '...' : 'N/A'}
                          </div>
                        </td>
                        <td class="py-3.5 px-3 max-w-xs">
                          <span class="text-rose-600 dark:text-rose-400 font-mono text-[11px] break-words line-clamp-2">
                            {item.reason}
                          </span>
                        </td>
                        <td class="py-3.5 px-3">
                          {#if item.status === "replayed"}
                            <Badge variant="emerald">Replayed</Badge>
                          {:else}
                            <Badge variant="rose">Failed</Badge>
                          {/if}
                        </td>
                        <td class="py-3.5 px-3 font-mono text-[11px] text-[var(--text-secondary)]">
                          {item.attempts}
                        </td>
                        <td class="py-3.5 pl-3 text-right whitespace-nowrap space-x-1">
                          <button
                            type="button"
                            onclick={() => (inspectItem = item)}
                            class="px-2.5 py-1 rounded-full text-[11px] font-semibold bg-[var(--bg-surface-muted)] text-[var(--text-primary)] hover:bg-[var(--border-subtle)] cursor-pointer inline-flex items-center gap-1"
                          >
                            <Code class="w-3 h-3" />
                            Payload
                          </button>
                          {#if item.status !== "replayed"}
                            <button
                              type="button"
                              disabled={dlqActionLoading === item.id}
                              onclick={() => handleReplayDLQ(item.id)}
                              class="px-2.5 py-1 rounded-full text-[11px] font-semibold bg-[var(--brand-soft)] text-[var(--brand-primary)] hover:opacity-90 cursor-pointer inline-flex items-center gap-1"
                            >
                              <RefreshCw class="w-3 h-3 {dlqActionLoading === item.id ? 'animate-spin' : ''}" />
                              Replay
                            </button>
                          {/if}
                          <button
                            type="button"
                            disabled={dlqActionLoading === item.id}
                            onclick={() => handlePurgeDLQ(item.id)}
                            class="px-2 py-1 rounded-full text-[11px] font-semibold text-rose-600 hover:bg-rose-500/10 cursor-pointer"
                            title="Delete permanently"
                          >
                            <Trash2 class="w-3.5 h-3.5" />
                          </button>
                        </td>
                      </tr>
                    {/each}
                  </tbody>
                </table>
              </div>
            {/if}
          </Card>

          <!-- Inspect Payload Modal -->
          {#if inspectItem}
            <div class="fixed inset-0 z-50 bg-black/60 backdrop-blur-xs flex items-center justify-center p-4">
              <div class="bg-[var(--bg-surface)] border border-[var(--border-subtle)] rounded-3xl max-w-2xl w-full p-6 shadow-2xl space-y-4">
                <div class="flex items-center justify-between pb-3 border-b border-[var(--border-subtle)]">
                  <div>
                    <h3 class="text-base font-bold text-[var(--text-primary)]">
                      DLQ Payload Inspector: Record #{inspectItem.id}
                    </h3>
                    <p class="text-xs text-[var(--text-muted)] font-mono">
                      Event ID: {inspectItem.event_id || 'N/A'}
                    </p>
                  </div>
                  <button
                    type="button"
                    onclick={() => (inspectItem = null)}
                    class="p-1 rounded-full hover:bg-[var(--bg-surface-muted)] text-[var(--text-muted)] cursor-pointer"
                  >
                    ✕
                  </button>
                </div>

                <div class="space-y-1.5">
                  <div class="text-[11px] font-semibold text-[var(--text-secondary)]">Error Reason:</div>
                  <div class="p-2.5 rounded-xl bg-rose-500/10 text-rose-600 dark:text-rose-400 font-mono text-xs break-words">
                    {inspectItem.reason}
                  </div>
                </div>

                <div class="space-y-1.5">
                  <div class="text-[11px] font-semibold text-[var(--text-secondary)]">Raw JSON Payload:</div>
                  <pre class="p-3 rounded-2xl bg-[var(--bg-surface-muted)] font-mono text-xs text-[var(--text-primary)] overflow-x-auto max-h-72 border border-[var(--border-subtle)] select-all">{JSON.stringify(inspectItem.payload, null, 2)}</pre>
                </div>

                <div class="pt-2 flex items-center justify-end gap-2">
                  <Button variant="outline" size="sm" onclick={() => (inspectItem = null)}>
                    Close
                  </Button>
                  {#if inspectItem.status !== "replayed"}
                    <Button
                      variant="primary"
                      size="sm"
                      loading={dlqActionLoading === inspectItem.id}
                      onclick={async () => {
                        const id = inspectItem!.id;
                        await handleReplayDLQ(id);
                        inspectItem = null;
                      }}
                    >
                      <RefreshCw class="w-3.5 h-3.5" />
                      Replay Message Now
                    </Button>
                  {/if}
                </div>
              </div>
            </div>
          {/if}
        {/if}
      </div>

      <!-- RIGHT COLUMN (4 cols): Workspace Overview Card & Scope Architecture Guide -->
      <div class="lg:col-span-4 space-y-6">
        <div class="rounded-[24px] bg-gradient-to-br from-[#127852] via-[#106B49] to-[#0C5439] text-white p-6 shadow-[var(--shadow-bento)] space-y-4">
          <div class="flex items-center justify-between">
            <span class="text-xs font-semibold text-emerald-100">Active Organization</span>
            <span class="px-2.5 py-0.5 rounded-full text-[10px] font-mono uppercase bg-white/15 text-emerald-100">
              {workspace.plan} plan
            </span>
          </div>

          <div>
            <h3 class="text-xl font-extrabold tracking-tight">{workspace.name}</h3>
            <p class="text-xs font-mono text-emerald-100/80 mt-0.5">/{workspace.slug}</p>
          </div>

          <div class="grid grid-cols-2 gap-3 pt-2 border-t border-white/15 text-xs">
            <div class="p-3 rounded-2xl bg-white/10">
              <div class="text-[10px] text-emerald-100/75">Total Projects</div>
              <div class="text-lg font-extrabold mt-0.5">{projects.length}</div>
            </div>
            <div class="p-3 rounded-2xl bg-white/10">
              <div class="text-[10px] text-emerald-100/75">Team Members</div>
              <div class="text-lg font-extrabold mt-0.5">{members.length}</div>
            </div>
          </div>

          <div class="pt-1 text-[11px] text-emerald-100/80 flex items-center justify-between">
            <span>Billing Gateway</span>
            <span class="font-bold uppercase font-mono">{workspace.billingProvider}</span>
          </div>
        </div>

        <!-- Settings Hierarchy Guide Card -->
        <Card class="space-y-3.5">
          <div class="flex items-center gap-2">
            <Sparkles class="w-4 h-4 text-[var(--brand-primary)]" />
            <h3 class="text-sm font-bold text-[var(--text-primary)]">3-Tier Settings Architecture</h3>
          </div>
          <div class="space-y-3 text-xs text-[var(--text-secondary)]">
            <div class="p-3 rounded-2xl bg-[var(--brand-soft)]/50 border border-emerald-500/20">
              <div class="font-bold text-[var(--brand-primary)]">1. Workspace Settings (/app/settings)</div>
              <p class="text-[11px] mt-0.5">
                Organization identity, Team & Project RBAC invitations, and monthly billing quotas.
              </p>
            </div>
            <div class="p-3 rounded-2xl bg-[var(--bg-surface-muted)]">
              <div class="font-bold text-[var(--text-primary)]">2. Project Settings (/app/projects/[id]/settings)</div>
              <p class="text-[11px] mt-0.5">
                Per-project rename, Multi-API Keys (<code class="font-mono">tlk_live_...</code>), CORS origins, TTL, and event purge.
              </p>
            </div>
            <div class="p-3 rounded-2xl bg-[var(--bg-surface-muted)]">
              <div class="font-bold text-[var(--text-primary)]">3. Personal Profile (/app/profile)</div>
              <p class="text-[11px] mt-0.5">
                Your personal avatar, display name, password, 2FA authenticator, and active devices.
              </p>
            </div>
          </div>
        </Card>
      </div>
    </div>
  {/if}
</div>
