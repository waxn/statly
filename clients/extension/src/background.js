// Statly extension background service worker.
//
// Tracks per-domain foreground time, navigations, and input COUNTS (never
// content), rolls them into per-minute buckets, and uploads them to the
// configured Statly server. Accumulators live in chrome.storage.session so an
// MV3 service-worker suspension loses at most the current sub-minute window.

import {
  getConfig,
  enqueue,
  drainQueue,
  newBatch,
  domainOf,
  fetchRemoteConfig,
  DEFAULT_TOGGLES,
} from "./lib/statly.js";

const ROLLUP_ALARM = "statly-rollup";
const ROLLUP_MINUTES = 1;

chrome.runtime.onInstalled.addListener(() => {
  chrome.alarms.create(ROLLUP_ALARM, { periodInMinutes: ROLLUP_MINUTES });
});
chrome.runtime.onStartup.addListener(() => {
  chrome.alarms.create(ROLLUP_ALARM, { periodInMinutes: ROLLUP_MINUTES });
});

chrome.alarms.onAlarm.addListener((alarm) => {
  if (alarm.name === ROLLUP_ALARM) rollup().catch(console.error);
});

// ---- session-persisted accumulators ----

async function getState() {
  const { active = null, buckets = {} } = await chrome.storage.session.get([
    "active",
    "buckets",
  ]);
  return { active, buckets };
}
async function setState(s) {
  await chrome.storage.session.set(s);
}

function emptyBucket() {
  return { active_ms: 0, focus_count: 0, nav_count: 0, key: 0, click: 0, scroll: 0 };
}

// closeActive credits elapsed foreground time to the active domain.
function closeActive(state, now) {
  if (state.active && state.active.domain) {
    const b = (state.buckets[state.active.domain] ||= emptyBucket());
    b.active_ms += Math.max(0, now - state.active.since);
  }
}

async function switchActive(domain) {
  const now = Date.now();
  const state = await getState();
  closeActive(state, now);
  if (domain) {
    const b = (state.buckets[domain] ||= emptyBucket());
    if (!state.active || state.active.domain !== domain) b.focus_count += 1;
    state.active = { domain, since: now };
  } else {
    state.active = null;
  }
  await setState(state);
}

async function activeTabDomain() {
  const [tab] = await chrome.tabs.query({ active: true, lastFocusedWindow: true });
  return tab ? domainOf(tab.url || "") : "";
}

// ---- browser events ----

chrome.tabs.onActivated.addListener(async () => {
  if (await paused()) return;
  await switchActive(await activeTabDomain());
});

chrome.windows.onFocusChanged.addListener(async (winId) => {
  if (await paused()) return;
  if (winId === chrome.windows.WINDOW_ID_NONE) {
    await switchActive(""); // browser lost focus
  } else {
    await switchActive(await activeTabDomain());
  }
});

chrome.tabs.onUpdated.addListener(async (_tabId, info, tab) => {
  if (await paused()) return;
  if (!tab.active) return;
  if (info.status === "complete" || info.url) {
    const domain = domainOf(tab.url || "");
    if (domain) {
      const state = await getState();
      (state.buckets[domain] ||= emptyBucket()).nav_count += 1;
      await setState(state);
    }
    await switchActive(domain);
  }
});

// Input counts reported by content scripts.
chrome.runtime.onMessage.addListener((msg, sender, sendResponse) => {
  if (msg?.type !== "statly-counts") return;
  (async () => {
    if (await paused()) return;
    const domain = domainOf(sender.tab?.url || "");
    if (!domain) return;
    const state = await getState();
    const b = (state.buckets[domain] ||= emptyBucket());
    b.key += msg.key || 0;
    b.click += msg.click || 0;
    b.scroll += msg.scroll || 0;
    await setState(state);
  })().finally(() => sendResponse?.({ ok: true }));
  return true; // async response
});

async function paused() {
  return (await getConfig()).paused === true;
}

// ---- rollup ----

async function effectiveToggles(cfg) {
  const remote = await fetchRemoteConfig(cfg); // may be null
  const merged = { ...DEFAULT_TOGGLES, ...cfg.toggles };
  if (remote && typeof remote === "object") {
    for (const k of Object.keys(merged)) {
      if (remote[k] === false) merged[k] = false; // server can force-disable
    }
  }
  return merged;
}

async function rollup() {
  const cfg = await getConfig();
  if (cfg.paused) return;

  const now = Date.now();
  const state = await getState();
  closeActive(state, now);
  const buckets = state.buckets;

  // Reset accumulators; keep the active session running from now.
  const keepActive = state.active ? { domain: state.active.domain, since: now } : null;
  await setState({ active: keepActive, buckets: {} });

  const domains = Object.keys(buckets);
  if (domains.length === 0) return;

  const toggles = await effectiveToggles(cfg);
  const bucketStart = new Date(Math.floor(now / 60000) * 60000 - 60000).toISOString();
  const bucketSeconds = 60;

  const site_usage = [];
  const input = [];
  for (const domain of domains) {
    const b = buckets[domain];
    if (toggles.site_usage) {
      const activeSeconds = Math.round(b.active_ms / 1000);
      if (activeSeconds > 0 || b.focus_count > 0 || b.nav_count > 0) {
        site_usage.push({
          bucket_start: bucketStart,
          bucket_seconds: bucketSeconds,
          domain,
          active_seconds: activeSeconds,
          focus_count: b.focus_count,
          nav_count: b.nav_count,
        });
      }
    }
    if (toggles.input && (b.key || b.click || b.scroll)) {
      input.push({
        bucket_start: bucketStart,
        bucket_seconds: bucketSeconds,
        context: "site:" + domain,
        key_count: b.key,
        click_count: b.click,
        scroll_count: b.scroll,
      });
    }
  }

  const metrics = {};
  if (site_usage.length) metrics.site_usage = site_usage;
  if (input.length) metrics.input = input;
  if (Object.keys(metrics).length === 0) return;

  await enqueue(newBatch(metrics));
  await drainQueue();
}
