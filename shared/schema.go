// Package shared exposes the embedded canonical ingest JSON Schema so the
// server can validate incoming batches at runtime. The Go/TS types under
// statlyschema/ and ts/ mirror this schema.
package shared

import _ "embed"

// IngestSchemaJSON is the raw JSON Schema (2020-12) for the ingest batch.
//
//go:embed schema/ingest.schema.json
var IngestSchemaJSON []byte
