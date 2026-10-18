<script lang="ts">
  import { onMount, onDestroy } from "svelte";
  import { page } from "$app/state";
  import { api, type Project } from "$lib/api";
  import { connectLiveStream, type LiveEvent } from "$lib/live-stream";
  import JsonViewer from "$lib/components/ui/JsonViewer.svelte";
  import Button from "$lib/components/ui/Button.svelte";
  import Badge from "$lib/components/ui/Badge.svelte";
  import Card from "$lib/components/ui/Card.svelte";
  import {
    Radio,
    Pause,
    Play,
    Trash2,
    Search,
    ChevronDown,
    ChevronRight,
    ArrowLeft
  } from "lucide-svelte";

  const projectId = page.params.projectId as string;

  let project = $state<Project | null>(null);
  let events = $state<LiveEvent[]>([]);
  let isPaused = $state(false);
  let filterText = $state("");
  let isConnected = $state(false);
  let disconnectFn: (() => void) | null = null;
  let expandedRows = $state<Record<string, boolean>>({});

  let filteredEvents = $derived(
    events.filter((e) =>
      filterText.trim() === ""
        ? true
        : e.name.toLowerCase().includes(filterText.toLowerCase()) ||
          (e.distinct_id && e.distinct_id.toLowerCase().includes(filterText.toLowerCase()))
    )
  );

  onMount(async () => {
    try {
      project = await api.getProject(projectId);
    } catch {
      // Non-blocking project info load
    }

    startStream();
  });

  onDestroy(() => {
    if (disconnectFn) {
      disconnectFn();
    }
  });

  function startStream() {
    if (disconnectFn) {
      disconnectFn();
    }
    isConnected = true;
    disconnectFn = connectLiveStream(projectId, (evt) => {
      if (!isPaused) {
        events = [evt, ...events.slice(0, 199)];
      }
    });
  }

  function togglePause() {
    isPaused = !isPaused;
  }

  function clearEvents() {
    events = [];
    expandedRows = {};
  }

  function toggleRow(id: string) {
    expandedRows[id] = !expandedRows[id];
  }
</script>

<div class="space-y-6">
  <!-- Top Navigation & Title Bar -->
  <div class="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between pb-2 border-b border-[var(--border-subtle)]">
    <div>
      <div class="flex items-center gap-2">
        <a
          href="/app/projects/{projectId}"
          class="inline-flex items-center gap-1.5 text-xs font-mono text-[var(--text-muted)] hover:text-[var(--text-primary)] transition-colors"
        >
          <ArrowLeft class="w-3.5 h-3.5" />
          Back to Analytics
        </a>
      </div>
      <h1 class="text-xl font-bold tracking-tight text-[var(--text-primary)] flex items-center gap-2 mt-1">
        Live Stream Tail
        {#if project}
          <span class="text-[var(--text-muted)] font-normal text-sm font-mono">— {project.name}</span>
        {/if}
      </h1>
      <p class="text-xs text-[var(--text-muted)] font-mono mt-0.5">
        Server-Sent Events (SSE) telemetry pipeline powered by Redis Pub/Sub
      </p>
    </div>

    <!-- Live Status Pill & Action Buttons -->
    <div class="flex items-center gap-2.5">
      <Badge variant={isPaused ? "amber" : "emerald"} pulse={!isPaused}>
        {isPaused ? "STREAM PAUSED" : "LIVE STREAMING"}
      </Badge>

      <Button
        variant="secondary"
        size="md"
        onclick={togglePause}
        title={isPaused ? "Resume event stream" : "Pause event stream"}
      >
        {#if isPaused}
          <Play class="w-3.5 h-3.5 text-emerald-500" />
          Resume
        {:else}
          <Pause class="w-3.5 h-3.5 text-amber-500" />
          Pause
        {/if}
      </Button>

      <Button
        variant="secondary"
        size="md"
        onclick={clearEvents}
        title="Clear event buffer"
      >
        <Trash2 class="w-3.5 h-3.5 text-[var(--text-muted)] hover:text-rose-500" />
        Clear
      </Button>
    </div>
  </div>

  <!-- Search Filter Toolbar -->
  <div class="flex items-center justify-between gap-4">
    <div class="relative flex-1 max-w-md">
      <Search class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-[var(--text-muted)]" />
      <input
        type="text"
        bind:value={filterText}
        placeholder="Filter by event name or distinct ID..."
        class="w-full pl-9 pr-4 py-2 rounded-lg bg-[var(--input-bg)] border border-[var(--input-border)] text-xs font-mono text-[var(--input-text)] placeholder-[var(--text-muted)] focus:outline-none focus:border-indigo-500 transition-colors"
      />
    </div>

    <div class="text-xs font-mono text-[var(--text-muted)]">
      Buffer: <span class="text-[var(--text-primary)] font-bold">{filteredEvents.length}</span> / {events.length}
    </div>
  </div>

  <!-- Live Feed Stream Table -->
  <Card class="p-0 overflow-hidden">
    {#if filteredEvents.length === 0}
      <div class="flex flex-col items-center justify-center py-20 text-center space-y-3">
        <div class="w-10 h-10 rounded-full bg-indigo-500/10 border border-indigo-500/20 flex items-center justify-center text-indigo-500">
          <Radio class="w-5 h-5 animate-pulse" />
        </div>
        <div>
          <h3 class="text-sm font-semibold text-[var(--text-primary)]">Listening for incoming events...</h3>
          <p class="text-xs text-[var(--text-muted)] font-mono mt-1 max-w-sm">
            Send an event using your API Key or client SDK to see it arrive in real time.
          </p>
        </div>
      </div>
    {:else}
      <div class="overflow-x-auto">
        <table class="w-full text-left text-xs font-mono">
          <thead class="border-b border-[var(--border-subtle)] bg-[var(--bg-canvas)] text-[11px] uppercase tracking-wider text-[var(--text-muted)]">
            <tr>
              <th class="w-8 px-4 py-3"></th>
              <th class="px-4 py-3">Timestamp</th>
              <th class="px-4 py-3">Event Name</th>
              <th class="px-4 py-3">Distinct ID</th>
              <th class="px-4 py-3">Payload Summary</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-[var(--border-subtle)]">
            {#each filteredEvents as evt, i (evt.event_id || evt.timestamp + evt.name + i)}
              {@const rowId = evt.event_id || `${evt.timestamp}-${i}`}
              {@const isExpanded = !!expandedRows[rowId]}
              <tr
                class="hover:bg-[var(--bg-surface-elevated)] transition-colors cursor-pointer select-none"
                onclick={() => toggleRow(rowId)}
              >
                <td class="px-4 py-2.5 text-[var(--text-muted)]">
                  {#if isExpanded}
                    <ChevronDown class="w-3.5 h-3.5 text-indigo-500" />
                  {:else}
                    <ChevronRight class="w-3.5 h-3.5" />
                  {/if}
                </td>
                <td class="whitespace-nowrap px-4 py-2.5 text-[var(--text-muted)]">
                  {new Date(evt.timestamp).toLocaleTimeString([], { hour12: false, hour: "2-digit", minute: "2-digit", second: "2-digit" })}
                </td>
                <td class="px-4 py-2.5">
                  <Badge variant="indigo">{evt.name}</Badge>
                </td>
                <td class="px-4 py-2.5 text-[var(--text-primary)]">
                  {evt.distinct_id || evt.user_id || "-"}
                </td>
                <td class="px-4 py-2.5 text-[var(--text-muted)] truncate max-w-md">
                  {JSON.stringify(evt.properties || {})}
                </td>
              </tr>

              {#if isExpanded}
                <tr class="bg-[var(--bg-canvas)] border-t border-[var(--border-subtle)]">
                  <td colspan="5" class="px-6 py-4">
                    <div class="p-3 rounded-lg bg-[var(--bg-surface)] border border-[var(--border-subtle)] space-y-2">
                      <div class="flex items-center justify-between text-[11px] text-[var(--text-muted)] pb-1 border-b border-[var(--border-subtle)]">
                        <span>Full Event Payload</span>
                        <span>Event ID: {evt.event_id || "-"}</span>
                      </div>
                      <JsonViewer
                        value={{
                          event_id: evt.event_id,
                          name: evt.name,
                          distinct_id: evt.distinct_id,
                          timestamp: evt.timestamp,
                          properties: evt.properties
                        }}
                      />
                    </div>
                  </td>
                </tr>
              {/if}
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  </Card>
</div>
