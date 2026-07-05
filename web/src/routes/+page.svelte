<script lang="ts">
  import { api, type Overview, type InputPoint, type NameSeconds } from "$lib/api";
  import StatTile from "$lib/components/StatTile.svelte";
  import LineChart from "$lib/components/LineChart.svelte";
  import BarChart from "$lib/components/BarChart.svelte";
  import { fmtDuration, fmtNumber, fmtTime, fmtDateTime } from "$lib/format";

  const RANGES = [
    { label: "24h", days: 1, bucket: 60 },
    { label: "7d", days: 7, bucket: 360 },
    { label: "30d", days: 30, bucket: 1440 },
  ];
  let rangeIdx = $state(0);

  let overview = $state<Overview | null>(null);
  let points = $state<InputPoint[]>([]);
  let apps = $state<NameSeconds[]>([]);
  let sites = $state<NameSeconds[]>([]);
  let error = $state("");

  async function load() {
    const r = RANGES[rangeIdx];
    error = "";
    try {
      [overview, points, apps, sites] = await Promise.all([
        api.overview(r.days),
        api.inputSeries(r.days, r.bucket),
        api.topApps(r.days),
        api.topSites(r.days),
      ]);
    } catch (e) {
      error = e instanceof Error ? e.message : "Failed to load";
    }
  }

  // Reload whenever the range changes.
  $effect(() => {
    rangeIdx;
    load();
  });

  const lineData = $derived(
    points.map((p) => ({ x: p.bucket, keys: p.keys, clicks: p.clicks, scrolls: p.scrolls })),
  );
  const lineSeries = [
    { key: "keys", label: "Keys", color: "var(--series-1)" },
    { key: "clicks", label: "Clicks", color: "var(--series-2)" },
    { key: "scrolls", label: "Scrolls", color: "var(--series-3)" },
  ];
  const xFmt = $derived(rangeIdx === 0 ? fmtTime : fmtDateTime);
</script>

<div class="head">
  <h1>Overview</h1>
  <div class="ranges">
    {#each RANGES as r, i}
      <button class="range" class:active={i === rangeIdx} onclick={() => (rangeIdx = i)}>{r.label}</button>
    {/each}
  </div>
</div>

{#if error}
  <div class="error card">{error}</div>
{/if}

<div class="tiles">
  <StatTile label="Keypresses" value={overview ? fmtNumber(overview.keys) : "—"} />
  <StatTile label="Clicks" value={overview ? fmtNumber(overview.clicks) : "—"} />
  <StatTile label="Screen time (apps)" value={overview ? fmtDuration(overview.app_seconds) : "—"} />
  <StatTile label="Web time" value={overview ? fmtDuration(overview.site_seconds) : "—"} />
  <StatTile label="Avg CPU" value={overview ? overview.avg_cpu.toFixed(0) + "%" : "—"} />
</div>

<section class="card panel">
  <h2>Input activity</h2>
  <LineChart data={lineData} series={lineSeries} xFormat={xFmt} />
</section>

<div class="two">
  <section class="card panel">
    <h2>Top apps</h2>
    <BarChart
      items={apps.map((a) => ({ name: a.name, value: a.seconds }))}
      format={fmtDuration}
      emptyText="No app usage yet — install the Linux agent."
    />
  </section>
  <section class="card panel">
    <h2>Top sites</h2>
    <BarChart
      items={sites.map((s) => ({ name: s.name, value: s.seconds }))}
      format={fmtDuration}
      emptyText="No web usage yet — install the browser extension."
    />
  </section>
</div>

<style>
  .head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 1.25rem;
  }
  h1 {
    font-size: 1.5rem;
    margin: 0;
  }
  h2 {
    font-size: 1rem;
    margin: 0 0 1rem;
    color: var(--text-secondary);
  }
  .ranges {
    display: flex;
    gap: 0.25rem;
    background: var(--surface-1);
    border: 1px solid var(--border);
    border-radius: 9px;
    padding: 0.2rem;
  }
  .range {
    background: transparent;
    border: 0;
    color: var(--text-secondary);
    padding: 0.3rem 0.7rem;
    border-radius: 7px;
    font-weight: 600;
  }
  .range.active {
    background: var(--accent);
    color: var(--accent-contrast);
  }
  .tiles {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
    gap: 0.85rem;
    margin-bottom: 1.25rem;
  }
  .panel {
    padding: 1.25rem 1.4rem;
    margin-bottom: 1.25rem;
  }
  .two {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 1.25rem;
  }
  @media (max-width: 720px) {
    .two {
      grid-template-columns: 1fr;
    }
  }
  .error {
    padding: 0.9rem 1.1rem;
    color: var(--danger);
    margin-bottom: 1rem;
  }
</style>
