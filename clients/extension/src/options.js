import { getConfig, setConfig } from "./lib/statly.js";

const $ = (id) => document.getElementById(id);

async function load() {
  const cfg = await getConfig();
  $("serverUrl").value = cfg.serverUrl || "";
  $("apiKey").value = cfg.apiKey || "";
  $("t_site_usage").checked = cfg.toggles.site_usage !== false;
  $("t_input").checked = cfg.toggles.input !== false;
}

async function save() {
  await setConfig({
    serverUrl: $("serverUrl").value.trim(),
    apiKey: $("apiKey").value.trim(),
    toggles: {
      site_usage: $("t_site_usage").checked,
      input: $("t_input").checked,
    },
  });
  const s = $("status");
  s.textContent = "Saved ✓";
  setTimeout(() => (s.textContent = ""), 2000);
}

$("save").addEventListener("click", save);
load();
