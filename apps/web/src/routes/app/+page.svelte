<script lang="ts">
  import { onMount } from "svelte";
  import { api, type Project } from "$lib/api";
  import Button from "$lib/components/ui/Button.svelte";
  import Badge from "$lib/components/ui/Badge.svelte";
  import Card from "$lib/components/ui/Card.svelte";
  import {
    Plus,
    FolderKanban,
    ArrowUpRight,
    Calendar,
    Activity,
    RefreshCw,
    Settings,
    Radio,
    Search,
    ShieldCheck,
    Archive,
    ArchiveRestore,
    Trash2,
    CheckSquare,
    Square,
    X,
    AlertTriangle,
    LayoutGrid,
    List
  } from "lucide-svelte";

  const PAGE_SIZE = 24;
  const VIEW_STORAGE_KEY = "kinetiq.projects.view";

  let projects = $state<Project[]>([]);
  let loading = $state(true);
  let loadingMore = $state(false);
  let error = $state("");
  let searchQuery = $state("");
  let statusFilter = $state<"all" | "active" | "archived">("all");
  let nextCursor = $state<string | null>(null);
  let hasMore = $state(false);
  let searchTimer: ReturnType<typeof setTimeout> | undefined;
  let activeAbort: AbortController | undefined;
  let viewMode = $state<"card" | "list">("card");

  // Multi-select state
  let selectedIds = $state<string[]>([]);
  let bulkLoading = $state(false);
  let bulkError = $state("");
  let bulkSuccess = $state("");

  // Safe delete confirmation modal
  let showDeleteModal = $state(false);
  let deleteConfirmText = $state("");

  async function loadProjects(reset = true) {
    if (reset) {
      activeAbort?.abort();
      loading = true;
    } else {
      if (!hasMore || loadingMore) return;
      loadingMore = true;
    }
    error = "";

    const controller = new AbortController();
    activeAbort = controller;

    try {
      const res = await api.getProjectsPage(
        {
          limit: PAGE_SIZE,
          cursor: reset ? null : nextCursor,
          q: searchQuery,
        },
        controller.signal,
      );
      const incoming = res?.items ?? [];
      if (reset) {
        projects = incoming;
      } else {
        const seen = new Set(projects.map((p) => p.id));
        projects = [...projects, ...incoming.filter((p) => !seen.has(p.id))];
      }
      nextCursor = res?.pagination?.next_cursor ?? null;
      hasMore = Boolean(res?.pagination?.has_more);

      // Drop any selected IDs that no longer exist
      const existingIds = new Set(projects.map((p) => p.id));
      selectedIds = selectedIds.filter((id) => existingIds.has(id));
    } catch (err: any) {
      if (err?.name === "AbortError") return;
      error = err.message || "Failed to load projects.";
    } finally {
      if (activeAbort === controller) {
        loading = false;
        loadingMore = false;
      }
    }
  }

  function handleSearchInput() {
    clearTimeout(searchTimer);
    searchTimer = setTimeout(() => {
      loadProjects(true);
    }, 250);
  }

  function setViewMode(mode: "card" | "list") {
    viewMode = mode;
    if (typeof window !== "undefined") {
      window.localStorage.setItem(VIEW_STORAGE_KEY, mode);
    }
  }

  onMount(() => {
    if (typeof window !== "undefined") {
      const savedView = window.localStorage.getItem(VIEW_STORAGE_KEY);
      if (savedView === "card" || savedView === "list") {
        viewMode = savedView;
      }
    }
    loadProjects(true);
    return () => {
      clearTimeout(searchTimer);
      activeAbort?.abort();
    };
  });

  const activeCount = $derived(projects.filter((p) => p.status !== "archived").length);
  const archivedCount = $derived(projects.filter((p) => p.status === "archived").length);

  const filteredProjects = $derived(
    projects.filter((p) => {
      if (statusFilter === "active" && p.status === "archived") return false;
      if (statusFilter === "archived" && p.status !== "archived") return false;
      if (searchQuery.trim()) {
        const q = searchQuery.trim().toLowerCase();
        return p.name.toLowerCase().includes(q) || p.id.toLowerCase().includes(q);
      }
      return true;
    })
  );

  const selectedProjects = $derived(
    projects.filter((p) => selectedIds.includes(p.id))
  );

  const hasSelectedActive = $derived(
    selectedProjects.some((p) => p.status !== "archived")
  );
  const hasSelectedArchived = $derived(
    selectedProjects.some((p) => p.status === "archived")
  );

  const allFilteredSelected = $derived(
    filteredProjects.length > 0 &&
      filteredProjects.every((p) => selectedIds.includes(p.id))
  );

  function toggleSelect(id: string) {
    bulkError = "";
    bulkSuccess = "";
    if (selectedIds.includes(id)) {
      selectedIds = selectedIds.filter((item) => item !== id);
    } else {
      selectedIds = [...selectedIds, id];
    }
  }

  function toggleSelectAll() {
    bulkError = "";
    bulkSuccess = "";
    if (allFilteredSelected) {
      const filteredSet = new Set(filteredProjects.map((p) => p.id));
      selectedIds = selectedIds.filter((id) => !filteredSet.has(id));
    } else {
      const merged = new Set([...selectedIds, ...filteredProjects.map((p) => p.id)]);
      selectedIds = Array.from(merged);
    }
  }

  function clearSelection() {
    selectedIds = [];
    bulkError = "";
  }

  async function handleBulkArchive(targetStatus: "archived" | "active") {
    if (selectedIds.length === 0) return;
    bulkLoading = true;
    bulkError = "";
    bulkSuccess = "";
    try {
      const res = await api.bulkArchiveProjects(selectedIds, targetStatus);
      bulkSuccess =
        targetStatus === "archived"
          ? `Archived ${res.updated} project(s). Ingestion for archived projects is disabled.`
          : `Restored ${res.updated} project(s) to active.`;
      selectedIds = [];
      await loadProjects();
    } catch (err: any) {
      bulkError = err.message || "Failed to update selected projects.";
    } finally {
      bulkLoading = false;
    }
  }

  function openDeleteModal() {
    if (selectedIds.length === 0) return;
    deleteConfirmText = "";
    bulkError = "";
    showDeleteModal = true;
  }

  function closeDeleteModal() {
    showDeleteModal = false;
    deleteConfirmText = "";
  }

  async function handleBulkDelete() {
    if (selectedIds.length === 0 || deleteConfirmText.trim() !== "DELETE") return;
    bulkLoading = true;
    bulkError = "";
    bulkSuccess = "";
    try {
      const res = await api.bulkDeleteProjects(selectedIds);
      bulkSuccess = `Permanently deleted ${res.deleted} project(s).`;
      selectedIds = [];
      closeDeleteModal();
      await loadProjects();
    } catch (err: any) {
      bulkError = err.message || "Failed to delete selected projects.";
    } finally {
      bulkLoading = false;
    }
  }
</script>

<div class="space-y-6">
  <!-- Bento Header Row -->
  <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
    <div>
      <div class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-[var(--brand-soft)] text-[var(--brand-primary)] text-[11px] font-semibold mb-2">
        <ShieldCheck class="w-3.5 h-3.5" />
        All Projects
      </div>
      <h1 class="text-2xl sm:text-3xl font-extrabold tracking-tight text-[var(--text-primary)]">
        Your Projects
      </h1>
      <p class="text-xs sm:text-sm text-[var(--text-secondary)] mt-1">
        Select a project to view visitor activity, live events, conversion funnels, or manage project keys.
      </p>
    </div>

    <div class="flex items-center gap-2.5 flex-wrap">
      <div class="relative">
        <Search class="w-3.5 h-3.5 text-[var(--text-muted)] absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
        <input
          type="text"
          bind:value={searchQuery}
          oninput={handleSearchInput}
          placeholder="Search project..."
          class="pl-9 pr-4 py-2 rounded-full bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-xs text-[var(--text-primary)] placeholder-[var(--text-muted)] focus:outline-none focus:border-[var(--brand-primary)] shadow-[var(--shadow-pill)] w-44 sm:w-56"
        />
      </div>

      <div
        class="inline-flex items-center p-1 rounded-full bg-[var(--bg-surface)] border border-[var(--border-subtle)] shadow-[var(--shadow-pill)]"
        role="group"
        aria-label="Project view mode"
      >
        <button
          type="button"
          onclick={() => setViewMode("card")}
          aria-label="Card view"
          aria-pressed={viewMode === "card"}
          title="Card view"
          class="p-1.5 rounded-full transition-colors {viewMode === 'card' ? 'bg-[var(--brand-primary)] text-white' : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)]'}"
        >
          <LayoutGrid class="w-3.5 h-3.5" />
        </button>
        <button
          type="button"
          onclick={() => setViewMode("list")}
          aria-label="List view"
          aria-pressed={viewMode === "list"}
          title="List view"
          class="p-1.5 rounded-full transition-colors {viewMode === 'list' ? 'bg-[var(--brand-primary)] text-white' : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)]'}"
        >
          <List class="w-3.5 h-3.5" />
        </button>
      </div>

      <Button variant="secondary" size="md" onclick={() => loadProjects(true)} loading={loading} title="Refresh projects">
        <RefreshCw class="w-3.5 h-3.5 text-[var(--text-secondary)] {loading ? 'animate-spin' : ''}" />
      </Button>

      <a href="/app/projects/new">
        <Button variant="primary" size="md">
          <Plus class="w-4 h-4" />
          New Project
        </Button>
      </a>
    </div>
  </div>

  <!-- Status Filter & Select All Row -->
  {#if !loading && !error && projects.length > 0}
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="inline-flex items-center gap-1 p-1 rounded-full bg-[var(--bg-surface)] border border-[var(--border-subtle)]">
        <button
          type="button"
          onclick={() => (statusFilter = "all")}
          class="px-3 py-1 rounded-full text-xs font-medium transition-colors {statusFilter === 'all' ? 'bg-[var(--brand-primary)] text-white' : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)]'}"
        >
          All ({projects.length})
        </button>
        <button
          type="button"
          onclick={() => (statusFilter = "active")}
          class="px-3 py-1 rounded-full text-xs font-medium transition-colors {statusFilter === 'active' ? 'bg-[var(--brand-primary)] text-white' : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)]'}"
        >
          Active ({activeCount})
        </button>
        <button
          type="button"
          onclick={() => (statusFilter = "archived")}
          class="px-3 py-1 rounded-full text-xs font-medium transition-colors {statusFilter === 'archived' ? 'bg-[var(--brand-primary)] text-white' : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)]'}"
        >
          Archived ({archivedCount})
        </button>
      </div>

      {#if filteredProjects.length > 0}
        <button
          type="button"
          onclick={toggleSelectAll}
          class="inline-flex items-center gap-2 px-3 py-1.5 rounded-full text-xs font-medium bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-[var(--text-secondary)] hover:text-[var(--text-primary)] transition-colors"
        >
          {#if allFilteredSelected}
            <CheckSquare class="w-3.5 h-3.5 text-[var(--brand-primary)]" />
            Deselect all
          {:else}
            <Square class="w-3.5 h-3.5" />
            Select all ({filteredProjects.length})
          {/if}
        </button>
      {/if}
    </div>
  {/if}

  <!-- Bulk Action Bar -->
  {#if selectedIds.length > 0}
    <div class="rounded-2xl border border-[var(--brand-primary)]/30 bg-[var(--bg-surface)] p-3.5 shadow-[var(--shadow-bento)] flex flex-wrap items-center justify-between gap-3">
      <div class="flex items-center gap-2.5">
        <span class="inline-flex items-center justify-center px-2.5 py-0.5 rounded-full text-xs font-bold bg-[var(--brand-soft)] text-[var(--brand-primary)]">
          {selectedIds.length} selected
        </span>
        <button
          type="button"
          onclick={clearSelection}
          class="text-xs text-[var(--text-muted)] hover:text-[var(--text-primary)] inline-flex items-center gap-1"
        >
          <X class="w-3.5 h-3.5" />
          Clear
        </button>
      </div>

      <div class="flex items-center gap-2 flex-wrap">
        {#if hasSelectedActive}
          <Button
            variant="secondary"
            size="sm"
            loading={bulkLoading}
            onclick={() => handleBulkArchive("archived")}
          >
            <Archive class="w-3.5 h-3.5" />
            Archive
          </Button>
        {/if}

        {#if hasSelectedArchived}
          <Button
            variant="secondary"
            size="sm"
            loading={bulkLoading}
            onclick={() => handleBulkArchive("active")}
          >
            <ArchiveRestore class="w-3.5 h-3.5" />
            Unarchive
          </Button>
        {/if}

        <Button
          variant="danger"
          size="sm"
          loading={bulkLoading}
          onclick={openDeleteModal}
        >
          <Trash2 class="w-3.5 h-3.5" />
          Delete ({selectedIds.length})
        </Button>
      </div>
    </div>
  {/if}

  {#if bulkSuccess}
    <div class="rounded-2xl border border-emerald-500/30 bg-emerald-500/10 p-3.5 text-xs text-emerald-700 dark:text-emerald-300 flex items-center justify-between">
      <span>{bulkSuccess}</span>
      <button type="button" onclick={() => (bulkSuccess = "")} class="opacity-70 hover:opacity-100">
        <X class="w-4 h-4" />
      </button>
    </div>
  {/if}

  {#if bulkError}
    <div class="rounded-2xl border border-rose-500/30 bg-rose-500/10 p-3.5 text-xs text-rose-600 dark:text-rose-400 flex items-center justify-between">
      <span>{bulkError}</span>
      <button type="button" onclick={() => (bulkError = "")} class="opacity-70 hover:opacity-100">
        <X class="w-4 h-4" />
      </button>
    </div>
  {/if}

  {#if loading}
    <div class="flex flex-col items-center justify-center py-24 gap-3 text-[var(--text-muted)] font-mono text-xs">
      <div class="w-8 h-8 rounded-full border-2 border-emerald-500/20 border-t-[var(--brand-primary)] animate-spin"></div>
      <span>LOADING PROJECTS...</span>
    </div>
  {:else if error}
    <div class="rounded-2xl border border-rose-500/30 bg-rose-500/10 p-4 text-xs font-mono text-rose-600 dark:text-rose-400 flex items-center justify-between">
      <span>{error}</span>
      <Button variant="danger" size="sm" onclick={() => loadProjects(true)}>Retry</Button>
    </div>
  {:else if projects.length === 0}
    <!-- Empty State -->
    <Card class="flex flex-col items-center justify-center py-16 text-center max-w-lg mx-auto">
      <div class="w-12 h-12 rounded-2xl bg-[var(--brand-soft)] flex items-center justify-center text-[var(--brand-primary)] mb-3">
        <FolderKanban class="w-6 h-6" />
      </div>
      <h3 class="text-base font-bold text-[var(--text-primary)]">No projects created yet</h3>
      <p class="text-xs text-[var(--text-secondary)] mt-1 max-w-xs leading-relaxed">
        Create your first project to get an API key and start tracking user activity on your app or website.
      </p>
      <div class="mt-5">
        <a href="/app/projects/new">
          <Button variant="primary" size="md">
            <Plus class="w-4 h-4" />
            Create Your First Project
          </Button>
        </a>
      </div>
    </Card>
  {:else if filteredProjects.length === 0}
    <Card class="flex flex-col items-center justify-center py-12 text-center max-w-lg mx-auto">
      <p class="text-sm font-semibold text-[var(--text-primary)]">No matching projects</p>
      <p class="text-xs text-[var(--text-secondary)] mt-1">
        Try adjusting your search query or status filter.
      </p>
    </Card>
  {:else}
    {#if viewMode === "card"}
      <!-- Quixotic Bento Projects Grid -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
      {#each filteredProjects as project, idx}
        {@const isSelected = selectedIds.includes(project.id)}
        {@const isArchived = project.status === "archived"}
        <div
          class="group relative rounded-[24px] border {isSelected ? 'ring-2 ring-[var(--brand-primary)] border-[var(--brand-primary)]' : 'border-[var(--border-subtle)]'} {idx === 0 && !isArchived ? 'bg-gradient-to-br from-[#127852] to-[#0E5F40] text-white border-transparent' : 'bg-[var(--bg-surface)] text-[var(--text-primary)]'} {isArchived ? 'opacity-80' : ''} p-6 shadow-[var(--shadow-bento)] hover:shadow-[var(--shadow-bento-hover)] transition-all duration-200 hover:-translate-y-0.5 flex flex-col justify-between"
        >
          <div class="space-y-4">
            <div class="flex items-start justify-between gap-3">
              <div class="flex items-center gap-3">
                <input
                  type="checkbox"
                  checked={isSelected}
                  onchange={() => toggleSelect(project.id)}
                  aria-label="Select {project.name}"
                  class="w-4 h-4 rounded border-[var(--border-subtle)] text-[var(--brand-primary)] focus:ring-[var(--brand-primary)] cursor-pointer shrink-0"
                />
                <div
                  class="w-10 h-10 rounded-2xl flex items-center justify-center shrink-0 {idx === 0 && !isArchived ? 'bg-white/15 text-white' : 'bg-[var(--brand-soft)] text-[var(--brand-primary)]'}"
                >
                  <Activity class="w-5 h-5" />
                </div>
                <div>
                  <a
                    href="/app/projects/{project.id}"
                    class="text-base font-bold tracking-tight hover:underline line-clamp-1 {idx === 0 && !isArchived ? 'text-white' : 'text-[var(--text-primary)]'}"
                  >
                    {project.name}
                  </a>
                  <div class="flex items-center gap-2 mt-1">
                    {#if idx === 0 && !isArchived}
                      <span class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-[10px] font-mono uppercase tracking-wider bg-white/15 text-white">
                        <span class="w-1.5 h-1.5 rounded-full bg-emerald-300 animate-pulse"></span>
                        {project.status}
                      </span>
                    {:else}
                      <Badge
                        variant={project.status === "active" ? "emerald" : "amber"}
                        pulse={project.status === "active"}
                      >
                        {project.status}
                      </Badge>
                    {/if}
                    {#if project.retention_days}
                      <span class="text-[11px] font-mono {idx === 0 && !isArchived ? 'text-emerald-100/80' : 'text-[var(--text-muted)]'}">
                        {project.retention_days}d history
                      </span>
                    {/if}
                  </div>
                </div>
              </div>

              <a
                href="/app/projects/{project.id}"
                class="w-8 h-8 rounded-full flex items-center justify-center transition-colors shrink-0 {idx === 0 && !isArchived ? 'bg-white/10 text-white hover:bg-white/20' : 'bg-[var(--bg-surface-muted)] text-[var(--text-secondary)] hover:text-[var(--brand-primary)]'}"
                title="Open Dashboard"
              >
                <ArrowUpRight class="w-4 h-4" />
              </a>
            </div>

            <!-- Project ID preview -->
            <div
              class="px-3.5 py-2.5 rounded-2xl flex items-center justify-between text-[11px] font-mono {idx === 0 && !isArchived ? 'bg-black/20 text-emerald-100' : 'bg-[var(--bg-surface-muted)] text-[var(--text-secondary)]'}"
            >
              <span class="opacity-75">PROJECT ID</span>
              <span class="truncate ml-2 font-semibold">{project.id.slice(0, 8)}...{project.id.slice(-4)}</span>
            </div>
          </div>

          <!-- Footer Quick Actions -->
          <div
            class="mt-6 pt-4 border-t {idx === 0 && !isArchived ? 'border-white/15 text-emerald-100' : 'border-[var(--border-subtle)] text-[var(--text-muted)]'} flex items-center justify-between text-xs"
          >
            <span class="flex items-center gap-1.5 font-mono text-[11px]">
              <Calendar class="w-3.5 h-3.5" />
              {new Date(project.created_at).toLocaleDateString([], { month: "short", day: "numeric", year: "numeric" })}
            </span>

            <div class="flex items-center gap-1.5">
              <a
                href="/app/projects/{project.id}/live"
                class="px-2.5 py-1 rounded-full text-[11px] font-medium transition-colors {idx === 0 && !isArchived ? 'bg-white/15 text-white hover:bg-white/25' : 'bg-[var(--bg-surface-muted)] text-[var(--text-secondary)] hover:text-[var(--brand-primary)]'}"
                title="Live Stream"
              >
                <Radio class="w-3 h-3 inline mr-1" />
                Live
              </a>
              <a
                href="/app/projects/{project.id}/settings"
                class="px-2.5 py-1 rounded-full text-[11px] font-medium transition-colors {idx === 0 && !isArchived ? 'bg-white/15 text-white hover:bg-white/25' : 'bg-[var(--bg-surface-muted)] text-[var(--text-secondary)] hover:text-[var(--brand-primary)]'}"
                title="Project Settings & API Keys"
              >
                <Settings class="w-3 h-3 inline mr-1" />
                Settings
              </a>
            </div>
          </div>
        </div>
      {/each}
      </div>
    {:else}
      <!-- Compact Tonal List View -->
      <div class="rounded-[24px] bg-[var(--bg-surface)] shadow-[var(--shadow-bento)] overflow-hidden divide-y divide-[var(--border-subtle)]">
        {#each filteredProjects as project}
          {@const isSelected = selectedIds.includes(project.id)}
          {@const isArchived = project.status === "archived"}
          <div
            class="group flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 px-4 sm:px-5 py-3.5 transition-colors {isSelected ? 'bg-[var(--brand-soft)]/60' : 'hover:bg-[var(--bg-surface-hover)]'} {isArchived ? 'opacity-80' : ''}"
          >
            <div class="flex items-center gap-3 min-w-0 flex-1">
              <input
                type="checkbox"
                checked={isSelected}
                onchange={() => toggleSelect(project.id)}
                aria-label="Select {project.name}"
                class="w-4 h-4 rounded border-[var(--border-subtle)] text-[var(--brand-primary)] focus:ring-[var(--brand-primary)] cursor-pointer shrink-0"
              />
              <div class="w-8 h-8 rounded-xl bg-[var(--brand-soft)] text-[var(--brand-primary)] flex items-center justify-center shrink-0">
                <Activity class="w-4 h-4" />
              </div>
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-2 flex-wrap">
                  <a
                    href="/app/projects/{project.id}"
                    class="text-sm font-bold tracking-tight text-[var(--text-primary)] hover:underline truncate"
                  >
                    {project.name}
                  </a>
                  <Badge
                    variant={project.status === "active" ? "emerald" : "amber"}
                    pulse={project.status === "active"}
                  >
                    {project.status}
                  </Badge>
                  {#if project.retention_days}
                    <span class="text-[11px] font-mono text-[var(--text-muted)] whitespace-nowrap">
                      {project.retention_days}d history
                    </span>
                  {/if}
                </div>
              </div>
            </div>

            <div class="flex items-center justify-between sm:justify-end gap-3 sm:gap-4 pl-7 sm:pl-0 shrink-0">
              <span class="text-[11px] font-mono tabular-nums text-[var(--text-secondary)] bg-[var(--bg-surface-muted)] px-2.5 py-1 rounded-full">
                {project.id.slice(0, 8)}...{project.id.slice(-4)}
              </span>

              <span class="hidden md:flex items-center gap-1.5 font-mono text-[11px] text-[var(--text-muted)] whitespace-nowrap">
                <Calendar class="w-3.5 h-3.5" />
                {new Date(project.created_at).toLocaleDateString([], { month: "short", day: "numeric", year: "numeric" })}
              </span>

              <div class="flex items-center gap-1.5">
                <a
                  href="/app/projects/{project.id}/live"
                  class="px-2.5 py-1 rounded-full text-[11px] font-medium bg-[var(--bg-surface-muted)] text-[var(--text-secondary)] hover:text-[var(--brand-primary)] transition-colors whitespace-nowrap"
                  title="Live Stream"
                >
                  <Radio class="w-3 h-3 inline mr-1" />
                  Live
                </a>
                <a
                  href="/app/projects/{project.id}/settings"
                  class="px-2.5 py-1 rounded-full text-[11px] font-medium bg-[var(--bg-surface-muted)] text-[var(--text-secondary)] hover:text-[var(--brand-primary)] transition-colors whitespace-nowrap"
                  title="Project Settings & API Keys"
                >
                  <Settings class="w-3 h-3 inline mr-1" />
                  Settings
                </a>
                <a
                  href="/app/projects/{project.id}"
                  class="w-7 h-7 rounded-full flex items-center justify-center bg-[var(--bg-surface-muted)] text-[var(--text-secondary)] hover:text-[var(--brand-primary)] transition-colors shrink-0"
                  title="Open Dashboard"
                  aria-label="Open {project.name}"
                >
                  <ArrowUpRight class="w-3.5 h-3.5" />
                </a>
              </div>
            </div>
          </div>
        {/each}
      </div>
    {/if}

    <div class="mt-6 flex flex-col sm:flex-row items-center justify-between gap-3 rounded-2xl bg-[var(--bg-surface-muted)] px-5 py-3.5">
      <p class="text-xs font-medium text-[var(--text-secondary)]">
        {#if statusFilter !== "all"}
          Showing {filteredProjects.length} of {projects.length} loaded projects
        {:else}
          Showing {projects.length} {projects.length === 1 ? "project" : "projects"}{hasMore ? "+" : ""}
        {/if}
      </p>
      {#if hasMore}
        <Button
          variant="secondary"
          size="md"
          onclick={() => loadProjects(false)}
          loading={loadingMore}
        >
          Load more
        </Button>
      {/if}
    </div>
  {/if}
</div>

<!-- Safe Bulk Delete Confirmation Modal -->
{#if showDeleteModal}
  <div class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-sm p-4">
    <div class="w-full max-w-md rounded-3xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] p-6 shadow-2xl space-y-4">
      <div class="flex items-start gap-3">
        <div class="w-10 h-10 rounded-2xl bg-rose-500/15 text-rose-500 flex items-center justify-center shrink-0">
          <AlertTriangle class="w-5 h-5" />
        </div>
        <div>
          <h2 class="text-base font-bold text-[var(--text-primary)]">
            Permanently delete {selectedIds.length} project{selectedIds.length === 1 ? "" : "s"}?
          </h2>
          <p class="text-xs text-[var(--text-secondary)] mt-1 leading-relaxed">
            This action cannot be undone. All events, API keys, funnels, and settings for these projects will be permanently erased.
          </p>
        </div>
      </div>

      <div class="rounded-2xl bg-[var(--bg-surface-muted)] p-3 max-h-36 overflow-y-auto space-y-1">
        {#each selectedProjects as proj}
          <div class="text-xs font-medium text-[var(--text-primary)] flex items-center justify-between">
            <span class="truncate">{proj.name}</span>
            <span class="text-[10px] font-mono text-[var(--text-muted)] ml-2">{proj.id.slice(0, 8)}</span>
          </div>
        {/each}
      </div>

      <div class="space-y-1.5">
        <label for="bulk-delete-confirm" class="block text-xs font-medium text-[var(--text-secondary)]">
          Type <span class="font-mono font-bold text-rose-500">DELETE</span> to confirm
        </label>
        <input
          id="bulk-delete-confirm"
          type="text"
          bind:value={deleteConfirmText}
          placeholder="DELETE"
          class="w-full px-3.5 py-2 rounded-xl bg-[var(--bg-surface-muted)] border border-[var(--border-subtle)] text-xs font-mono text-[var(--text-primary)] focus:outline-none focus:border-rose-500"
        />
      </div>

      <div class="flex items-center justify-end gap-2 pt-2">
        <Button variant="secondary" size="sm" onclick={closeDeleteModal} disabled={bulkLoading}>
          Cancel
        </Button>
        <Button
          variant="danger"
          size="sm"
          loading={bulkLoading}
          disabled={deleteConfirmText.trim() !== "DELETE"}
          onclick={handleBulkDelete}
        >
          <Trash2 class="w-3.5 h-3.5" />
          Permanently Delete
        </Button>
      </div>
    </div>
  </div>
{/if}
