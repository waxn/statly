import adapter from "@sveltejs/adapter-static";
import { vitePreprocess } from "@sveltejs/vite-plugin-svelte";

/** @type {import('@sveltejs/kit').Config} */
const config = {
  preprocess: vitePreprocess(),
  kit: {
    // SPA: the Go server embeds `build/` and serves index.html for any route.
    adapter: adapter({ fallback: "index.html" }),
    // Strict, self-only CSP injected as a <meta> tag. Hash mode adds hashes for
    // SvelteKit's own inline bootstrap script so no 'unsafe-inline' is needed.
    csp: {
      mode: "hash",
      directives: {
        "default-src": ["self"],
        "script-src": ["self"],
        "style-src": ["self", "unsafe-inline"],
        "img-src": ["self", "data:"],
        "object-src": ["none"],
        "base-uri": ["self"],
        "frame-ancestors": ["none"],
      },
    },
  },
};

export default config;
