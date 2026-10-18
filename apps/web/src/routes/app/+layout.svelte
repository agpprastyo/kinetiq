<script lang="ts">
  import { onMount } from "svelte";
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { authClient } from "$lib/auth-client";
  import { api, type Project } from "$lib/api";
  import type { LayoutProps } from "./$types";
  import Button from "$lib/components/ui/Button.svelte";
  import Modal from "$lib/components/ui/Modal.svelte";
  import { getTheme, toggleTheme, subscribeTheme, type Theme } from "$lib/theme";
  import {
    Activity,
    FolderKanban,
    Plus,
    LogOut,
    Radio,
    Sun,
    Moon,
    Settings,
    ChevronDown,
    Check
  } from "lucide-svelte";

  import { onDestroy } from "svelte";

  let { children }: LayoutProps = $props();

  let user = $state<any>(null);
  let loading = $state(true);
  let currentTheme = $state<Theme>("dark");
  let unsubTheme: (() => void) | null = null;

  let projects = $state<Project[]>([]);
  let isProjectDropdownOpen = $state(false);
  let isSignOutModalOpen = $state(false);
  let signingOut = $state(false);

  onMount(() => {
    unsubTheme = subscribeTheme((t) => {
      currentTheme = t;
    });

    (async () => {
      try {
        const session = await authClient.getSession();
        if (!session?.data?.user) {
          goto("/login");
        } else {
          user = session.data.user;
          // Load projects for project switcher
          try {
            projects = await api.getProjects();
          } catch (e) {
            console.error("Failed to fetch projects list", e);
          }
        }
      } catch {
        goto("/login");
      } finally {
        loading = false;
      }
    })();
  });

  onDestroy(() => {
    if (unsubTheme) unsubTheme();
  });

  async function handleConfirmSignOut() {
    signingOut = true;
    try {
      await authClient.signOut();
      isSignOutModalOpen = false;
      goto("/login");
    } catch (e) {
      console.error("Sign out error", e);
      goto("/login");
    } finally {
      signingOut = false;
    }
  }

  const currentProjectId = $derived(page.params.projectId);
  const currentProject = $derived(projects.find((p) => p.id === currentProjectId));
  const isAnalyticsActive = $derived(
    currentProjectId ? page.url.pathname === `/app/projects/${currentProjectId}` : false
  );
  const isLiveActive = $derived(page.url.pathname.endsWith("/live"));
  const isSettingsActive = $derived(page.url.pathname.endsWith("/settings"));
</script>

<svelte:window onclick={(e) => {
  const target = e.target as HTMLElement;
  if (!target.closest("#project-switcher-container")) {
    isProjectDropdownOpen = false;
  }
}} />

{#if loading}
  <div class="flex flex-col items-center justify-center min-h-screen gap-3 text-[var(--text-muted)] bg-[var(--bg-canvas)]">
    <div class="w-8 h-8 rounded-full border-2 border-indigo-500/20 border-t-indigo-500 animate-spin"></div>
    <span class="text-xs font-mono tracking-wider text-[var(--text-muted)]">AUTHENTICATING...</span>
  </div>
{:else if user}
  <div class="min-h-screen flex flex-col bg-[var(--bg-canvas)] text-[var(--text-primary)] font-sans selection:bg-indigo-500/20">
    <!-- Obsidian Topbar Navigation -->
    <header class="sticky top-0 z-40 w-full border-b border-[var(--border-subtle)] bg-[var(--bg-surface)]/90 backdrop-blur-md px-6 py-2.5">
      <div class="max-w-7xl mx-auto flex items-center justify-between">
        <!-- Left: Brand & Navigation -->
        <div class="flex items-center gap-6">
          <a href="/app" class="flex items-center gap-2.5 group">
            <div class="w-7 h-7 rounded-lg bg-gradient-to-tr from-indigo-600 to-indigo-400 flex items-center justify-center shadow-[0_0_12px_rgba(99,102,241,0.4)] transition-transform group-hover:scale-105">
              <Activity class="w-4 h-4 text-white" />
            </div>
            <span class="font-bold text-sm tracking-tight text-[var(--text-primary)] group-hover:text-indigo-400 transition-colors">StreamPulse</span>
          </a>

          <div class="h-4 w-[1px] bg-[var(--border-subtle)]"></div>

          <!-- Project Switcher & Breadcrumb Navigation -->
          <nav class="flex items-center gap-2">
            {#if currentProjectId}
              <div id="project-switcher-container" class="relative">
                <button
                  type="button"
                  onclick={() => (isProjectDropdownOpen = !isProjectDropdownOpen)}
                  class="flex items-center gap-2 px-2.5 py-1 rounded-md text-xs font-medium text-[var(--text-primary)] bg-[var(--bg-surface-elevated)] border border-[var(--border-subtle)] hover:border-[var(--border-hover)] transition-all cursor-pointer"
                >
                  <span class="w-2 h-2 rounded-full bg-emerald-400"></span>
                  <span class="font-semibold">{currentProject ? currentProject.name : "Project"}</span>
                  <ChevronDown class="w-3 h-3 text-[var(--text-muted)] transition-transform {isProjectDropdownOpen ? 'rotate-180' : ''}" />
                </button>

                {#if isProjectDropdownOpen}
                  <div class="absolute left-0 top-full mt-1.5 w-56 rounded-lg border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-1.5 shadow-xl z-50 animate-in fade-in zoom-in-95 duration-100">
                    <div class="px-2 py-1 text-[10px] font-mono uppercase tracking-wider text-[var(--text-muted)]">
                      Switch Project
                    </div>
                    <div class="max-h-56 overflow-y-auto space-y-0.5">
                      {#each projects as p}
                        <a
                          href="/app/projects/{p.id}"
                          onclick={() => (isProjectDropdownOpen = false)}
                          class="flex items-center justify-between px-2.5 py-1.5 rounded-md text-xs transition-colors {p.id === currentProjectId ? 'bg-indigo-500/10 text-indigo-500 font-medium' : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-surface-elevated)]'}"
                        >
                          <span class="truncate">{p.name}</span>
                          {#if p.id === currentProjectId}
                            <Check class="w-3.5 h-3.5 text-indigo-500 shrink-0" />
                          {/if}
                        </a>
                      {/each}
                    </div>
                    <div class="pt-1 mt-1 border-t border-[var(--border-subtle)]">
                      <a
                        href="/app/projects/new"
                        onclick={() => (isProjectDropdownOpen = false)}
                        class="flex items-center gap-1.5 px-2.5 py-1.5 rounded-md text-xs text-indigo-500 hover:bg-indigo-500/10 transition-colors"
                      >
                        <Plus class="w-3.5 h-3.5" />
                        Create New Project
                      </a>
                    </div>
                  </div>
                {/if}
              </div>

              <div class="flex items-center gap-1 text-[var(--text-muted)]">/</div>

              <a
                href="/app/projects/{currentProjectId}"
                class="flex items-center gap-1.5 px-3 py-1 rounded-md text-xs font-medium transition-colors {isAnalyticsActive ? 'text-indigo-500 bg-indigo-500/10 border border-indigo-500/20' : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-surface-elevated)]'}"
              >
                Analytics
              </a>
              <a
                href="/app/projects/{currentProjectId}/live"
                class="flex items-center gap-1.5 px-3 py-1 rounded-md text-xs font-medium transition-colors {isLiveActive ? 'text-emerald-500 bg-emerald-500/10 border border-emerald-500/20' : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-surface-elevated)]'}"
              >
                <Radio class="w-3.5 h-3.5 {isLiveActive ? 'text-emerald-500 animate-pulse' : ''}" />
                Live Feed
              </a>
              <a
                href="/app/projects/{currentProjectId}/settings"
                class="flex items-center gap-1.5 px-3 py-1 rounded-md text-xs font-medium transition-colors {isSettingsActive ? 'text-indigo-500 bg-indigo-500/10 border border-indigo-500/20' : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-surface-elevated)]'}"
              >
                <Settings class="w-3.5 h-3.5" />
                Settings
              </a>
            {:else}
              <a
                href="/app"
                class="flex items-center gap-1.5 px-3 py-1 rounded-md text-xs font-medium transition-colors text-[var(--text-primary)] bg-[var(--bg-surface-elevated)]"
              >
                <FolderKanban class="w-3.5 h-3.5" />
                Projects
              </a>
            {/if}
          </nav>
        </div>

        <!-- Right: Actions & User Info -->
        <div class="flex items-center gap-3">
          <!-- Theme Toggle Button -->
          <Button
            variant="ghost"
            size="sm"
            onclick={() => toggleTheme()}
            title={currentTheme === "dark" ? "Switch to light mode" : "Switch to dark mode"}
            class="p-1.5 h-8 w-8 text-[var(--text-secondary)] hover:text-[var(--text-primary)]"
          >
            {#if currentTheme === "dark"}
              <Sun class="w-4 h-4 text-amber-400" />
            {:else}
              <Moon class="w-4 h-4 text-indigo-500" />
            {/if}
          </Button>

          <a href="/app/projects/new">
            <Button variant="secondary" size="sm">
              <Plus class="w-3.5 h-3.5 text-indigo-500" />
              New Project
            </Button>
          </a>

          <div class="h-4 w-[1px] bg-[var(--border-subtle)]"></div>

          <div class="flex items-center gap-2 pl-1">
            <div class="w-7 h-7 rounded-full bg-[var(--bg-surface-elevated)] border border-[var(--border-subtle)] flex items-center justify-center text-[11px] font-mono font-bold text-[var(--text-secondary)] uppercase">
              {user.name ? user.name.slice(0, 2) : user.email.slice(0, 2)}
            </div>
            <div class="hidden sm:flex flex-col">
              <span class="text-xs font-medium text-[var(--text-primary)] leading-none">{user.name || user.email.split("@")[0]}</span>
              <span class="text-[10px] font-mono text-[var(--text-muted)] leading-none mt-1 truncate max-w-[140px]">{user.email}</span>
            </div>
          </div>

          <Button variant="ghost" size="sm" onclick={() => (isSignOutModalOpen = true)} title="Sign Out">
            <LogOut class="w-3.5 h-3.5 text-[var(--text-muted)] hover:text-rose-500" />
          </Button>
        </div>
      </div>
    </header>

    <!-- Main Container -->
    <main class="flex-1 max-w-7xl mx-auto w-full p-6 sm:p-8">
      {@render children()}
    </main>
  </div>

  <!-- Sign Out Confirmation Modal -->
  <Modal
    open={isSignOutModalOpen}
    title="Sign Out"
    description="Are you sure you want to sign out of StreamPulse?"
    confirmText="Sign Out"
    confirmVariant="danger"
    confirmLoading={signingOut}
    onconfirm={handleConfirmSignOut}
    oncancel={() => (isSignOutModalOpen = false)}
  />
{/if}
