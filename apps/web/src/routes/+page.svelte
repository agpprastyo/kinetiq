<script lang="ts">
  import { onMount, onDestroy } from "svelte";
  import { ArrowRight, Check, Copy, ExternalLink, Play, Terminal } from "lucide-svelte";

  const GITHUB_URL = "https://github.com/agpprastyo/kinetiq";

  interface StreamEvent {
    time: string;
    name: string;
    meta: string;
  }

  let copiedCompose = $state(false);
  let copiedDocker = $state(false);
  let copiedCta = $state(false);
  let sdkTab = $state<"node" | "go" | "curl">("node");
  let timeRange = $state<"1h" | "24h" | "7d" | "30d">("7d");
  let testEventSent = $state(false);
  let eventsPerMin = $state(12480);

  let streamEvents = $state<StreamEvent[]>([
    { time: "09:42:11", name: "page_view", meta: "/pricing" },
    { time: "09:42:11", name: "signup_completed", meta: "plan=pro" },
    { time: "09:42:12", name: "checkout_started", meta: "cart=3" },
    { time: "09:42:12", name: "api_key_created", meta: "web-prod" },
    { time: "09:42:13", name: "page_view", meta: "/docs/docker" },
    { time: "09:42:14", name: "funnel_step", meta: "step=2/3" }
  ]);

  const samplePool: Omit<StreamEvent, "time">[] = [
    { name: "page_view", meta: "/docs/postgres" },
    { name: "funnel_converted", meta: "step=3/3" },
    { name: "session_started", meta: "ap-southeast-1" },
    { name: "signup_completed", meta: "plan=team" },
    { name: "checkout_started", meta: "cart=2" }
  ];

  let streamInterval: ReturnType<typeof setInterval> | null = null;
  let poolIdx = 0;

  onMount(() => {
    streamInterval = setInterval(() => {
      const now = new Date();
      const time = now.toTimeString().slice(0, 8);
      const next = samplePool[poolIdx % samplePool.length];
      poolIdx += 1;
      streamEvents = [{ time, ...next }, ...streamEvents.slice(0, 5)];
      eventsPerMin = 12460 + Math.floor(Math.random() * 60);
    }, 2600);
  });

  onDestroy(() => {
    if (streamInterval) clearInterval(streamInterval);
  });

  const composeYaml = `services:
  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: kinetiq
      POSTGRES_DB: kinetiq
    ports: ["5432:5432"]

  redis:
    image: redis:7-alpine
    ports: ["6379:6379"]`;

  const sdkSnippets: Record<"node" | "go" | "curl", string> = {
    node: `import { Kinetiq } from "@kinetiq/sdk";

const k = new Kinetiq({
  host: "https://analytics.acme.dev",
  project: "acme-web",
});

await k.track("signup_completed", {
  plan: "pro",
  seats: 12,
});`,
    go: `client := kinetiq.New(kinetiq.Config{
  Host:    "https://analytics.acme.dev",
  Project: "acme-web",
})

err := client.Track(ctx, "signup_completed", map[string]any{
  "plan":  "pro",
  "seats": 12,
})`,
    curl: `curl -X POST https://analytics.acme.dev/api/v1/events \\
  -H "Content-Type: application/json" \\
  -H "X-Project-Key: acme-web" \\
  -d '{
    "event": "signup_completed",
    "properties": { "plan": "pro", "seats": 12 }
  }'`
  };

  const rangeMetrics: Record<
    "1h" | "24h" | "7d" | "30d",
    { total: string; people: string; bars: number[] }
  > = {
    "1h": {
      total: "18,420",
      people: "1,294",
      bars: [34, 48, 42, 65, 58, 72, 69, 80, 76, 88, 84, 92, 78, 85, 91, 74, 82, 89, 94, 88]
    },
    "24h": {
      total: "342,110",
      people: "14,820",
      bars: [40, 52, 46, 61, 55, 70, 68, 79, 85, 81, 90, 94, 72, 64, 78, 83, 88, 76, 91, 95]
    },
    "7d": {
      total: "2,418,902",
      people: "84,271",
      bars: [44, 58, 51, 66, 60, 74, 71, 83, 79, 89, 86, 96, 78, 82, 88, 91, 84, 90, 93, 97]
    },
    "30d": {
      total: "9,842,105",
      people: "291,040",
      bars: [38, 49, 54, 62, 68, 73, 77, 81, 86, 88, 93, 98, 84, 87, 90, 92, 89, 94, 96, 99]
    }
  };

  const currentRange = $derived(rangeMetrics[timeRange]);

  async function copyText(text: string, target: "compose" | "docker" | "cta") {
    try {
      await navigator.clipboard.writeText(text);
    } catch {
      // Clipboard API may be unavailable in non-HTTPS contexts
    }
    if (target === "compose") {
      copiedCompose = true;
      setTimeout(() => (copiedCompose = false), 1800);
    } else if (target === "docker") {
      copiedDocker = true;
      setTimeout(() => (copiedDocker = false), 1800);
    } else {
      copiedCta = true;
      setTimeout(() => (copiedCta = false), 1800);
    }
  }

  function triggerTestEvent() {
    testEventSent = true;
    const now = new Date();
    streamEvents = [
      {
        time: now.toTimeString().slice(0, 8),
        name: "signup_completed",
        meta: "plan=pro"
      },
      ...streamEvents.slice(0, 5)
    ];
    setTimeout(() => {
      testEventSent = false;
    }, 2200);
  }
</script>

<svelte:head>
  <title>Kinetiq — Self-Hosted Product Analytics</title>
  <meta
    name="description"
    content="Analytics you can docker compose up. Events go straight into your own PostgreSQL and Redis stack. Apache 2.0 licensed."
  />
  <link rel="preconnect" href="https://fonts.googleapis.com" />
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin="anonymous" />
  <link
    href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&family=JetBrains+Mono:wght@400;500;600&display=swap"
    rel="stylesheet"
  />
</svelte:head>

<div class="graphite-page">
  <!-- Navbar -->
  <header class="sticky top-0 z-50 border-b border-[#DCD8CC] bg-[#F2F1ED]/95 backdrop-blur-sm">
    <div class="mx-auto flex max-w-[1200px] items-center justify-between px-6 py-3.5">
      <a href="/" class="flex items-center gap-2.5 text-[16px] font-semibold tracking-tight text-[#14140F]">
        <span class="inline-block h-2.5 w-2.5 bg-[#D9431B]"></span>
        <span>Kinetiq</span>
      </a>

      <nav class="hidden items-center gap-8 text-[13px] font-medium text-[#6B685E] md:flex">
        <a href="#architecture" class="transition hover:text-[#14140F]">Architecture</a>
        <a href="#telemetry" class="transition hover:text-[#14140F]">Telemetry</a>
        <a href="#quickstart" class="transition hover:text-[#14140F]">Quickstart</a>
        <a
          href="{GITHUB_URL}#readme"
          target="_blank"
          rel="noopener noreferrer"
          class="transition hover:text-[#14140F]"
        >
          Docs
        </a>
      </nav>

      <div class="flex items-center gap-4">
        <a
          href={GITHUB_URL}
          target="_blank"
          rel="noopener noreferrer"
          class="mono hidden items-center gap-1.5 text-[12px] text-[#6B685E] transition hover:text-[#14140F] sm:inline-flex"
        >
          <span>agpprastyo/kinetiq</span>
          <ExternalLink class="h-3 w-3" />
        </a>
        <a
          href="#quickstart"
          class="inline-flex items-center gap-1.5 bg-[#D9431B] px-3.5 py-1.5 text-[13px] font-medium text-white transition hover:bg-[#B33512]"
        >
          <span>Deploy</span>
        </a>
      </div>
    </div>
  </header>

  <!-- Hero: Asymmetric Editorial Grid -->
  <section class="border-b border-[#DCD8CC] bg-[#F2F1ED]">
    <div class="mx-auto grid max-w-[1200px] lg:grid-cols-12">
      <!-- Left Editorial Column -->
      <div class="px-6 py-16 lg:col-span-7 lg:border-r lg:border-[#DCD8CC] lg:py-24 lg:pr-12">
        <h1 class="text-[46px] leading-[1.02] font-semibold tracking-[-0.035em] text-[#14140F] sm:text-[64px]">
          Analytics you can
          <span class="mono block text-[#D9431B]">docker compose.</span>
        </h1>

        <p class="mt-6 max-w-[500px] text-[16px] leading-[1.6] text-[#6B685E]">
          Events go straight into your own PostgreSQL and Redis stack. No hosted middleman, no
          per-event billing, no data leaving your network.
        </p>

        <div class="mt-8 flex flex-wrap items-center gap-3">
          <a
            href="#quickstart"
            class="inline-flex items-center gap-2 bg-[#D9431B] px-5 py-2.5 text-[13.5px] font-medium text-white transition hover:bg-[#B33512]"
          >
            <span>60-Second Quickstart</span>
            <ArrowRight class="h-4 w-4" />
          </a>
          <a
            href={GITHUB_URL}
            target="_blank"
            rel="noopener noreferrer"
            class="inline-flex items-center gap-2 border border-[#14140F]/20 bg-[#FBFAF6] px-5 py-2.5 text-[13.5px] font-medium text-[#14140F] transition hover:border-[#14140F]"
          >
            <span>Source on GitHub</span>
            <ExternalLink class="h-3.5 w-3.5 text-[#6B685E]" />
          </a>
        </div>

        <div class="mono mt-10 grid grid-cols-3 border-t border-[#DCD8CC] pt-5 text-[11.5px]">
          <div>
            <div class="text-[#8A867B]">RUNTIME</div>
            <div class="mt-1 font-medium text-[#14140F]">Go 1.26 + Fiber</div>
          </div>
          <div>
            <div class="text-[#8A867B]">STORAGE</div>
            <div class="mt-1 font-medium text-[#14140F]">PostgreSQL 16 + Redis 7</div>
          </div>
          <div>
            <div class="text-[#8A867B]">LICENSE</div>
            <div class="mt-1 font-medium text-[#14140F]">Apache 2.0</div>
          </div>
        </div>
      </div>

      <!-- Right Live Stream Column -->
      <div class="flex flex-col justify-between bg-[#FBFAF6] px-6 py-12 lg:col-span-5 lg:px-8 lg:py-16">
        <div>
          <div class="flex items-center justify-between border-b border-[#DCD8CC] pb-3">
            <div class="mono flex items-center gap-2 text-[11.5px] font-medium text-[#14140F]">
              <span class="h-2 w-2 animate-pulse bg-[#D9431B]"></span>
              <span>LIVE INGEST · ACME-WEB</span>
            </div>
            <span class="mono text-[11.5px] text-[#6B685E]">
              {eventsPerMin.toLocaleString()} evt/min
            </span>
          </div>

          <div class="divide-y divide-[#DCD8CC]/70">
            {#each streamEvents as ev, i (ev.time + ev.name + i)}
              <div class="mono flex items-center justify-between py-3 text-[11.5px]">
                <div class="flex items-center gap-3">
                  <span class="text-[#8A867B]">{ev.time}</span>
                  <span class="font-medium text-[#14140F]">{ev.name}</span>
                </div>
                <span class="text-[#6B685E]">{ev.meta}</span>
              </div>
            {/each}
          </div>
        </div>

        <div class="mt-8 border border-[#DCD8CC] bg-[#F2F1ED] px-3.5 py-2.5">
          <div class="flex items-center justify-between">
            <code class="mono truncate text-[12px] text-[#14140F]">$ docker compose up -d</code>
            <button
              type="button"
              onclick={() => copyText("docker compose up -d", "docker")}
              class="mono ml-2 inline-flex shrink-0 cursor-pointer items-center gap-1 px-2 py-0.5 text-[11px] text-[#6B685E] transition hover:text-[#14140F]"
            >
              {#if copiedDocker}
                <Check class="h-3 w-3 text-[#D9431B]" />
                <span>copied</span>
              {:else}
                <Copy class="h-3 w-3" />
                <span>copy</span>
              {/if}
            </button>
          </div>
        </div>
      </div>
    </div>
  </section>

  <!-- 01 / Architecture & Stack -->
  <section id="architecture" class="border-b border-[#DCD8CC] bg-[#FBFAF6]">
    <div class="mx-auto max-w-[1200px] px-6 py-16 lg:py-20">
      <div class="grid gap-10 lg:grid-cols-12">
        <div class="lg:col-span-5">
          <h2 class="text-[32px] leading-[1.12] font-semibold tracking-[-0.025em] text-[#14140F] sm:text-[40px]">
            Go + Fiber, PostgreSQL, and Redis.
          </h2>
          <p class="mt-4 text-[15px] leading-[1.6] text-[#6B685E]">
            High-throughput ingestion API built with Go and Fiber, backed by Redis queue and
            PostgreSQL storage, paired with a SvelteKit dashboard.
          </p>

          <dl class="mt-8 divide-y divide-[#DCD8CC] border-t border-b border-[#DCD8CC]">
            <div class="flex items-center justify-between py-3">
              <dt class="text-[12.5px] text-[#6B685E]">Ingest API</dt>
              <dd class="mono text-[13px] font-medium text-[#14140F]">Go 1.26 · :8080</dd>
            </div>
            <div class="flex items-center justify-between py-3">
              <dt class="text-[12.5px] text-[#6B685E]">Queue</dt>
              <dd class="mono text-[13px] font-medium text-[#14140F]">Redis 7 · :6379</dd>
            </div>
            <div class="flex items-center justify-between py-3">
              <dt class="text-[12.5px] text-[#6B685E]">Storage</dt>
              <dd class="mono text-[13px] font-medium text-[#14140F]">PostgreSQL 16 · :5432</dd>
            </div>
            <div class="flex items-center justify-between py-3">
              <dt class="text-[12.5px] text-[#6B685E]">Dashboard</dt>
              <dd class="mono text-[13px] font-medium text-[#14140F]">SvelteKit · :3000</dd>
            </div>
          </dl>
        </div>

        <div class="lg:col-span-7">
          <div class="border border-[#DCD8CC] bg-[#F2F1ED]">
            <div class="flex items-center justify-between border-b border-[#DCD8CC] px-4 py-2.5">
              <span class="mono text-[11.5px] text-[#6B685E]">docker-compose.yml</span>
              <button
                type="button"
                onclick={() => copyText(composeYaml, "compose")}
                class="mono inline-flex cursor-pointer items-center gap-1.5 px-2 py-0.5 text-[11px] text-[#6B685E] transition hover:text-[#14140F]"
              >
                {#if copiedCompose}
                  <Check class="h-3 w-3 text-[#D9431B]" />
                  <span>copied</span>
                {:else}
                  <Copy class="h-3 w-3" />
                  <span>copy</span>
                {/if}
              </button>
            </div>
            <pre class="mono overflow-x-auto p-5 text-[12px] leading-[1.7] text-[#14140F]"><span class="text-[#B33512]">services:</span>
  <span class="text-[#B33512]">postgres:</span>
    <span class="text-[#B33512]">image:</span> <span class="text-[#2F6F4E]">postgres:16-alpine</span>
    <span class="text-[#B33512]">environment:</span>
      <span class="text-[#B33512]">POSTGRES_USER:</span> <span class="text-[#2F6F4E]">kinetiq</span>
      <span class="text-[#B33512]">POSTGRES_DB:</span> <span class="text-[#2F6F4E]">kinetiq</span>
    <span class="text-[#B33512]">ports:</span> [<span class="text-[#2F6F4E]">"5432:5432"</span>]

  <span class="text-[#B33512]">redis:</span>
    <span class="text-[#B33512]">image:</span> <span class="text-[#2F6F4E]">redis:7-alpine</span>
    <span class="text-[#B33512]">ports:</span> [<span class="text-[#2F6F4E]">"6379:6379"</span>]</pre>
          </div>
        </div>
      </div>
    </div>
  </section>

  <!-- 02 / Precision Telemetry Instrument -->
  <section id="telemetry" class="border-b border-[#DCD8CC] bg-[#F2F1ED] py-16 lg:py-20">
    <div class="mx-auto max-w-[1200px] px-6">
      <div class="flex flex-wrap items-end justify-between gap-4 border-b border-[#DCD8CC] pb-4">
        <div>
          <h2 class="text-[28px] font-semibold tracking-[-0.02em] text-[#14140F]">
            Activity Over Time · acme-web
          </h2>
        </div>

        <div class="flex items-center border border-[#DCD8CC] bg-[#FBFAF6]">
          {#each ["1h", "24h", "7d", "30d"] as range (range)}
            <button
              type="button"
              onclick={() => (timeRange = range as "1h" | "24h" | "7d" | "30d")}
              class="mono cursor-pointer border-r border-[#DCD8CC] px-3 py-1.5 text-[11.5px] last:border-r-0 transition {timeRange === range
                ? 'bg-[#14140F] font-medium text-white'
                : 'text-[#6B685E] hover:text-[#14140F]'}"
            >
              {range}
            </button>
          {/each}
        </div>
      </div>

      <div class="grid border-x border-b border-[#DCD8CC] bg-[#FBFAF6] lg:grid-cols-12">
        <div class="border-b border-[#DCD8CC] p-6 lg:col-span-4 lg:border-r lg:border-b-0">
          <div class="space-y-6">
            <div>
              <div class="mono text-[11px] text-[#8A867B]">RECORDED EVENTS ({timeRange})</div>
              <div class="mt-1 text-[32px] font-semibold tracking-tight text-[#14140F]">
                {currentRange.total}
              </div>
            </div>
            <div class="border-t border-[#DCD8CC] pt-5">
              <div class="mono text-[11px] text-[#8A867B]">ACTIVE PEOPLE</div>
              <div class="mt-1 text-[32px] font-semibold tracking-tight text-[#14140F]">
                {currentRange.people}
              </div>
            </div>
            <div class="border-t border-[#DCD8CC] pt-5">
              <div class="mono text-[11px] text-[#8A867B]">TOP ACTION</div>
              <div class="mono mt-1 text-[20px] font-medium text-[#D9431B]">page_view</div>
            </div>
          </div>
        </div>

        <div class="p-6 lg:col-span-8">
          <div class="mb-4 flex items-center justify-between">
            <span class="mono text-[11px] text-[#6B685E]">THROUGHPUT / BUCKET</span>
            <span class="mono text-[11px] text-[#8A867B]">{timeRange} window</span>
          </div>
          <div class="relative flex gap-3">
            <div class="mono flex h-44 flex-col justify-between text-[10px] text-[#8A867B]">
              <span>500k</span>
              <span>250k</span>
              <span>0</span>
            </div>
            <div class="relative flex-1">
              <div class="pointer-events-none absolute inset-0 flex flex-col justify-between">
                <div class="h-px w-full bg-[#DCD8CC]"></div>
                <div class="h-px w-full bg-[#DCD8CC]"></div>
                <div class="h-px w-full bg-[#DCD8CC]"></div>
              </div>
              <div class="relative flex h-44 items-end justify-between gap-1.5">
                {#each currentRange.bars as height, idx (idx)}
                  <div
                    class="w-full max-w-[6px] bg-[#D9431B] transition-all duration-300 hover:bg-[#14140F]"
                    style="height: {height}%"
                  ></div>
                {/each}
              </div>
            </div>
          </div>
          <div class="mono mt-2.5 flex justify-between pl-9 text-[10px] text-[#8A867B]">
            <span>Nov 21</span>
            <span>Nov 23</span>
            <span>Nov 25</span>
            <span>Nov 27</span>
          </div>
        </div>
      </div>
    </div>
  </section>

  <!-- 03 / Quickstart & SDK -->
  <section id="quickstart" class="border-b border-[#DCD8CC] bg-[#FBFAF6] py-16 lg:py-20">
    <div class="mx-auto max-w-[1200px] px-6">
      <h2 class="text-[32px] font-semibold tracking-[-0.025em] text-[#14140F]">
        From zero to first event.
      </h2>

      <div class="mt-10 grid gap-8 lg:grid-cols-12">
        <div class="divide-y divide-[#DCD8CC] border-t border-b border-[#DCD8CC] lg:col-span-5">
          <div class="py-5">
            <div class="mono text-[11px] text-[#8A867B]">STEP 01</div>
            <div class="mt-1 text-[16px] font-semibold text-[#14140F]">Start PostgreSQL &amp; Redis</div>
            <code class="mono mt-2 block text-[12px] text-[#D9431B]">docker compose up -d</code>
          </div>
          <div class="py-5">
            <div class="mono text-[11px] text-[#8A867B]">STEP 02</div>
            <div class="mt-1 text-[16px] font-semibold text-[#14140F]">Send an event</div>
            <code class="mono mt-2 block text-[12px] text-[#D9431B]">k.track("signup_completed")</code>
          </div>
          <div class="py-5">
            <div class="mono text-[11px] text-[#8A867B]">STEP 03</div>
            <div class="mt-1 text-[16px] font-semibold text-[#14140F]">Open the dashboard</div>
            <code class="mono mt-2 block text-[12px] text-[#D9431B]">http://localhost:3000</code>
          </div>
        </div>

        <div class="border border-[#DCD8CC] bg-[#F2F1ED] lg:col-span-7">
          <div class="flex items-center justify-between border-b border-[#DCD8CC] px-4 py-2.5">
            <div class="flex items-center gap-1">
              {#each ["node", "go", "curl"] as tab (tab)}
                <button
                  type="button"
                  onclick={() => (sdkTab = tab as "node" | "go" | "curl")}
                  class="mono cursor-pointer px-2.5 py-1 text-[11.5px] transition {sdkTab === tab
                    ? 'bg-[#14140F] font-medium text-white'
                    : 'text-[#6B685E] hover:text-[#14140F]'}"
                >
                  {tab}
                </button>
              {/each}
            </div>

            <button
              type="button"
              onclick={triggerTestEvent}
              class="inline-flex cursor-pointer items-center gap-1.5 bg-[#D9431B] px-3 py-1 text-[11.5px] font-medium text-white transition hover:bg-[#B33512]"
            >
              {#if testEventSent}
                <Check class="h-3 w-3" />
                <span>Event sent</span>
              {:else}
                <Play class="h-3 w-3" />
                <span>Send test event</span>
              {/if}
            </button>
          </div>

          <pre class="mono overflow-x-auto p-5 text-[12.5px] leading-[1.65] text-[#14140F]">{sdkSnippets[sdkTab]}</pre>
        </div>
      </div>
    </div>
  </section>

  <!-- Vermillion CTA Band -->
  <section class="bg-[#D9431B] py-16 text-white">
    <div class="mx-auto flex max-w-[1200px] flex-wrap items-center justify-between gap-8 px-6">
      <div>
        <h2 class="text-[34px] leading-[1.1] font-semibold tracking-[-0.025em] sm:text-[44px]">
          Ship it to your own server.
        </h2>
        <p class="mt-3 max-w-[500px] text-[15px] text-white/85">
          Self-hostable, Apache 2.0 licensed, and built for speed with Go, PostgreSQL, and Redis.
        </p>
      </div>

      <div class="flex flex-wrap items-center gap-3">
        <div class="flex items-center gap-2 bg-[#14140F]/25 px-4 py-2.5">
          <Terminal class="h-4 w-4 text-white/80" />
          <code class="mono text-[13px] text-white">$ docker compose up -d</code>
          <button
            type="button"
            onclick={() => copyText("docker compose up -d", "cta")}
            class="mono ml-2 inline-flex cursor-pointer items-center gap-1 px-2 py-0.5 text-[11px] text-white/80 transition hover:text-white"
          >
            {#if copiedCta}
              <Check class="h-3 w-3" />
              <span>copied</span>
            {:else}
              <Copy class="h-3 w-3" />
              <span>copy</span>
            {/if}
          </button>
        </div>

        <a
          href={GITHUB_URL}
          target="_blank"
          rel="noopener noreferrer"
          class="inline-flex items-center gap-2 bg-[#FBFAF6] px-5 py-2.5 text-[13.5px] font-medium text-[#14140F] transition hover:bg-white"
        >
          <span>View on GitHub</span>
          <ArrowRight class="h-4 w-4" />
        </a>
      </div>
    </div>
  </section>

  <!-- Light Footer -->
  <footer class="bg-[#F2F1ED] py-10 text-[#14140F]">
    <div class="mx-auto flex max-w-[1200px] flex-wrap items-center justify-between gap-4 px-6">
      <div class="mono text-[11.5px] text-[#6B685E]">
        © 2026 Kinetiq · Apache 2.0 licensed ·
        <a href={GITHUB_URL} target="_blank" rel="noopener noreferrer" class="underline hover:text-[#14140F]">
          agpprastyo/kinetiq
        </a>
      </div>
      <div class="mono flex items-center gap-6 text-[11.5px] text-[#6B685E]">
        <a href="#architecture" class="hover:text-[#14140F]">Architecture</a>
        <a href="#telemetry" class="hover:text-[#14140F]">Telemetry</a>
        <a href="#quickstart" class="hover:text-[#14140F]">Quickstart</a>
      </div>
    </div>
  </footer>
</div>

<style>
  .graphite-page {
    font-family: "Inter", -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
    background-color: #f2f1ed;
    color: #14140f;
  }

  .mono {
    font-family: "JetBrains Mono", ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  }
</style>
