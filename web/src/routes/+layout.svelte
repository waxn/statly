<script lang="ts">
  import "../app.css";
  import { onMount } from "svelte";
  import { goto } from "$app/navigation";
  import { page } from "$app/stores";
  import { api } from "$lib/api";
  import { session, refresh } from "$lib/session.svelte";
  import { theme, cycleTheme } from "$lib/theme.svelte";

  let { children } = $props();

  onMount(async () => {
    await refresh();
    if (!session.admin && $page.url.pathname !== "/login") {
      goto("/login");
    }
  });

  async function logout() {
    try {
      await api.logout();
    } catch {}
    session.admin = null;
    goto("/login");
  }

  const themeLabel = $derived(
    theme.value === "auto" ? "🌗 Auto" : theme.value === "light" ? "☀️ Light" : "🌙 Dark",
  );
  const onLogin = $derived($page.url.pathname === "/login");
</script>

{#if onLogin}
  {@render children()}
{:else if !session.loaded}
  <div class="loading">Loading…</div>
{:else if session.admin}
  <div class="shell">
    <header>
      <div class="brand">📊 Statly</div>
      <nav>
        <a href="/" class:active={$page.url.pathname === "/"}>Overview</a>
        <a href="/devices" class:active={$page.url.pathname.startsWith("/devices")}>Devices</a>
      </nav>
      <div class="spacer"></div>
      <button class="ghost" onclick={cycleTheme} title="Toggle theme">{themeLabel}</button>
      <button class="ghost" onclick={logout}>Log out</button>
    </header>
    <main>{@render children()}</main>
  </div>
{:else}
  <div class="loading">Redirecting…</div>
{/if}

<style>
  .shell {
    min-height: 100vh;
  }
  header {
    display: flex;
    align-items: center;
    gap: 1.25rem;
    padding: 0.75rem 1.5rem;
    background: var(--surface-1);
    border-bottom: 1px solid var(--border);
    position: sticky;
    top: 0;
    z-index: 10;
  }
  .brand {
    font-weight: 700;
    font-size: 1.05rem;
  }
  nav {
    display: flex;
    gap: 0.35rem;
  }
  nav a {
    color: var(--text-secondary);
    padding: 0.35rem 0.7rem;
    border-radius: 7px;
  }
  nav a:hover {
    background: var(--surface-0);
    text-decoration: none;
  }
  nav a.active {
    color: var(--text-primary);
    background: var(--surface-0);
    font-weight: 600;
  }
  .spacer {
    flex: 1;
  }
  .ghost {
    background: transparent;
    border: 1px solid var(--border);
    color: var(--text-secondary);
    border-radius: 7px;
    padding: 0.35rem 0.7rem;
  }
  .ghost:hover {
    color: var(--text-primary);
    border-color: var(--border-strong);
  }
  main {
    max-width: 1080px;
    margin: 0 auto;
    padding: 1.5rem;
  }
  .loading {
    display: grid;
    place-items: center;
    min-height: 100vh;
    color: var(--text-muted);
  }
</style>
