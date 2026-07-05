# Shared contract

The ingest contract shared by the server and every client.

- **`schema/ingest.schema.json`** — the **source of truth** (JSON Schema 2020-12).
  The server embeds and validates every incoming `POST /api/v1/ingest` batch
  against this file.
- **`statlyschema/types.go`** — Go structs mirroring the schema. Imported by the
  server and the Linux client (`github.com/linusthoreson/statly/shared/statlyschema`).
- **`ts/types.ts`** — TypeScript interfaces mirroring the schema. Used by the
  Chromium extension and the web dashboard.

## Contract summary

A client uploads a `Batch`: a `batch_id` (UUID, idempotency key), a `client`
block (kind + version), and `metrics` grouped by family.

- **Time-series metrics** (`input`, `app_usage`, `site_usage`, `system`,
  `power`, `network`) are **bucketed aggregates** — each carries a
  `bucket_start` (RFC3339 UTC) and `bucket_seconds` window. Raw per-event data
  stays on the client.
- **Point-in-time events** (`sessions`, `bluetooth`, `media`) carry a timestamp
  `at` and a `type`.

Device identity is derived server-side from the API key, so clients never send
a device id.

**Privacy:** input is **counts only** (`key_count`, `click_count`,
`scroll_count`) — never keystroke content. Free-text fields (window `title`,
media `title`/`artist`, bluetooth `device`) are optional and off by default.

## Keeping types in sync

The JSON Schema is authoritative. When you change it, update `types.go` and
`types.ts` to match. If codegen tooling is available you can regenerate instead:

```bash
# Go (needs: go install github.com/atombender/go-jsonschema/cmd/gojsonschema@latest)
gojsonschema -p statlyschema shared/schema/ingest.schema.json > shared/statlyschema/gen.go

# TypeScript (needs: npx quicktype)
npx quicktype -s schema shared/schema/ingest.schema.json -o shared/ts/gen.ts --just-types
```

The server's runtime validation against the schema is the backstop that catches
any drift.
