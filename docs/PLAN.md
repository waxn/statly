# Statly — Self-Hosted Computer Usage Tracker

## Context

The user wants a privacy-respecting, self-hosted "quantified self" tool for computer usage. You stand up **one server** (Docker, on a URL you control), mint **API keys**, and install **clients** on your devices. Clients continuously log usage (input counts, screen time, lock/unlock, battery, bluetooth, media, network, CPU/RAM, per-app and per-site time) and upload it to the server, which stores it and hosts a polished web dashboard with graphs. Everything is toggleable per-metric, encrypted, and self-owned.

**Confirmed decisions (from user):**
- **Server language:** Go. Runs via `docker compose up -d` / `logs`.
- **Encryption:** TLS in transit + encrypted at rest. Server *can* decrypt to aggregate (not full end-to-end).
- **Capture depth:** counts & metadata only — *how many* keypresses/clicks and in what context, **never** which keys. Explicitly not a keylogger; no passwords/text ever stored.
- **Data model:** client keeps raw events locally (toggleable) and uploads per-minute/5-minute **aggregates** to the server.
- **Web app:** SvelteKit + Svelte 5. **Extension:** Chromium / Manifest V3 first. **Linux client:** Arch first (works via kernel/DBus interfaces that generalize to other distros later).
- Every metric individually toggleable in each client's settings. UI follows the system theme.

**Scope for v1:** Linux desktop client + Chromium extension + server + web dashboard. macOS/Windows/Firefox clients are explicitly deferred but the server API and data model are designed to accept them later without changes.

---

## Architecture Overview

```
 Linux daemon (Go) ─┐
                    ├─HTTPS (API key, batched+gzipped JSON aggregates)─▶  Caddy (auto-TLS)
 Chromium ext (TS) ─┘                                                        │
                                                                            ▼
                                                                    Statly server (Go)
                                                                   ├─ ingest API
                                                                   ├─ query/stats API
                                                                   ├─ device & API-key mgmt
                                                                   └─ serves SvelteKit build
                                                                            │
                                                                            ▼
                                                                    Postgres + TimescaleDB
```

- **Transport:** all clients talk to the server over HTTPS only. TLS terminated by **Caddy** (automatic Let's Encrypt certs) in the compose stack.
- **Auth:** each device has a scoped, revocable **API key** (Bearer token) created in the dashboard, shown once, stored **hashed** (argon2). Dashboard login is a single admin account (session cookie + argon2 password), room for TOTP later.
- **Offline resilience:** clients buffer to a local queue (SQLite) and retry with backoff; server ingest is idempotent (client-supplied batch UUIDs).

### Repo layout (monorepo)
```
statly/
  server/            Go — ingest, query API, auth, static hosting
  clients/
    linux/           Go — daemon (systemd) + minimal tray, evdev + DBus collectors
    extension/       TypeScript — Manifest V3, popup + options + background SW
  web/               SvelteKit — dashboard (also built into server image)
  shared/            JSON schema / OpenAPI spec + generated Go & TS types
  deploy/            docker-compose.yml, Dockerfiles, Caddyfile, .env.example
  docs/              setup, self-host, metric reference
```

---

## Components

### 1. Server (Go)
- **Stack:** Go 1.23+, chi (or stdlib `net/http` mux) router, `pgx` + `sqlc` for typed queries, `golang-migrate` for schema. No heavyweight framework — keeps the ingest path fast.
- **Endpoints:**
  - `POST /api/v1/ingest` — batched aggregates; Bearer API key; validates against `shared/` schema; upserts by batch UUID.
  - `GET /api/v1/stats/*` — time-series + rollup queries for the dashboard (range, bucket, metric, device filters).
  - `POST /api/v1/devices`, `GET /api/v1/devices`, key create/revoke.
  - `GET/PUT /api/v1/devices/{id}/config` — the per-device metric toggles live server-side so the dashboard can configure any device; the client polls this (see client design).
  - Auth: `POST /api/v1/auth/login`, session middleware for dashboard routes.
- **Static hosting:** embeds the SvelteKit adapter-static build via Go `embed` and serves it (SPA fallback), so one binary serves API + site.
- **Config:** env-driven (`DATABASE_URL`, `STATLY_DOMAIN`, `STATLY_SECRET_KEY`, retention, etc.) via `.env` read by compose.

### 2. Database — Postgres + TimescaleDB
- **Core tables:** `devices`, `api_keys` (hashed), `users`, `device_config`.
- **Metrics as Timescale hypertables**, bucketed:
  - `input_metrics` (device, ts_bucket, app/site context, key_count, click_count, scroll_count)
  - `session_events` (lock/unlock, boot/shutdown, idle/active, screen_on/off)
  - `app_usage` / `site_usage` (device, ts_bucket, app|domain, active_seconds, focus_count)
  - `system_metrics` (cpu%, ram%, ts_bucket)
  - `power_metrics` (battery %, charging state, ts_bucket)
  - `network_metrics` (bytes_up, bytes_down, per-interface, ts_bucket)
  - `bluetooth_events`, `media_events` (MPRIS: playing app, play/pause, track metadata optional/toggleable)
- **Continuous aggregates** (Timescale) precompute hourly/daily rollups for fast dashboard queries. **Retention policies** drop raw buckets past a configurable window.

### 3. Encryption at rest
- Postgres data volume lives on an **encrypted volume** (documented: LUKS host disk, or encrypted Docker volume) — this is the primary at-rest protection and keeps aggregation cheap.
- **Secrets** never stored plaintext: API keys and passwords are argon2-hashed.
- Optional **app-layer envelope encryption** for the most sensitive free-text fields (e.g. media track titles, window titles) using a key derived from `STATLY_SECRET_KEY` (libsodium/`age`), decrypted server-side only when rendering. Kept narrow so time-series aggregation stays plaintext.

### 4. Linux client (Go daemon)
- **One language with the server** → shared `shared/` types, single build toolchain, easy for the user (Arch, Go-friendly).
- **Runs on boot** as a **systemd service**. Reading `/dev/input/event*` needs the `input` group (or a system service) — installer handles this.
- **Collectors (each a toggleable module):**
  - Input counts → **evdev** (`/dev/input`): kernel-level, so it works on **both X11 and Wayland** (Wayland deliberately has no global input API). Counts only, never keycodes' content.
  - Active window / per-app time → backend per environment: **X11** (EWMH `_NET_ACTIVE_WINDOW`) and **wlroots/sway** (sway IPC) first; **GNOME** and **KDE** via their DBus interfaces next. Pluggable interface so unsupported compositors degrade gracefully to "input + system metrics only."
  - Lock/unlock, idle, boot → **logind** (DBus) + screensaver DBus.
  - Battery/charge → **UPower** (DBus) / `/sys/class/power_supply`.
  - Bluetooth → **BlueZ** (DBus).
  - Media playing → **MPRIS** (DBus).
  - CPU/RAM → `/proc`.  Network usage → `/proc/net/dev`.
  - Libraries: `godbus/dbus`, an evdev reader, stdlib for `/proc`|`/sys`.
- **Local store:** SQLite for the raw event log (toggle: "save raw locally") + the upload queue. Rolls raw → aggregates on a timer, uploads, prunes.
- **Settings:** the source of truth is the server-side `device_config` (managed from the dashboard, so you configure devices remotely); the daemon polls it and applies toggles live. Plus a **minimal system-tray** icon (Go `systray`) for status + pause/resume, avoiding a second heavy GUI toolkit.
- **Packaging:** Arch **PKGBUILD** first (binary + systemd unit + input-group setup), documented `makepkg`/AUR path; generic tarball for other distros later.

### 5. Chromium extension (TypeScript, Manifest V3)
- Background **service worker** tracks: active tab domain + focus time, per-site key/click/scroll **counts** (content script, counts only), navigation counts, and (toggleable) time-per-site. No page content captured.
- **Options page** = per-metric toggles + server URL + API key. **Popup** = quick status + pause.
- Buffers in `chrome.storage` / IndexedDB, uploads aggregates to the same `/api/v1/ingest` with its own device API key. Structured so a Firefox (WebExtension) port is a manifest/polyfill change later.

### 6. Web dashboard (SvelteKit + Svelte 5)
- **SvelteKit** with `adapter-static`, TypeScript. Talks to the Go API; built output embedded in the server image.
- **Charts:** `layerchart` (Svelte-native, D3-powered) for bespoke graphs, or ECharts for dense dashboards — follow the **dataviz skill** for palette/marks/legends before writing any chart.
- **Views:** overview (today/week/month), timeline/heatmap of activity, per-app & per-site breakdowns, input-intensity graphs, screen-time, battery/charge history, network usage, media history, device management (create/revoke API keys, toggle each device's metrics), settings.
- **Theming:** CSS custom-property token system driven by `prefers-color-scheme` (auto light/dark) with a manual override — **matches the system theme** as required. Use the **frontend-design skill** for a distinctive, non-templated look.

### 7. Shared contract
- Single OpenAPI/JSON-schema in `shared/` defines the ingest payload and metric enums; generate Go structs and TS types from it so server, both clients, and the web app never drift. Adding macOS/Windows/Firefox later = new client against the same contract.

---

## Deployment (Docker)
- `deploy/docker-compose.yml` services: **caddy** (auto-TLS reverse proxy), **statly** (Go server + embedded web build), **postgres** (Timescale image). Named volumes for pg data (on encrypted storage) and Caddy certs.
- `.env.example` documents `STATLY_DOMAIN`, DB creds, `STATLY_SECRET_KEY`, retention.
- Operator flow: `docker compose up -d`, `docker compose logs -f statly`, migrations auto-run on server start.
- Multi-stage Dockerfiles (build web → build Go with embedded assets → distroless/scratch final image).

---

## Milestones (git-committed as it goes)

> **`git init` immediately** (repo is not yet initialized). Add a Go/Node/SvelteKit `.gitignore`. **Commit after every milestone below** with a clear message; branch per milestone if preferred. **Never commit `.env` or secrets.**

1. **Scaffold & infra** — repo layout, `git init`, `.gitignore`, compose stack (Caddy + Postgres + empty Go server), health check. *Commit.*
2. **Shared contract** — OpenAPI/JSON schema + generated Go/TS types. *Commit.*
3. **Server core** — migrations + Timescale hypertables, auth, API-key mgmt, `POST /ingest` (idempotent, validated), basic `/stats`. *Commit.*
4. **Linux client MVP** — daemon skeleton, systemd unit, evdev input counts + CPU/RAM + battery, local SQLite queue, upload loop, server-config polling, tray. PKGBUILD. *Commit.*
5. **Linux client — full collectors** — active-window (X11 + sway), logind lock/idle, BlueZ, MPRIS, network. *Commit.*
6. **Chromium extension** — background worker + content script counts, options/popup with toggles, uploader. *Commit.*
7. **Web dashboard** — theming/token system, overview + per-app/per-site + input/screen-time/power/network charts, device & key management. *Commit.*
8. **Encryption & hardening** — envelope encryption for sensitive fields, retention policies, encrypted-volume docs, security pass. *Commit.*
9. **Docs & polish** — self-host guide, metric reference, screenshots. *Commit.*

## Subagent usage
Spawn agents (when the user asks, or to parallelize independent milestones) — **Haiku** for boilerplate/scaffolding, repetitive collector modules, and generated-type wiring; **Sonnet** for the SvelteKit dashboard, the Go ingest/query core, and DBus/evdev collector logic. Milestones 6 (extension), 7 (web), and 4–5 (Linux client) are largely independent and can run in parallel agents once the shared contract (2) and server ingest (3) exist.

---

## Verification
- **Server:** `docker compose up -d`; `curl` the health endpoint; create an API key via the dashboard; `POST` a sample batch to `/api/v1/ingest` and confirm rows land in the correct hypertables; query `/stats` and check rollups.
- **Linux client:** run the daemon locally (not yet as root), confirm evdev counts increment on input, verify battery/CPU/DBus collectors emit, kill the network and confirm the SQLite queue buffers then drains on reconnect. Toggle a metric from the dashboard and confirm the daemon stops collecting it.
- **Extension:** load unpacked in Chromium, browse a few sites, confirm per-site time + click/key counts appear on the dashboard; toggle a metric in options and confirm it stops.
- **Dashboard:** load with seeded data, verify each chart renders in both light and dark (switch OS theme, confirm auto-follow), create/revoke an API key.
- **End-to-end:** one full loop — install client → it uploads → graph appears on the site — with real data over a few hours.

## Open considerations (decide during build, not blocking)
- Charting library final pick (`layerchart` vs ECharts) once the first real dataset exists.
- Whether window/media titles are captured at all by default (privacy) — default **off**, opt-in per device.
- GNOME/KDE active-window backends land in milestone 5+ depending on the user's actual desktop (Arch — confirm compositor: sway/Hyprland/GNOME/KDE).
