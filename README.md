# Statly

Self-hosted, privacy-respecting computer-usage tracker. You run **one server**
(Docker), mint **API keys**, and install **clients** on your devices. Clients log
usage (input counts, screen time, lock/unlock, battery, bluetooth, media,
network, CPU/RAM, per-app and per-site time) and upload it to your server, which
stores it and hosts a web dashboard with graphs.

**Privacy by design:** capture is **counts & metadata only** — how many keypresses
and clicks and in what context, *never which keys*. Statly is not a keylogger and
never stores typed text or passwords. Every metric is individually toggleable.

## Status

All initial milestones (M1–M9) are implemented. See [the build plan](docs/PLAN.md).

| Component | Path | Language | State |
|-----------|------|----------|-------|
| Server (ingest, API, auth, static hosting) | `server/` | Go | ✅ |
| Shared contract (schema + validator) | `shared/` | JSON Schema → Go/TS | ✅ |
| Linux agent (8 collectors) | `clients/linux/` | Go | ✅ |
| Chromium extension | `clients/extension/` | JavaScript (MV3) | ✅ |
| Web dashboard | `web/` | SvelteKit | ✅ |

**Docs:** [Self-hosting](docs/SELF_HOSTING.md) · [Metric reference](docs/METRICS.md) ·
[Security](docs/SECURITY.md) · [Development](docs/DEVELOPMENT.md)

> **Verification note:** the Go server, agent, shared contract, and encryption
> are unit/integration-tested and the web app builds and serves under a strict
> CSP. The DBus/X11 Linux collectors, the browser extension's in-page behavior,
> and the dashboard's visuals need a real desktop/browser to exercise end-to-end
> — they are written to degrade gracefully and are compile/build-verified.

## Quick start (self-host)

```bash
cd deploy
cp .env.example .env      # fill in secrets + STATLY_ADMIN_EMAIL/PASSWORD
docker compose up -d
docker compose logs -f statly
```

The server listens behind Caddy (automatic HTTPS). Open `https://<domain>/`, log
in with the admin credentials, then add a device and create its API key. Health
check: `curl -k https://localhost/healthz`.

Full walkthrough — including installing the Linux agent and the browser
extension — is in **[docs/SELF_HOSTING.md](docs/SELF_HOSTING.md)**.

## Architecture

```
 Linux daemon (Go) ─┐
                    ├─ HTTPS (API key, batched aggregates) ─▶ Caddy ─▶ Statly server (Go) ─▶ Postgres/TimescaleDB
 Chromium ext (TS) ─┘                                                        └─ serves the SvelteKit dashboard
```

- **Transport:** HTTPS only, TLS via Caddy.
- **Auth:** per-device API keys (Bearer), stored hashed; single admin login for the dashboard.
- **At rest:** Postgres volume on encrypted storage; secrets hashed; narrow app-layer encryption for sensitive text fields.

## Development

Single Go module at the repo root covers `server/`, `clients/linux/`, and the
generated Go types in `shared/`. The web app and extension are separate Node
projects.

```bash
go build ./...            # build Go components
go run ./server/cmd/statly   # run the server locally (needs env vars)
```
