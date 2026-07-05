// Shared helpers for the Statly extension: config access, the local upload
// queue (chrome.storage-backed), and the ingest uploader. Mirrors the contract
// in shared/ts/types.ts (client kind "extension").

export const SCHEMA_VERSION = 1;

/** Default metric toggles. Keys match the server's device-config keys. */
export const DEFAULT_TOGGLES = {
  site_usage: true, // time + focus + navigations per domain
  input: true, // key/click/scroll COUNTS per domain (never content)
};

const CONFIG_KEYS = {
  serverUrl: "",
  apiKey: "",
  toggles: DEFAULT_TOGGLES,
  paused: false,
};

/** getConfig returns the stored config merged with defaults. */
export async function getConfig() {
  const stored = await chrome.storage.local.get(Object.keys(CONFIG_KEYS));
  return {
    ...CONFIG_KEYS,
    ...stored,
    toggles: { ...DEFAULT_TOGGLES, ...(stored.toggles || {}) },
  };
}

/** setConfig persists a partial config update. */
export async function setConfig(partial) {
  await chrome.storage.local.set(partial);
}

const QUEUE_KEY = "queue";

/** enqueue appends a serialized batch to the local upload queue. */
export async function enqueue(batch) {
  const { [QUEUE_KEY]: queue = [] } = await chrome.storage.local.get(QUEUE_KEY);
  queue.push(batch);
  // Cap the queue so a long outage can't grow storage without bound.
  while (queue.length > 5000) queue.shift();
  await chrome.storage.local.set({ [QUEUE_KEY]: queue });
}

/** drainQueue uploads pending batches; successful ones are removed. */
export async function drainQueue() {
  const cfg = await getConfig();
  if (!cfg.serverUrl || !cfg.apiKey) return { uploaded: 0, pending: 0 };

  const { [QUEUE_KEY]: queue = [] } = await chrome.storage.local.get(QUEUE_KEY);
  let uploaded = 0;
  const remaining = [];
  for (const batch of queue) {
    const result = await uploadBatch(cfg, batch);
    if (result === "ok" || result === "drop") {
      if (result === "ok") uploaded++;
      continue; // remove from queue
    }
    remaining.push(batch); // retry later
  }
  await chrome.storage.local.set({ [QUEUE_KEY]: remaining });
  return { uploaded, pending: remaining.length };
}

/** uploadBatch POSTs one batch. Returns "ok" | "drop" | "retry". */
async function uploadBatch(cfg, batch) {
  try {
    const resp = await fetch(joinURL(cfg.serverUrl, "/api/v1/ingest"), {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${cfg.apiKey}`,
      },
      body: JSON.stringify(batch),
    });
    if (resp.ok) return "ok";
    if (resp.status >= 400 && resp.status < 500 && resp.status !== 401) {
      return "drop"; // malformed; will never succeed
    }
    return "retry";
  } catch {
    return "retry"; // network error
  }
}

/** fetchRemoteConfig returns the device's server-side toggles, or null. */
export async function fetchRemoteConfig(cfg) {
  if (!cfg.serverUrl || !cfg.apiKey) return null;
  try {
    const resp = await fetch(joinURL(cfg.serverUrl, "/api/v1/client/config"), {
      headers: { Authorization: `Bearer ${cfg.apiKey}` },
    });
    if (!resp.ok) return null;
    return await resp.json();
  } catch {
    return null;
  }
}

/** newBatch builds a contract-shaped batch envelope. */
export function newBatch(metrics) {
  return {
    schema_version: SCHEMA_VERSION,
    batch_id: crypto.randomUUID(),
    client: { kind: "extension", version: chrome.runtime.getManifest().version },
    metrics,
  };
}

export function joinURL(base, path) {
  return base.replace(/\/+$/, "") + path;
}

/** domainOf extracts the registrable-ish host from a URL, or "" for non-web. */
export function domainOf(url) {
  try {
    const u = new URL(url);
    if (u.protocol !== "http:" && u.protocol !== "https:") return "";
    return u.hostname;
  } catch {
    return "";
  }
}
