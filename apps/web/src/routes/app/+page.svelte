<script lang="ts">
  import { onMount } from "svelte";
  import { api, type Project } from "$lib/api";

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

<div class="projects-container">
  <div class="header-section">
    <div>
      <h1>Projects</h1>
      <p class="subtitle">Select a project to inspect live analytics or configure ingestion</p>
    </div>
    <a href="/app/projects/new" class="btn btn-primary">
      + Create Project
    </a>
  </div>

  {#if loading}
    <div class="loading-state">
      <div class="spinner"></div>
      <p>Loading projects...</p>
    </div>
  {:else if error}
    <div class="alert-error">
      {error}
      <button onclick={loadProjects} class="btn btn-secondary btn-sm retry-btn">Retry</button>
    </div>
  {:else if projects.length === 0}
    <div class="empty-state card">
      <div class="empty-icon">📁</div>
      <h3>No projects yet</h3>
      <p>Get started by creating your first analytics project to receive an ingestion API key.</p>
      <a href="/app/projects/new" class="btn btn-primary">
        Create Your First Project
      </a>
    </div>
  {:else}
    <div class="projects-grid">
      {#each projects as project}
        <a href="/app/projects/{project.id}" class="project-card card">
          <div class="project-header">
            <h3>{project.name}</h3>
            <span class="badge badge-active">{project.status}</span>
          </div>
          <div class="project-meta">
            <span class="meta-label">ID:</span>
            <span class="meta-id font-mono">{project.id}</span>
          </div>
          <div class="project-footer">
            <span class="meta-date">Created {new Date(project.created_at).toLocaleDateString()}</span>
            <span class="view-link">View Dashboard →</span>
          </div>
        </a>
      {/each}
    </div>
  {/if}
</div>

<style>
  .projects-container {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
  }

  .header-section {
    display: flex;
    justify-content: space-between;
    align-items: center;
    flex-wrap: wrap;
    gap: 1rem;
  }

  h1 {
    font-size: 1.75rem;
    font-weight: 700;
  }

  .subtitle {
    color: var(--text-muted);
    font-size: 0.875rem;
    margin-top: 0.25rem;
  }

  .loading-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 4rem;
    gap: 1rem;
    color: var(--text-muted);
  }

  .spinner {
    width: 28px;
    height: 28px;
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

  .retry-btn {
    margin-left: 1rem;
  }

  .empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
    padding: 3.5rem 1.5rem;
    gap: 1rem;
    max-width: 500px;
    margin: 2rem auto;
  }

  .empty-icon {
    font-size: 3rem;
  }

  .empty-state p {
    color: var(--text-muted);
    font-size: 0.875rem;
  }

  .projects-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
    gap: 1.25rem;
  }

  .project-card {
    display: flex;
    flex-direction: column;
    gap: 1rem;
    text-decoration: none;
    color: inherit;
    transition: transform 0.15s ease, border-color 0.15s ease;
  }

  .project-card:hover {
    transform: translateY(-2px);
    border-color: var(--primary);
    text-decoration: none;
  }

  .project-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .project-header h3 {
    font-size: 1.125rem;
    font-weight: 600;
  }

  .project-meta {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
  }

  .meta-label {
    font-size: 0.75rem;
    color: var(--text-dim);
  }

  .meta-id {
    font-size: 0.75rem;
    color: var(--text-muted);
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .project-footer {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-top: auto;
    padding-top: 0.75rem;
    border-top: 1px solid var(--border-color);
  }

  .meta-date {
    font-size: 0.75rem;
    color: var(--text-dim);
  }

  .view-link {
    font-size: 0.8125rem;
    color: var(--primary);
    font-weight: 500;
  }

  .font-mono {
    font-family: var(--font-mono);
  }
</style>
