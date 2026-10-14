<script lang="ts">
  import { onMount } from "svelte";
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { authClient } from "$lib/auth-client";
  import type { LayoutProps } from "./$types";

  let { children }: LayoutProps = $props();

  let user = $state<any>(null);
  let loading = $state(true);

  onMount(async () => {
    try {
      const session = await authClient.getSession();
      if (!session?.data?.user) {
        goto("/login");
      } else {
        user = session.data.user;
      }
    } catch {
      goto("/login");
    } finally {
      loading = false;
    }
  });

  async function handleSignOut() {
    try {
      await authClient.signOut();
      goto("/login");
    } catch (e) {
      console.error("Sign out error", e);
      goto("/login");
    }
  }
</script>

{#if loading}
  <div class="shell-loading">
    <div class="spinner"></div>
    <p>Authenticating session...</p>
  </div>
{:else if user}
  <div class="app-layout">
    <header class="app-navbar">
      <div class="nav-left">
        <a href="/app" class="brand">
          <span class="logo">⚡</span>
          <span class="brand-name">StreamPulse</span>
        </a>
        <nav class="nav-links">
          <a href="/app" class="nav-link">Projects</a>
          <a href="/app/projects/new" class="nav-link">+ New Project</a>
        </nav>
      </div>

      <div class="nav-right">
        <div class="user-badge">
          <span class="user-email">{user.email}</span>
        </div>
        <button onclick={handleSignOut} class="btn btn-secondary btn-sm">
          Sign Out
        </button>
      </div>
    </header>

    <main class="main-content">
      {@render children()}
    </main>
  </div>
{/if}

<style>
  .shell-loading {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    min-height: 100vh;
    gap: 1rem;
    color: var(--text-muted);
  }

  .spinner {
    width: 32px;
    height: 32px;
    border: 3px solid var(--border-color);
    border-top-color: var(--primary);
    border-radius: 50%;
    animation: spin 0.8s linear infinite;
  }

  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }

  .app-layout {
    min-height: 100vh;
    display: flex;
    flex-direction: column;
  }

  .app-navbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0.75rem 2rem;
    background-color: var(--bg-surface);
    border-bottom: 1px solid var(--border-color);
  }

  .nav-left {
    display: flex;
    align-items: center;
    gap: 2rem;
  }

  .brand {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-weight: 700;
    font-size: 1.125rem;
    color: var(--text-main);
    text-decoration: none;
  }

  .brand:hover {
    text-decoration: none;
  }

  .logo {
    font-size: 1.25rem;
  }

  .nav-links {
    display: flex;
    align-items: center;
    gap: 1rem;
  }

  .nav-link {
    font-size: 0.875rem;
    color: var(--text-muted);
    font-weight: 500;
  }

  .nav-link:hover {
    color: var(--text-main);
    text-decoration: none;
  }

  .nav-right {
    display: flex;
    align-items: center;
    gap: 1rem;
  }

  .user-badge {
    font-size: 0.875rem;
    color: var(--text-muted);
  }

  .btn-sm {
    padding: 0.35rem 0.75rem;
    font-size: 0.75rem;
  }

  .main-content {
    flex: 1;
    padding: 2rem;
    max-width: 1280px;
    margin: 0 auto;
    width: 100%;
  }

  @media (max-width: 768px) {
    .app-navbar {
      padding: 0.75rem 1rem;
      flex-direction: column;
      gap: 1rem;
      align-items: stretch;
    }
    .nav-left {
      justify-content: space-between;
      gap: 1rem;
    }
    .nav-right {
      justify-content: space-between;
    }
    .main-content {
      padding: 1rem;
    }
  }
</style>
