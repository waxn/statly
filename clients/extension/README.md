# Statly browser extension (Chromium, Manifest V3)

Tracks per-site time, focus, navigations, and input **counts** (key/click/scroll
— never content) and uploads per-minute aggregates to your Statly server.

Written in plain ES-module JavaScript so it **loads unpacked with no build step**.

## Install (developer / unpacked)

1. Open `chrome://extensions`, enable **Developer mode**.
2. **Load unpacked** → select this `clients/extension/` folder.
3. Click the Statly toolbar icon → **Settings**, set your **Server URL** and a
   **device API key** (create the device + key in the Statly dashboard).
4. Browse. Aggregates upload every minute; the popup shows pending uploads.

## What it collects

| Toggle | Data |
|--------|------|
| Time, focus & navigations per site | `site_usage`: active seconds, focus count, navigations per domain |
| Key/click/scroll counts per site | `input`: counts only, `context: "site:<domain>"` |

Never collected: which keys are pressed, page content, form data, URLs beyond
the hostname. Your dashboard can also disable metrics for this device
server-side (polled each rollup).

## Files

- `manifest.json` — MV3 manifest.
- `src/background.js` — service worker: tab/focus time, rollup, upload.
- `src/content.js` — per-page input counters (counts only).
- `src/lib/statly.js` — config, local queue, uploader (mirrors the shared contract).
- `src/options.*` — settings (server, key, toggles).
- `src/popup.*` — status + pause.

## Notes

- MV3 service workers are ephemeral; accumulators are kept in
  `chrome.storage.session`, so at most the current sub-minute window is lost on
  suspension.
- A Firefox (WebExtension) port is mostly a manifest + `browser.*` polyfill
  change; the logic is shared.
