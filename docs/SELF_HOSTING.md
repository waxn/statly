# Self-hosting Statly

A start-to-finish guide to running your own Statly server and connecting devices.

## 1. Prerequisites

- A machine with **Docker** + **Docker Compose** (a small VPS or a home server).
- Your user in the `docker` group (`sudo usermod -aG docker $USER`, then re-login),
  or run compose with `sudo`.
- Optional but recommended: a **domain** pointing at the machine, so Caddy can
  fetch a real TLS certificate. `localhost` works for local testing (self-signed).

## 2. Configure

```bash
git clone https://github.com/linusthoreson/statly
cd statly/deploy
cp .env.example .env
```

Edit `.env`:

| Variable | What to set |
|----------|-------------|
| `STATLY_DOMAIN` | your domain, e.g. `statly.example.com` (or `localhost`) |
| `STATLY_SECRET_KEY` | `openssl rand -base64 48` |
| `POSTGRES_PASSWORD` | a strong random password |
| `STATLY_ADMIN_EMAIL` / `STATLY_ADMIN_PASSWORD` | your first dashboard login (remove after first boot) |
| `STATLY_RETENTION` | how long to keep data, e.g. `90d` (or `0` to keep forever) |

For real at-rest protection, put the Postgres volume on an encrypted disk —
see [SECURITY.md](SECURITY.md#encrypting-the-database-volume).

## 3. Launch

```bash
docker compose up -d
docker compose logs -f statly    # watch it migrate + start
```

Visit `https://<your-domain>/` and log in with the admin credentials. (On
`localhost` you'll get a self-signed-cert warning — that's expected.)

Health check: `curl -k https://<your-domain>/healthz`

## 4. Add a device and its API key

In the dashboard → **Devices**:

1. **Add device** — give it a name and pick a kind (Linux / browser extension).
2. Click **Create key** — copy the shown key **now** (it's shown only once).
3. Toggle which metrics that device may collect (all on by default).

## 5. Install the Linux agent

```bash
cd clients/linux/packaging
makepkg -si                      # builds + installs the Arch package
# or build directly:
#   CGO_ENABLED=0 go build -o statly-agent ./clients/linux/cmd/statly-agent

statly-agent -init               # writes ~/.config/statly/agent.json
$EDITOR ~/.config/statly/agent.json   # set server_url + api_key
sudo usermod -aG input $USER     # for input COUNTS (re-login afterward)

systemctl --user enable --now statly-agent
systemctl --user status statly-agent
```

The agent starts on login, buffers locally, and uploads aggregates each minute.

## 6. Install the browser extension

1. `chrome://extensions` → enable **Developer mode** → **Load unpacked**.
2. Select `clients/extension/`.
3. Open its **Settings**, set the server URL and a device API key.

See [clients/extension/README.md](../clients/extension/README.md).

## 7. Watch the data arrive

Back on the dashboard **Overview**, pick a time range. Within a minute or two of
activity you'll see input graphs, screen time, and top apps/sites populate.

## Operations

```bash
docker compose logs -f statly    # server logs
docker compose pull && docker compose up -d   # update
docker compose down              # stop (data persists in the pg_data volume)
```

Backups: dump the database periodically, e.g.
`docker compose exec postgres pg_dump -U statly statly | gzip > statly-$(date +%F).sql.gz`.
