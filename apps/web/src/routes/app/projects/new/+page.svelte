<script lang="ts">
  import { api, type CreateProjectResponse } from "$lib/api";

  let name = $state("");
  let loading = $state(false);
  let error = $state("");
  let result = $state<CreateProjectResponse | null>(null);
  let copied = $state(false);

  async function handleSubmit(e: SubmitEvent) {
    e.preventDefault();
    error = "";
    if (!name.trim()) {
      error = "Project name cannot be empty";
      return;
    }

    loading = true;
    try {
      const res = await api.createProject(name.trim());
      result = res;
    } catch (err: any) {
      error = err.message || "Failed to create project.";
    } finally {
      loading = false;
    }
  }

  async function copyKey() {
    if (!result?.api_key) return;
    try {
      await navigator.clipboard.writeText(result.api_key);
      copied = true;
      setTimeout(() => {
        copied = false;
      }, 2500);
    } catch (e) {
      console.error("Clipboard copy failed", e);
    }
  }
</script>

<div class="create-container">
  <div class="header-nav">
    <a href="/app" class="back-link">← Back to Projects</a>
  </div>

  {#if !result}
    <div class="form-card card">
      <h2>Create New Project</h2>
      <p class="subtitle">Set up a new isolated analytics workspace and generate an ingestion key.</p>

      {#if error}
        <div class="alert-error" role="alert">
          {error}
        </div>
      {/if}

      <form onsubmit={handleSubmit} class="create-form">
        <div class="form-group">
          <label for="projectName">Project Name</label>
          <input
            id="projectName"
            type="text"
            bind:value={name}
            placeholder="e.g. Production Web App"
            class="input-field"
            required
            disabled={loading}
          />
        </div>

        <div class="form-actions">
          <a href="/app" class="btn btn-secondary">Cancel</a>
          <button type="submit" class="btn btn-primary" disabled={loading}>
            {#if loading}Creating...{:else}Create Project{/if}
          </button>
        </div>
      </form>
    </div>
  {:else}
    <div class="key-card card">
      <div class="success-badge">
        <span class="check-icon">✓</span>
        <h3>Project Created Successfully!</h3>
      </div>

      <p class="project-info">
        Project <strong>{result.project.name}</strong> is ready for ingestion.
      </p>

      <div class="alert-warning">
        <strong>⚠️ Crucial Security Notice:</strong>
        This API key will <strong>never</strong> be displayed again. Copy and store it securely in your environment variables.
      </div>

      <div class="key-display-group">
        <label for="rawKey">Ingestion API Key</label>
        <div class="key-input-wrapper">
          <input
            id="rawKey"
            type="text"
            readonly
            value={result.api_key}
            class="input-field font-mono key-input"
          />
          <button onclick={copyKey} class="btn btn-primary copy-btn">
            {#if copied}Copied!{:else}Copy Key{/if}
          </button>
        </div>
      </div>

      <div class="guide-snippet">
        <h4>cURL Ingestion Example</h4>
        <pre class="font-mono code-block"><code>curl -X POST http://localhost:8080/api/v1/ingest \
  -H "Authorization: Bearer {result.api_key}" \
  -H "Content-Type: application/json" \
  -d '&#123;
    "events": [
      &#123;
        "event_id": "evt_sample_01",
        "event_name": "page_view",
        "distinct_id": "usr_100",
        "occurred_at": "{new Date().toISOString()}",
        "properties": &#123; "path": "/pricing" &#125;
      &#125;
    ]
  &#125;'</code></pre>
      </div>

      <div class="card-footer">
        <a href="/app/projects/{result.project.id}" class="btn btn-primary">
          Go to Project Dashboard →
        </a>
      </div>
    </div>
  {/if}
</div>

<style>
  .create-container {
    max-width: 640px;
    margin: 0 auto;
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
  }

  .header-nav {
    display: flex;
  }

  .back-link {
    color: var(--text-muted);
    font-size: 0.875rem;
  }

  .back-link:hover {
    color: var(--text-main);
  }

  .form-card, .key-card {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
  }

  h2 {
    font-size: 1.5rem;
    font-weight: 700;
  }

  .subtitle {
    color: var(--text-muted);
    font-size: 0.875rem;
    margin-top: -0.5rem;
  }

  .create-form {
    display: flex;
    flex-direction: column;
    gap: 1.25rem;
  }

  .form-group {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }

  label {
    font-size: 0.875rem;
    font-weight: 500;
    color: var(--text-muted);
  }

  .form-actions {
    display: flex;
    justify-content: flex-end;
    gap: 0.75rem;
  }

  .success-badge {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    color: var(--success);
  }

  .check-icon {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 24px;
    height: 24px;
    border-radius: 50%;
    background-color: var(--success-subtle);
    font-weight: bold;
  }

  .project-info {
    font-size: 0.9375rem;
    color: var(--text-muted);
  }

  .key-display-group {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }

  .key-input-wrapper {
    display: flex;
    gap: 0.5rem;
  }

  .key-input {
    background-color: var(--bg-primary);
    font-size: 0.875rem;
    color: var(--text-main);
    border-color: var(--border-focus);
  }

  .copy-btn {
    white-space: nowrap;
    padding: 0 1.25rem;
  }

  .guide-snippet {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }

  .guide-snippet h4 {
    font-size: 0.8125rem;
    color: var(--text-dim);
    text-transform: uppercase;
    font-weight: 600;
  }

  .code-block {
    background-color: var(--bg-primary);
    border: 1px solid var(--border-color);
    border-radius: 6px;
    padding: 1rem;
    font-size: 0.75rem;
    color: var(--text-muted);
    overflow-x: auto;
  }

  .card-footer {
    display: flex;
    justify-content: flex-end;
    margin-top: 0.5rem;
  }

  .font-mono {
    font-family: var(--font-mono);
  }
</style>
