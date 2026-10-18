<script lang="ts">
  import { api, type CreateProjectResponse } from "$lib/api";
  import Button from "$lib/components/ui/Button.svelte";
  import Badge from "$lib/components/ui/Badge.svelte";
  import Card from "$lib/components/ui/Card.svelte";
  import {
    ArrowLeft,
    Check,
    Copy,
    KeyRound,
    Plus,
    AlertTriangle,
    Terminal,
    ArrowRight
  } from "lucide-svelte";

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

<div class="max-w-2xl mx-auto space-y-6">
  <!-- Back navigation -->
  <div>
    <a
      href="/app"
      class="inline-flex items-center gap-1.5 text-xs font-mono text-slate-500 hover:text-slate-300 transition-colors"
    >
      <ArrowLeft class="w-3.5 h-3.5" />
      Back to Projects
    </a>
  </div>

  {#if !result}
    <!-- Create Form Card -->
    <Card class="space-y-6">
      <div>
        <h2 class="text-xl font-bold tracking-tight text-white flex items-center gap-2">
          Create New Project
        </h2>
        <p class="text-xs text-slate-400 font-mono mt-1">
          Set up a new isolated telemetry workspace and generate an ingestion API key.
        </p>
      </div>

      {#if error}
        <div class="rounded-xl border border-rose-500/30 bg-rose-950/20 p-4 text-xs font-mono text-rose-300">
          {error}
        </div>
      {/if}

      <form onsubmit={handleSubmit} class="space-y-5">
        <div class="space-y-2">
          <label for="projectName" class="text-xs font-medium uppercase font-mono text-slate-300">
            Project Name
          </label>
          <input
            id="projectName"
            type="text"
            bind:value={name}
            placeholder="e.g. Production Web App"
            class="w-full px-3.5 py-2 rounded-lg bg-[#090a0f] border border-[#222736] text-sm text-white placeholder-slate-600 focus:outline-none focus:border-indigo-500 transition-colors"
            required
            disabled={loading}
          />
        </div>

        <div class="flex items-center justify-end gap-3 pt-2">
          <a href="/app">
            <Button variant="ghost" size="md">Cancel</Button>
          </a>
          <Button type="submit" variant="primary" size="md" loading={loading}>
            Create Project
          </Button>
        </div>
      </form>
    </Card>
  {:else}
    <!-- Key Created Card -->
    <Card class="space-y-6 border-indigo-500/30">
      <div class="flex items-center gap-3">
        <div class="w-10 h-10 rounded-full bg-emerald-950/60 border border-emerald-500/30 flex items-center justify-center text-emerald-400">
          <Check class="w-5 h-5" />
        </div>
        <div>
          <h3 class="text-lg font-bold text-white">Project Workspace Ready</h3>
          <p class="text-xs text-slate-400 font-mono mt-0.5">
            Workspace <strong>{result.project.name}</strong> created successfully.
          </p>
        </div>
      </div>

      <!-- Warning notice -->
      <div class="flex items-start gap-3 p-4 rounded-xl bg-amber-950/20 border border-amber-500/20 text-xs font-mono text-amber-300">
        <AlertTriangle class="w-4 h-4 text-amber-400 shrink-0 mt-0.5" />
        <div>
          <strong class="font-bold">Crucial Security Notice:</strong>
          This ingestion API key will never be shown again. Copy and store it securely in your environment variables.
        </div>
      </div>

      <!-- API Key Copy Input -->
      <div class="space-y-2">
        <label for="rawKey" class="text-xs font-medium uppercase font-mono text-slate-400 flex items-center gap-1.5">
          <KeyRound class="w-3.5 h-3.5 text-indigo-400" />
          Ingestion API Key
        </label>
        <div class="flex items-center gap-2">
          <input
            id="rawKey"
            type="text"
            readonly
            value={result.api_key}
            class="flex-1 px-3.5 py-2 rounded-lg bg-[#090a0f] border border-indigo-500/40 text-xs font-mono text-indigo-300 select-all focus:outline-none"
          />
          <Button variant="secondary" size="md" onclick={copyKey}>
            {#if copied}
              <Check class="w-3.5 h-3.5 text-emerald-400" />
              Copied!
            {:else}
              <Copy class="w-3.5 h-3.5" />
              Copy
            {/if}
          </Button>
        </div>
      </div>

      <!-- Code Snippet -->
      <div class="space-y-2">
        <span class="text-[11px] font-mono text-slate-500 flex items-center gap-1">
          <Terminal class="w-3 h-3 text-slate-400" />
          cURL Telemetry Test Snippet
        </span>
        <pre class="p-3.5 rounded-xl bg-[#090a0f] border border-[#222736] text-[11px] font-mono text-slate-300 overflow-x-auto leading-relaxed">curl -X POST http://localhost:8080/api/v1/ingest \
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
  &#125;'</pre>
      </div>

      <div class="pt-2 flex justify-end">
        <a href="/app/projects/{result.project.id}">
          <Button variant="primary" size="md">
            Go to Project Dashboard
            <ArrowRight class="w-4 h-4 ml-1" />
          </Button>
        </a>
      </div>
    </Card>
  {/if}
</div>
