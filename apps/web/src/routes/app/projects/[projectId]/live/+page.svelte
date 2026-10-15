<script lang="ts">
  import { onMount, onDestroy } from "svelte";
  import { page } from "$app/state";
  import { api, type Project } from "$lib/api";
  import { connectLiveStream, type LiveEvent } from "$lib/live-stream";

  const projectId = page.params.projectId as string;

  let project = $state<Project | null>(null);
  let events = $state<LiveEvent[]>([]);
  let isPaused = $state(false);
  let filterText = $state("");
  let isConnected = $state(false);
  let disconnectFn: (() => void) | null = null;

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
        // Prepend new event, cap at 200 items in buffer
        events = [evt, ...events.slice(0, 199)];
      }
    });
  }

  function togglePause() {
    isPaused = !isPaused;
  }

  function clearEvents() {
    events = [];
  }
</script>

<div class="space-y-6">
  <!-- Header & Back Navigation -->
  <div class="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
    <div>
      <div class="flex items-center gap-3">
        <a
          href="/app/projects/{projectId}"
          class="text-sm font-medium text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200"
        >
          ← Back to Analytics
        </a>
      </div>
      <h1 class="mt-2 text-2xl font-bold tracking-tight text-slate-900 dark:text-white">
        Live Feed Tail {project ? `— ${project.name}` : ""}
      </h1>
      <p class="text-sm text-slate-500 dark:text-slate-400">
        Streaming real-time events via Server-Sent Events (SSE)
      </p>
    </div>

    <!-- Live Status Pill & Actions -->
    <div class="flex items-center gap-3">
      <div
        class="flex items-center gap-2 rounded-full px-3 py-1 text-xs font-semibold {isPaused
          ? 'bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-300'
          : 'bg-emerald-100 text-emerald-800 dark:bg-emerald-900/40 dark:text-emerald-300'}"
      >
        <span
          class="h-2 w-2 rounded-full {isPaused
            ? 'bg-amber-500'
            : 'animate-pulse bg-emerald-500'}"
        ></span>
        {isPaused ? "PAUSED" : "LIVE STREAMING"}
      </div>

      <button
        onclick={togglePause}
        class="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 shadow-sm hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
      >
        {isPaused ? "Resume Stream" : "Pause Stream"}
      </button>

      <button
        onclick={clearEvents}
        class="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 shadow-sm hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
      >
        Clear Log
      </button>
    </div>
  </div>

  <!-- Search Filter -->
  <div class="flex items-center gap-4">
    <div class="relative flex-1 max-w-md">
      <input
        type="text"
        bind:value={filterText}
        placeholder="Filter by event name or distinct ID..."
        class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 placeholder-slate-400 focus:border-indigo-500 focus:outline-none focus:ring-1 focus:ring-indigo-500 dark:border-slate-700 dark:bg-slate-900 dark:text-white"
      />
    </div>
    <span class="text-xs text-slate-500 dark:text-slate-400">
      Showing {filteredEvents.length} events
    </span>
  </div>

  <!-- Events Live Stream Table -->
  <div class="overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm dark:border-slate-800 dark:bg-slate-900">
    {#if filteredEvents.length === 0}
      <div class="flex flex-col items-center justify-center py-16 text-center">
        <div class="h-10 w-10 text-slate-400">⚡</div>
        <h3 class="mt-2 text-sm font-semibold text-slate-900 dark:text-white">
          Waiting for live events...
        </h3>
        <p class="mt-1 max-w-sm text-xs text-slate-500 dark:text-slate-400">
          Trigger an event via API Key or client SDK to see it arrive here in real time.
        </p>
      </div>
    {:else}
      <div class="overflow-x-auto">
        <table class="w-full text-left text-xs text-slate-600 dark:text-slate-300">
          <thead class="border-b border-slate-200 bg-slate-50 text-[11px] uppercase tracking-wider text-slate-500 dark:border-slate-800 dark:bg-slate-800/50 dark:text-slate-400">
            <tr>
              <th class="px-4 py-3">Timestamp</th>
              <th class="px-4 py-3">Event Name</th>
              <th class="px-4 py-3">Distinct ID</th>
              <th class="px-4 py-3">Properties</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100 font-mono dark:divide-slate-800">
            {#each filteredEvents as evt (evt.event_id || evt.timestamp + evt.name)}
              <tr class="transition-colors hover:bg-slate-50 dark:hover:bg-slate-800/40">
                <td class="whitespace-nowrap px-4 py-2.5 text-slate-500 dark:text-slate-400">
                  {new Date(evt.timestamp).toLocaleTimeString()}
                </td>
                <td class="px-4 py-2.5">
                  <span class="inline-flex rounded-md bg-indigo-50 px-2 py-0.5 font-medium text-indigo-700 dark:bg-indigo-950 dark:text-indigo-300">
                    {evt.name}
                  </span>
                </td>
                <td class="px-4 py-2.5 text-slate-700 dark:text-slate-300">
                  {evt.distinct_id || evt.user_id || "-"}
                </td>
                <td class="max-w-md truncate px-4 py-2.5 text-slate-500 dark:text-slate-400">
                  {JSON.stringify(evt.properties || {})}
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  </div>
</div>
