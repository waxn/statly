<script lang="ts">
  import { api, type Device } from "$lib/api";
  import { fmtDateTime } from "$lib/format";

  const METRICS: Record<string, { key: string; label: string }[]> = {
    linux: [
      { key: "input", label: "Input counts" },
      { key: "app_usage", label: "App usage" },
      { key: "system", label: "CPU / RAM" },
      { key: "power", label: "Battery" },
      { key: "network", label: "Network" },
      { key: "session", label: "Lock / unlock" },
      { key: "media", label: "Media" },
      { key: "bluetooth", label: "Bluetooth" },
    ],
    extension: [
      { key: "site_usage", label: "Site time" },
      { key: "input", label: "Input counts" },
    ],
  };

  let devices = $state<Device[]>([]);
  let error = $state("");
  let newName = $state("");
  let newKind = $state("linux");
  let creating = $state(false);
  let revealedKey = $state<{ id: string; key: string } | null>(null);

  async function load() {
    error = "";
    try {
      devices = await api.devices();
    } catch (e) {
      error = e instanceof Error ? e.message : "Failed to load devices";
    }
  }
  load();

  async function create(e: Event) {
    e.preventDefault();
    if (!newName.trim()) return;
    creating = true;
    try {
      await api.createDevice(newName.trim(), newKind);
      newName = "";
      await load();
    } catch (e) {
      error = e instanceof Error ? e.message : "Failed to create device";
    } finally {
      creating = false;
    }
  }

  async function rotate(d: Device) {
    try {
      const { api_key } = await api.rotateKey(d.id);
      revealedKey = { id: d.id, key: api_key };
      await load();
    } catch (e) {
      error = e instanceof Error ? e.message : "Failed to create key";
    }
  }

  async function remove(d: Device) {
    if (!confirm(`Delete "${d.name}" and all its data? This cannot be undone.`)) return;
    try {
      await api.deleteDevice(d.id);
      await load();
    } catch (e) {
      error = e instanceof Error ? e.message : "Failed to delete device";
    }
  }

  function metricsFor(kind: string) {
    return METRICS[kind] ?? METRICS.linux;
  }
  function enabled(d: Device, key: string): boolean {
    return d.config?.[key] !== false;
  }
  async function toggle(d: Device, key: string) {
    const cfg = { ...(d.config ?? {}) };
    cfg[key] = !enabled(d, key);
    d.config = cfg; // optimistic
    try {
      await api.setConfig(d.id, cfg);
    } catch (e) {
      error = e instanceof Error ? e.message : "Failed to save config";
      await load();
    }
  }

  async function copyKey(key: string) {
    try {
      await navigator.clipboard.writeText(key);
    } catch {}
  }
</script>

<h1>Devices</h1>

{#if error}<div class="error card">{error}</div>{/if}

<form class="card create" onsubmit={create}>
  <input placeholder="Device name (e.g. Arch laptop)" bind:value={newName} />
  <select bind:value={newKind}>
    <option value="linux">Linux</option>
    <option value="extension">Browser extension</option>
  </select>
  <button class="btn" type="submit" disabled={creating}>Add device</button>
</form>

{#if devices.length === 0}
  <div class="empty card">No devices yet. Add one above, then create an API key for it.</div>
{/if}

<div class="list">
  {#each devices as d (d.id)}
    <div class="card device">
      <div class="drow">
        <div>
          <div class="dname">{d.name}</div>
          <div class="dmeta">
            {d.kind} ·
            {#if d.last_seen_at}last seen {fmtDateTime(d.last_seen_at)}{:else}never seen{/if} ·
            {d.has_api_key ? "key set" : "no key"}
          </div>
        </div>
        <div class="dactions">
          <button class="btn secondary" onclick={() => rotate(d)}>
            {d.has_api_key ? "Regenerate key" : "Create key"}
          </button>
          <button class="btn danger" onclick={() => remove(d)}>Delete</button>
        </div>
      </div>

      {#if revealedKey && revealedKey.id === d.id}
        <div class="keybox">
          <span class="klabel">Copy this key now — it won't be shown again:</span>
          <code>{revealedKey.key}</code>
          <button class="btn secondary" onclick={() => copyKey(revealedKey!.key)}>Copy</button>
        </div>
      {/if}

      <div class="toggles">
        {#each metricsFor(d.kind) as m}
          <label class="toggle">
            <input type="checkbox" checked={enabled(d, m.key)} onchange={() => toggle(d, m.key)} />
            {m.label}
          </label>
        {/each}
      </div>
    </div>
  {/each}
</div>

<style>
  h1 {
    font-size: 1.5rem;
    margin: 0 0 1.25rem;
  }
  .create {
    display: flex;
    gap: 0.6rem;
    padding: 1rem;
    margin-bottom: 1.25rem;
  }
  .create input {
    flex: 1;
  }
  .list {
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }
  .device {
    padding: 1.1rem 1.25rem;
  }
  .drow {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 1rem;
    flex-wrap: wrap;
  }
  .dname {
    font-weight: 700;
    font-size: 1.05rem;
  }
  .dmeta {
    color: var(--text-muted);
    font-size: 0.85rem;
    margin-top: 0.15rem;
  }
  .dactions {
    display: flex;
    gap: 0.5rem;
  }
  .keybox {
    margin-top: 0.9rem;
    padding: 0.75rem 0.9rem;
    background: var(--surface-0);
    border: 1px solid var(--border-strong);
    border-radius: 8px;
    display: flex;
    align-items: center;
    gap: 0.75rem;
    flex-wrap: wrap;
  }
  .klabel {
    color: var(--text-secondary);
    font-size: 0.82rem;
  }
  .keybox code {
    font-family: ui-monospace, monospace;
    background: var(--surface-2);
    padding: 0.3rem 0.5rem;
    border-radius: 6px;
    word-break: break-all;
    flex: 1;
  }
  .toggles {
    margin-top: 1rem;
    display: flex;
    flex-wrap: wrap;
    gap: 0.4rem 1.1rem;
    padding-top: 0.9rem;
    border-top: 1px solid var(--border);
  }
  .toggle {
    display: inline-flex;
    align-items: center;
    gap: 0.4rem;
    font-size: 0.88rem;
    color: var(--text-secondary);
  }
  .toggle input {
    accent-color: var(--accent);
    width: 1rem;
    height: 1rem;
  }
  .error {
    padding: 0.9rem 1.1rem;
    color: var(--danger);
    margin-bottom: 1rem;
  }
  .empty {
    padding: 1.5rem;
    text-align: center;
    color: var(--text-muted);
    margin-bottom: 1rem;
  }
</style>
