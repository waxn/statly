// Apply the saved theme override before first paint to avoid a flash.
// External (not inline) so it satisfies a strict self-only CSP.
try {
  var t = localStorage.getItem("statly-theme");
  if (t === "light" || t === "dark") document.documentElement.dataset.theme = t;
} catch (e) {}
