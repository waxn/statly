<script lang="ts">
  import { fmtNumber } from "$lib/format";

  type Row = { x: string } & Record<string, number>;
  type Series = { key: string; label: string; color: string };

  let {
    data,
    series,
    xFormat = (x: string) => x,
    height = 260,
  }: {
    data: Row[];
    series: Series[];
    xFormat?: (x: string) => string;
    height?: number;
  } = $props();

  const W = 760;
  const pad = { l: 46, r: 14, t: 14, b: 26 };
  const innerW = W - pad.l - pad.r;

  let hoverIdx = $state<number | null>(null);
  let svgEl: SVGSVGElement;

  const innerH = $derived(height - pad.t - pad.b);
  const maxY = $derived(
    Math.max(
      1,
      ...data.flatMap((row) => series.map((s) => row[s.key] ?? 0)),
    ),
  );
  const n = $derived(data.length);

  function xPos(i: number): number {
    if (n <= 1) return pad.l + innerW / 2;
    return pad.l + (i / (n - 1)) * innerW;
  }
  function yPos(v: number): number {
    return pad.t + (1 - v / maxY) * innerH;
  }
  function linePath(s: Series): string {
    return data
      .map((row, i) => `${i === 0 ? "M" : "L"}${xPos(i).toFixed(1)},${yPos(row[s.key] ?? 0).toFixed(1)}`)
      .join(" ");
  }

  const yTicks = $derived.by(() => {
    const ticks = 4;
    return Array.from({ length: ticks + 1 }, (_, i) => (maxY / ticks) * i);
  });
  const xTicks = $derived.by(() => {
    if (n === 0) return [];
    const step = Math.max(1, Math.floor(n / 5));
    const out: number[] = [];
    for (let i = 0; i < n; i += step) out.push(i);
    return out;
  });

  function onMove(e: PointerEvent) {
    if (n === 0) return;
    const rect = svgEl.getBoundingClientRect();
    const px = ((e.clientX - rect.left) / rect.width) * W;
    const rel = (px - pad.l) / innerW;
    hoverIdx = Math.min(n - 1, Math.max(0, Math.round(rel * (n - 1))));
  }
</script>

<div class="wrap">
  {#if n === 0}
    <div class="empty">No data in this range.</div>
  {:else}
    <svg
      bind:this={svgEl}
      viewBox="0 0 {W} {height}"
      preserveAspectRatio="none"
      role="img"
      aria-label="Time series chart"
      onpointermove={onMove}
      onpointerleave={() => (hoverIdx = null)}
    >
      <!-- y grid + labels -->
      {#each yTicks as t}
        <line class="grid" x1={pad.l} x2={W - pad.r} y1={yPos(t)} y2={yPos(t)} />
        <text class="axis" x={pad.l - 8} y={yPos(t) + 3} text-anchor="end">{fmtNumber(t)}</text>
      {/each}
      <!-- x labels -->
      {#each xTicks as i}
        <text class="axis" x={xPos(i)} y={height - 8} text-anchor="middle">{xFormat(data[i].x)}</text>
      {/each}
      <!-- series lines -->
      {#each series as s}
        <path class="line" d={linePath(s)} style="stroke: {s.color}" />
      {/each}
      <!-- hover -->
      {#if hoverIdx !== null}
        <line class="crosshair" x1={xPos(hoverIdx)} x2={xPos(hoverIdx)} y1={pad.t} y2={height - pad.b} />
        {#each series as s}
          <circle cx={xPos(hoverIdx)} cy={yPos(data[hoverIdx][s.key] ?? 0)} r="3.5" style="fill: {s.color}" />
        {/each}
      {/if}
    </svg>

    {#if hoverIdx !== null}
      <div class="tooltip" style="left: {(xPos(hoverIdx) / W) * 100}%">
        <div class="tt-x">{xFormat(data[hoverIdx].x)}</div>
        {#each series as s}
          <div class="tt-row">
            <span class="swatch" style="background: {s.color}"></span>
            <span class="tt-label">{s.label}</span>
            <span class="tt-val">{fmtNumber(data[hoverIdx][s.key] ?? 0)}</span>
          </div>
        {/each}
      </div>
    {/if}

    <div class="legend">
      {#each series as s}
        <span class="leg"><span class="swatch" style="background: {s.color}"></span>{s.label}</span>
      {/each}
    </div>
  {/if}
</div>

<style>
  .wrap {
    position: relative;
    width: 100%;
  }
  svg {
    width: 100%;
    height: auto;
    display: block;
    touch-action: none;
  }
  .grid {
    stroke: var(--border);
    stroke-width: 1;
    vector-effect: non-scaling-stroke;
  }
  .axis {
    fill: var(--text-muted);
    font-size: 11px;
  }
  .line {
    fill: none;
    stroke-width: 2;
    vector-effect: non-scaling-stroke;
    stroke-linejoin: round;
    stroke-linecap: round;
  }
  .crosshair {
    stroke: var(--border-strong);
    stroke-width: 1;
    vector-effect: non-scaling-stroke;
  }
  .empty {
    padding: 2rem;
    text-align: center;
    color: var(--text-muted);
  }
  .tooltip {
    position: absolute;
    top: 0.25rem;
    transform: translateX(-50%);
    background: var(--surface-2);
    border: 1px solid var(--border-strong);
    border-radius: 8px;
    padding: 0.5rem 0.65rem;
    box-shadow: var(--shadow);
    pointer-events: none;
    font-size: 0.82rem;
    white-space: nowrap;
    z-index: 5;
  }
  .tt-x {
    color: var(--text-secondary);
    margin-bottom: 0.25rem;
    font-weight: 600;
  }
  .tt-row {
    display: flex;
    align-items: center;
    gap: 0.4rem;
  }
  .tt-val {
    margin-left: auto;
    font-variant-numeric: tabular-nums;
    font-weight: 600;
  }
  .legend {
    display: flex;
    gap: 1rem;
    margin-top: 0.5rem;
    flex-wrap: wrap;
  }
  .leg,
  .tt-label {
    color: var(--text-secondary);
    font-size: 0.82rem;
    display: inline-flex;
    align-items: center;
    gap: 0.4rem;
  }
  .swatch {
    width: 10px;
    height: 10px;
    border-radius: 3px;
    display: inline-block;
  }
</style>
