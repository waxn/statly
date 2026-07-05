# Development

## Layout

```
server/            Go — ingest, query API, auth, static hosting
clients/linux/     Go — agent daemon + collectors
clients/extension/ JS — Manifest V3 extension (no build step)
web/               SvelteKit dashboard (+ Go embed glue)
shared/            ingest contract: JSON Schema + Go/TS types + validator
deploy/            docker-compose, Dockerfiles, Caddyfile
docs/              this documentation
```

One Go module at the repo root covers `server/`, `clients/linux/`, `shared/`,
and the `web` embed package.

## Go (server + Linux agent)

```bash
go build ./...            # build everything (dev; dashboard not embedded)
go vet ./...
go test ./...             # unit + in-memory handler + agent e2e tests

# Run the server locally (needs Postgres; see below):
DATABASE_URL='postgres://statly:pw@localhost:5432/statly?sslmode=disable' \
STATLY_SECRET_KEY=dev STATLY_ADMIN_EMAIL=me@example.com STATLY_ADMIN_PASSWORD=dev \
  go run ./server/cmd/statly

# Run the agent against a local server:
go run ./clients/linux/cmd/statly-agent -init
go run ./clients/linux/cmd/statly-agent
```

### Database for local dev

Easiest is the compose Postgres:

```bash
cd deploy && docker compose up -d postgres
```

### Store integration test (real Postgres)

```bash
STATLY_TEST_DATABASE_URL='postgres://statly:pw@localhost:5432/statly?sslmode=disable' \
  go test ./server/internal/store -run Integration -v
```

## Web dashboard

```bash
cd web
npm install
npm run dev        # dev server on :5173, proxies /api to :8080
npm run build      # static SPA -> web/build
```

The Go server embeds `web/build` only when built with `-tags embedweb`
(the Docker image does this):

```bash
cd web && npm run build
go build -tags embedweb ./server/cmd/statly
go test -tags embedweb ./server/internal/httpapi   # verifies embedded serving
```

Without the tag, `go build ./...` works and the server shows a "run npm" notice.

## Extension

No build step — load `clients/extension/` as an unpacked extension
(`chrome://extensions` → Developer mode → Load unpacked).

## The shared contract

`shared/schema/ingest.schema.json` is the source of truth. When you change it,
update `shared/statlyschema/types.go` and `shared/ts/types.ts` to match; the
server validates every ingest payload against the schema at runtime, so drift is
caught. `go test ./shared/...` checks the Go types round-trip through the schema.

## Docker

```bash
cd deploy
docker compose build          # builds web + server image
docker compose up -d
docker compose logs -f statly
```
