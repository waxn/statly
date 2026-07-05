<script lang="ts">
  import { goto } from "$app/navigation";
  import { api } from "$lib/api";
  import { refresh, session } from "$lib/session.svelte";

  let email = $state("");
  let password = $state("");
  let error = $state("");
  let busy = $state(false);

  async function submit(e: Event) {
    e.preventDefault();
    error = "";
    busy = true;
    try {
      await api.login(email, password);
      await refresh();
      if (session.admin) goto("/");
      else error = "Login failed";
    } catch (err) {
      error = err instanceof Error ? err.message : "Login failed";
    } finally {
      busy = false;
    }
  }
</script>

<div class="page">
  <form class="card" onsubmit={submit}>
    <div class="brand">📊 Statly</div>
    <p class="sub">Sign in to your dashboard</p>

    <label>Email
      <input type="email" bind:value={email} autocomplete="username" required />
    </label>
    <label>Password
      <input type="password" bind:value={password} autocomplete="current-password" required />
    </label>

    {#if error}<div class="error">{error}</div>{/if}
    <button class="btn" type="submit" disabled={busy}>{busy ? "Signing in…" : "Sign in"}</button>
  </form>
</div>

<style>
  .page {
    min-height: 100vh;
    display: grid;
    place-items: center;
    padding: 1.5rem;
  }
  form {
    width: 100%;
    max-width: 360px;
    padding: 2rem 1.75rem;
    display: flex;
    flex-direction: column;
    gap: 0.9rem;
  }
  .brand {
    font-size: 1.3rem;
    font-weight: 700;
  }
  .sub {
    margin: 0 0 0.5rem;
    color: var(--text-secondary);
  }
  label {
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
    font-size: 0.85rem;
    color: var(--text-secondary);
  }
  input {
    width: 100%;
  }
  .error {
    color: var(--danger);
    font-size: 0.88rem;
  }
  .btn {
    margin-top: 0.4rem;
  }
</style>
