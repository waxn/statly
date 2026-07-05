<script lang="ts">
  type Item = { name: string; value: number };

  let {
    items,
    format = (v: number) => String(v),
    emptyText = "No data yet.",
  }: {
    items: Item[];
    format?: (v: number) => string;
    emptyText?: string;
  } = $props();

  const max = $derived(Math.max(1, ...items.map((i) => i.value)));
</script>

{#if items.length === 0}
  <div class="empty">{emptyText}</div>
{:else}
  <ul class="bars">
    {#each items as item}
      <li>
        <span class="name" title={item.name}>{item.name}</span>
        <span class="track">
          <span class="fill" style="width: {Math.max(2, (item.value / max) * 100)}%"></span>
        </span>
        <span class="val">{format(item.value)}</span>
      </li>
    {/each}
  </ul>
{/if}

<style>
  .bars {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: 0.55rem;
  }
  li {
    display: grid;
    grid-template-columns: minmax(80px, 1fr) 2.2fr auto;
    align-items: center;
    gap: 0.75rem;
  }
  .name {
    color: var(--text-secondary);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-size: 0.9rem;
  }
  .track {
    background: var(--surface-0);
    border-radius: 6px;
    height: 14px;
    overflow: hidden;
  }
  .fill {
    display: block;
    height: 100%;
    background: var(--accent);
    border-radius: 6px;
    transition: width 0.3s ease;
  }
  li:hover .fill {
    filter: brightness(1.1);
  }
  .val {
    font-variant-numeric: tabular-nums;
    font-size: 0.85rem;
    color: var(--text-primary);
    font-weight: 600;
    min-width: 3.5rem;
    text-align: right;
  }
  .empty {
    padding: 1.5rem;
    text-align: center;
    color: var(--text-muted);
  }
</style>
