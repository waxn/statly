// Statly content script. Counts key presses, clicks, and scroll gestures on the
// page and reports the COUNTS to the background worker. It never reads which
// keys were pressed or any page content.

(() => {
  let key = 0;
  let click = 0;
  let scroll = 0;
  let scrollPending = false;

  document.addEventListener("keydown", () => { key++; }, { passive: true, capture: true });
  document.addEventListener("click", () => { click++; }, { passive: true, capture: true });
  document.addEventListener(
    "wheel",
    () => {
      // Coalesce a stream of wheel events into discrete scroll "ticks".
      if (!scrollPending) {
        scrollPending = true;
        setTimeout(() => { scroll++; scrollPending = false; }, 120);
      }
    },
    { passive: true, capture: true }
  );

  function flush() {
    if (key === 0 && click === 0 && scroll === 0) return;
    const payload = { type: "statly-counts", key, click, scroll };
    key = click = scroll = 0;
    try {
      chrome.runtime.sendMessage(payload);
    } catch {
      // Extension context invalidated (reload/update); counters reset anyway.
    }
  }

  // Report periodically and when the page is hidden/unloaded.
  setInterval(flush, 5000);
  document.addEventListener("visibilitychange", () => {
    if (document.visibilityState === "hidden") flush();
  });
  window.addEventListener("pagehide", flush);
})();
