import { getConfig, setConfig } from "./lib/statly.js";

const $ = (id) => document.getElementById(id);

async function render() {
  const cfg = await getConfig();
  const { queue = [] } = await chrome.storage.local.get("queue");
  $("state").textContent = cfg.paused ? "Paused" : "Tracking";
  $("pending").textContent = String(queue.length);
  $("server").textContent = cfg.serverUrl ? new URL(cfg.serverUrl).host : "not set";
  $("toggle").textContent = cfg.paused ? "Resume" : "Pause";
}

$("toggle").addEventListener("click", async () => {
  const cfg = await getConfig();
  await setConfig({ paused: !cfg.paused });
  render();
});

$("options").addEventListener("click", (e) => {
  e.preventDefault();
  chrome.runtime.openOptionsPage();
});

render();
