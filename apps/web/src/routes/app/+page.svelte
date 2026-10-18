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
    RefreshCw
  } from "lucide-svelte";

  let projects = $state<Project[]>([]);
  let loading = $state(true);
  let error = $state("");

  async function loadProjects() {
    loading = true;
    error = "";
    try {
      const res = await api.getProjects();
      projects = res || [];
    } catch (err: any) {
      error = err.message || "Failed to load projects.";
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    loadProjects();
  });
</script>

<div class="space-y-8">
  <!-- Header Bar -->
  <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 pb-4 border-b border-[var(--border-subtle)]">
    <div>
      <div class="flex items-center gap-2">
        <FolderKanban class="w-5 h-5 text-indigo-500" />
        <h1 class="text-2xl font-bold tracking-tight text-[var(--text-primary)]">Projects</h1>
      </div>
      <p class="text-xs text-[var(--text-muted)] font-mono mt-1">
        Select a telemetry workspace to inspect real-time metrics, live streams, or funnel analysis.
      </p>
    </div>

    <div class="flex items-center gap-3">
      <Button variant="secondary" size="md" onclick={loadProjects} loading={loading} title="Refresh projects">
        <RefreshCw class="w-3.5 h-3.5 text-[var(--text-muted)] {loading ? 'animate-spin' : ''}" />
      </Button>

      <a href="/app/projects/new">
        <Button variant="primary" size="md">
          <Plus class="w-4 h-4" />
          Create Project
        </Button>
      </a>
    </div>
  </div>

  {#if loading}
    <div class="flex flex-col items-center justify-center py-24 gap-3 text-[var(--text-muted)] font-mono text-xs">
      <div class="w-8 h-8 rounded-full border-2 border-indigo-500/20 border-t-indigo-500 animate-spin"></div>
      <span>FETCHING WORKSPACES...</span>
    </div>
  {:else if error}
    <div class="rounded-xl border border-rose-500/30 bg-rose-500/10 p-4 text-xs font-mono text-rose-500 flex items-center justify-between">
      <span>{error}</span>
      <Button variant="danger" size="sm" onclick={loadProjects}>Retry</Button>
    </div>
  {:else if projects.length === 0}
    <!-- Empty State -->
    <Card class="flex flex-col items-center justify-center py-16 text-center max-w-lg mx-auto border-dashed">
      <div class="w-12 h-12 rounded-xl bg-indigo-500/10 border border-indigo-500/20 flex items-center justify-center text-indigo-500 mb-3 shadow-[0_0_20px_rgba(99,102,241,0.15)]">
        <FolderKanban class="w-6 h-6" />
      </div>
      <h3 class="text-base font-semibold text-[var(--text-primary)]">No projects found</h3>
      <p class="text-xs text-[var(--text-muted)] font-mono mt-1 max-w-xs leading-relaxed">
        Get started by creating your first project workspace to obtain an ingestion API key.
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
  {:else}
    <!-- Modern Projects Grid -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
      {#each projects as project}
        <a
          href="/app/projects/{project.id}"
          class="group block no-underline focus:outline-none"
        >
          <div class="h-full rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-5 transition-all duration-200 hover:border-indigo-500/40 hover:bg-[var(--bg-surface-elevated)] hover:shadow-md hover:-translate-y-0.5 flex flex-col justify-between">
            <!-- Card Header -->
            <div class="space-y-3">
              <div class="flex items-start justify-between gap-3">
                <div class="flex items-center gap-2.5">
                  <div class="w-9 h-9 rounded-lg bg-[var(--bg-surface-elevated)] border border-[var(--border-subtle)] flex items-center justify-center text-[var(--text-secondary)] group-hover:text-indigo-500 group-hover:border-indigo-500/30 transition-colors">
                    <Activity class="w-4 h-4" />
                  </div>
                  <div>
                    <h3 class="text-base font-semibold text-[var(--text-primary)] group-hover:text-indigo-500 transition-colors line-clamp-1">
                      {project.name}
                    </h3>
                    <div class="flex items-center gap-1.5 mt-0.5">
                      <Badge
                        variant={project.status === "active" ? "emerald" : "neutral"}
                        pulse={project.status === "active"}
                      >
                        {project.status}
                      </Badge>
                    </div>
                  </div>
                </div>

                <div class="p-1 text-[var(--text-muted)] group-hover:text-indigo-500 transition-colors">
                  <ArrowUpRight class="w-4 h-4 transition-transform group-hover:translate-x-0.5 group-hover:-translate-y-0.5" />
                </div>
              </div>

              <!-- Project ID pill -->
              <div class="p-2 rounded-lg bg-[var(--bg-canvas)] border border-[var(--border-subtle)] flex items-center justify-between text-[11px] font-mono text-[var(--text-muted)]">
                <span>ID:</span>
                <span class="truncate ml-2 text-[var(--text-secondary)]">{project.id}</span>
              </div>
            </div>

            <!-- Card Footer -->
            <div class="mt-5 pt-3 border-t border-[var(--border-subtle)] flex items-center justify-between text-xs font-mono text-[var(--text-muted)]">
              <span class="flex items-center gap-1.5">
                <Calendar class="w-3.5 h-3.5" />
                {new Date(project.created_at).toLocaleDateString([], { month: "short", day: "numeric", year: "numeric" })}
              </span>
              <span class="text-indigo-500 group-hover:text-indigo-600 font-medium flex items-center gap-1 text-[11px]">
                Dashboard →
              </span>
            </div>
          </div>
        </a>
      {/each}
    </div>
  {/if}
</div>
