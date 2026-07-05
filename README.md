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

Early development. See [the build plan](docs/PLAN.md) and milestone tracking.

| Component | Path | Language | State |
|-----------|------|----------|-------|
| Server | `server/` | Go | M1: scaffold ✅ |
| Linux client | `clients/linux/` | Go | planned |
| Chromium extension | `clients/extension/` | TypeScript | planned |
| Web dashboard | `web/` | SvelteKit | planned |
| Shared contract | `shared/` | OpenAPI → Go/TS | planned |

## Quick start (self-host)

```bash
cd deploy
cp .env.example .env      # then fill in secrets (see comments in the file)
docker compose up -d
docker compose logs -f statly
```

The server listens behind Caddy (automatic HTTPS). Health check:

```bash
curl -k https://localhost/healthz
```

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
