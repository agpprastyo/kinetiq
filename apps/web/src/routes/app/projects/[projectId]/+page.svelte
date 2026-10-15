<script lang="ts">
  import { onMount } from "svelte";
  import { page } from "$app/state";
  import {
    api,
    type Project,
    type SummaryData,
    type TopEventItem,
    type VolumeData,
    type VolumePoint,
    type FunnelData,
  } from "$lib/api";

  const projectId = page.params.projectId as string;

  let project = $state<Project | null>(null);
  let summary = $state<SummaryData | null>(null);
  let topEvents = $state<TopEventItem[]>([]);
  let volume = $state<VolumeData | null>(null);
  let funnel = $state<FunnelData | null>(null);

  let selectedRange = $state("24h");
  let funnelStep1 = $state("page_view");
  let funnelStep2 = $state("signup");
  let funnelStep3 = $state("");

  let loading = $state(true);
  let error = $state("");

  function getDateRange(range: string): { from: string; to: string } {
    const to = new Date();
    const from = new Date();
    if (range === "1h") {
      from.setHours(to.getHours() - 1);
    } else if (range === "24h") {
      from.setHours(to.getHours() - 24);
    } else if (range === "7d") {
      from.setDate(to.getDate() - 7);
    } else if (range === "30d") {
      from.setDate(to.getDate() - 30);
    }
    return {
      from: from.toISOString(),
      to: to.toISOString(),
    };
  }

  async function loadData() {
    loading = true;
    error = "";
    const { from, to } = getDateRange(selectedRange);

    try {
      const [projData, sumData, topData, volData] = await Promise.all([
        project ? Promise.resolve(project) : api.getProject(projectId),
        api.getSummary(projectId, from, to).catch(() => ({ total_events: 0, unique_distinct_ids: 0 })),
        api.getTopEvents(projectId, from, to).catch(() => []),
        api.getVolume(projectId, from, to, selectedRange === "1h" ? "minute" : "hour").catch(() => ({ interval: "hour", points: [] })),
      ]);

      project = projData;
      summary = sumData;
      topEvents = Array.isArray(topData) ? topData : (topData && Array.isArray((topData as any).items) ? (topData as any).items : []);
      volume = volData;

      // Calculate funnel
      const steps = [funnelStep1.trim(), funnelStep2.trim()];
      if (funnelStep3.trim()) {
        steps.push(funnelStep3.trim());
      }
      if (steps.filter(Boolean).length >= 2) {
        funnel = await api.getFunnel(projectId, from, to, steps).catch(() => null);
      } else {
        funnel = null;
      }
    } catch (err: any) {
      error = err.message || "Failed to load project analytics.";
    } finally {
      loading = false;
    }
  }

  function handleRangeChange(e: Event) {
    selectedRange = (e.target as HTMLSelectElement).value;
    loadData();
  }

  function handleFunnelSubmit(e: SubmitEvent) {
    e.preventDefault();
    loadData();
  }

  onMount(() => {
    loadData();
  });
</script>

<div class="dashboard-container">
  <div class="top-bar">
    <div class="project-title-area">
      <div class="back-link">
        <a href="/app">← All Projects</a>
      </div>
      <div class="heading-row">
        <h1>{project ? project.name : "Loading project..."}</h1>
        {#if project}
          <span class="badge badge-active">{project.status}</span>
        {/if}
      </div>
      <p class="project-id-sub font-mono">ID: {projectId}</p>
    </div>

    <div class="controls-area">
      <div class="range-selector">
        <label for="dateRange">Time Range:</label>
        <select id="dateRange" value={selectedRange} onchange={handleRangeChange} class="input-field range-select">
          <option value="1h">Last 1 hour</option>
          <option value="24h">Last 24 hours</option>
          <option value="7d">Last 7 days</option>
          <option value="30d">Last 30 days</option>
        </select>
      </div>

      <a href="/app/projects/{projectId}/live" class="btn btn-secondary" title="View live event stream">
        ⚡ Live Feed
      </a>

      <button onclick={loadData} class="btn btn-secondary" disabled={loading} title="Refresh data">
        🔄 Refresh
      </button>
    </div>
  </div>

  <div class="freshness-banner">
    <span class="info-icon">ℹ️</span>
    <span>Analytics queries are cached for up to 45 seconds via Redis for real-time efficiency.</span>
  </div>

  {#if error}
    <div class="alert-error" role="alert">
      {error}
      <button onclick={loadData} class="btn btn-secondary btn-sm retry-btn">Retry</button>
    </div>
  {/if}

  <!-- KPI Overview Cards -->
  <div class="kpi-grid">
    <div class="kpi-card card">
      <div class="kpi-label">Total Events Ingested</div>
      <div class="kpi-value">
        {summary ? summary.total_events.toLocaleString() : "..."}
      </div>
      <div class="kpi-sub">Within selected window</div>
    </div>

    <div class="kpi-card card">
      <div class="kpi-label">Unique Distinct Users / Devices</div>
      <div class="kpi-value">
        {summary ? summary.unique_distinct_ids.toLocaleString() : "..."}
      </div>
      <div class="kpi-sub">Unique distinct_id count</div>
    </div>

    <div class="kpi-card card">
      <div class="kpi-label">Top Event Recorded</div>
      <div class="kpi-value font-mono">
        {topEvents.length > 0 ? topEvents[0].event_name : "None"}
      </div>
      <div class="kpi-sub">
        {topEvents.length > 0 ? `${topEvents[0].count.toLocaleString()} occurrences` : "No data"}
      </div>
    </div>
  </div>

  <!-- Event Volume Chart Section -->
  <div class="chart-section card">
    <div class="section-header">
      <div>
        <h3>Event Volume Activity</h3>
        <p class="section-sub">Events grouped by time bucket</p>
      </div>
    </div>

    {#if !volume || volume.points.length === 0}
      <div class="empty-chart">
        <p>No event activity recorded in this time range.</p>
      </div>
    {:else}
      {@const maxCount = Math.max(...volume.points.map((p: VolumePoint) => p.count), 1)}
      <div class="bars-container">
        {#each volume.points as pt}
          {@const heightPct = Math.round((pt.count / maxCount) * 100)}
          <div class="bar-col">
            <div class="bar-value">{pt.count}</div>
            <div class="bar-track">
              <div class="bar-fill" style="height: {heightPct}%;"></div>
            </div>
            <div class="bar-label font-mono">
              {new Date(pt.timestamp || (pt as any).bucket).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })}
            </div>
          </div>
        {/each}
      </div>
    {/if}
  </div>

  <!-- Bottom Grid: Top Events & Funnel -->
  <div class="bottom-grid">
    <!-- Top Events Table -->
    <div class="card event-table-card">
      <div class="section-header">
        <div>
          <h3>Top Events</h3>
          <p class="section-sub">Most frequent event occurrences</p>
        </div>
      </div>

      {#if topEvents.length === 0}
        <div class="empty-state-small">
          <p>No events recorded yet.</p>
        </div>
      {:else}
        {@const totalTop = topEvents.reduce((acc, curr) => acc + curr.count, 0) || 1}
        <div class="table-wrapper">
          <table class="data-table">
            <thead>
              <tr>
                <th>Event Name</th>
                <th class="text-right">Count</th>
                <th class="text-right">Share</th>
              </tr>
            </thead>
            <tbody>
              {#each topEvents as evt}
                <tr>
                  <td class="font-mono">{evt.event_name}</td>
                  <td class="text-right font-mono">{evt.count.toLocaleString()}</td>
                  <td class="text-right font-mono text-muted">
                    {((evt.count / totalTop) * 100).toFixed(1)}%
                  </td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      {/if}
    </div>

    <!-- Funnel Conversion Section -->
    <div class="card funnel-card">
      <div class="section-header">
        <div>
          <h3>Conversion Funnel</h3>
          <p class="section-sub">Sequential step progression per distinct_id</p>
        </div>
      </div>

      <form onsubmit={handleFunnelSubmit} class="funnel-form">
        <div class="funnel-inputs">
          <div class="step-input">
            <label for="step1">Step 1</label>
            <input
              id="step1"
              type="text"
              bind:value={funnelStep1}
              placeholder="e.g. page_view"
              class="input-field font-mono"
              required
            />
          </div>
          <div class="step-input">
            <label for="step2">Step 2</label>
            <input
              id="step2"
              type="text"
              bind:value={funnelStep2}
              placeholder="e.g. signup"
              class="input-field font-mono"
              required
            />
          </div>
          <div class="step-input">
            <label for="step3">Step 3 (Optional)</label>
            <input
              id="step3"
              type="text"
              bind:value={funnelStep3}
              placeholder="e.g. purchase"
              class="input-field font-mono"
            />
          </div>
        </div>
        <button type="submit" class="btn btn-secondary btn-sm calculate-btn" disabled={loading}>
          Calculate Funnel
        </button>
      </form>

      {#if !funnel || funnel.steps.length === 0}
        <div class="empty-state-small">
          <p>Configure event steps above to analyze conversion rates.</p>
        </div>
      {:else}
        <div class="funnel-visualizer">
          {#each funnel.steps as st}
            <div class="funnel-step-row">
              <div class="step-badge-col">
                <span class="step-num">Step {st.step}</span>
                <span class="step-name font-mono">{st.event_name}</span>
              </div>
              <div class="step-bar-col">
                <div class="step-progress-track">
                  <div
                    class="step-progress-fill"
                    style="width: {st.conversion_rate}%;"
                  ></div>
                </div>
              </div>
              <div class="step-stat-col text-right">
                <span class="step-count font-mono">{st.count} users</span>
                <span class="step-pct font-mono">({st.conversion_rate.toFixed(1)}%)</span>
              </div>
            </div>
          {/each}
        </div>
      {/if}
    </div>
  </div>
</div>

<style>
  .dashboard-container {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
  }

  .top-bar {
    display: flex;
    justify-content: space-between;
    align-items: flex-end;
    flex-wrap: wrap;
    gap: 1rem;
  }

  .back-link a {
    color: var(--text-dim);
    font-size: 0.8125rem;
  }

  .heading-row {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    margin-top: 0.25rem;
  }

  h1 {
    font-size: 1.75rem;
    font-weight: 700;
  }

  .project-id-sub {
    font-size: 0.75rem;
    color: var(--text-dim);
    margin-top: 0.25rem;
  }

  .controls-area {
    display: flex;
    align-items: center;
    gap: 0.75rem;
  }

  .range-selector {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .range-selector label {
    font-size: 0.8125rem;
    color: var(--text-muted);
  }

  .range-select {
    padding: 0.4rem 0.6rem;
    font-size: 0.8125rem;
    width: auto;
  }

  .freshness-banner {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.5rem 0.75rem;
    background-color: var(--bg-surface);
    border: 1px solid var(--border-color);
    border-radius: 6px;
    font-size: 0.75rem;
    color: var(--text-dim);
  }

  .retry-btn {
    margin-left: 1rem;
  }

  .kpi-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
    gap: 1.25rem;
  }

  .kpi-card {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }

  .kpi-label {
    font-size: 0.8125rem;
    color: var(--text-muted);
    font-weight: 500;
  }

  .kpi-value {
    font-size: 2rem;
    font-weight: 700;
    color: var(--text-main);
  }

  .kpi-sub {
    font-size: 0.75rem;
    color: var(--text-dim);
  }

  .chart-section {
    display: flex;
    flex-direction: column;
    gap: 1.25rem;
  }

  .section-header h3 {
    font-size: 1.125rem;
    font-weight: 600;
  }

  .section-sub {
    font-size: 0.8125rem;
    color: var(--text-dim);
  }

  .empty-chart, .empty-state-small {
    padding: 3rem 1rem;
    text-align: center;
    color: var(--text-dim);
    font-size: 0.875rem;
  }

  .bars-container {
    display: flex;
    align-items: flex-end;
    gap: 0.75rem;
    height: 180px;
    padding: 1rem 0;
    overflow-x: auto;
  }

  .bar-col {
    display: flex;
    flex-direction: column;
    align-items: center;
    height: 100%;
    min-width: 48px;
    flex: 1;
  }

  .bar-value {
    font-size: 0.6875rem;
    color: var(--text-dim);
    margin-bottom: 0.25rem;
  }

  .bar-track {
    flex: 1;
    width: 100%;
    max-width: 36px;
    background-color: var(--bg-surface-hover);
    border-radius: 4px;
    display: flex;
    align-items: flex-end;
    overflow: hidden;
  }

  .bar-fill {
    width: 100%;
    background: linear-gradient(180deg, var(--primary) 0%, rgba(59, 130, 246, 0.4) 100%);
    border-radius: 4px 4px 0 0;
    transition: height 0.3s ease;
  }

  .bar-label {
    font-size: 0.6875rem;
    color: var(--text-dim);
    margin-top: 0.5rem;
    white-space: nowrap;
  }

  .bottom-grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 1.25rem;
  }

  @media (max-width: 900px) {
    .bottom-grid {
      grid-template-columns: 1fr;
    }
  }

  .table-wrapper {
    overflow-x: auto;
  }

  .data-table {
    width: 100%;
    border-collapse: collapse;
    font-size: 0.875rem;
  }

  .data-table th, .data-table td {
    padding: 0.625rem 0.75rem;
    border-bottom: 1px solid var(--border-color);
  }

  .data-table th {
    color: var(--text-dim);
    font-weight: 500;
    text-align: left;
    font-size: 0.75rem;
    text-transform: uppercase;
  }

  .text-right {
    text-align: right;
  }

  .text-muted {
    color: var(--text-dim);
  }

  .funnel-card {
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }

  .funnel-form {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
    background-color: var(--bg-primary);
    padding: 0.75rem;
    border-radius: 6px;
    border: 1px solid var(--border-color);
  }

  .funnel-inputs {
    display: grid;
    grid-template-columns: 1fr 1fr 1fr;
    gap: 0.5rem;
  }

  @media (max-width: 600px) {
    .funnel-inputs {
      grid-template-columns: 1fr;
    }
  }

  .step-input label {
    font-size: 0.6875rem;
    color: var(--text-dim);
    text-transform: uppercase;
    font-weight: 600;
  }

  .calculate-btn {
    align-self: flex-end;
  }

  .funnel-visualizer {
    display: flex;
    flex-direction: column;
    gap: 0.875rem;
    padding-top: 0.5rem;
  }

  .funnel-step-row {
    display: grid;
    grid-template-columns: 140px 1fr 120px;
    align-items: center;
    gap: 0.75rem;
  }

  .step-badge-col {
    display: flex;
    flex-direction: column;
  }

  .step-num {
    font-size: 0.6875rem;
    color: var(--text-dim);
    text-transform: uppercase;
    font-weight: 600;
  }

  .step-name {
    font-size: 0.8125rem;
    color: var(--text-main);
  }

  .step-progress-track {
    height: 12px;
    background-color: var(--bg-surface-hover);
    border-radius: 6px;
    overflow: hidden;
  }

  .step-progress-fill {
    height: 100%;
    background-color: var(--primary);
    border-radius: 6px;
    transition: width 0.3s ease;
  }

  .step-stat-col {
    display: flex;
    flex-direction: column;
  }

  .step-count {
    font-size: 0.8125rem;
    color: var(--text-main);
  }

  .step-pct {
    font-size: 0.6875rem;
    color: var(--text-dim);
  }

  .font-mono {
    font-family: var(--font-mono);
  }
</style>
