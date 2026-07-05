package shared

import (
	"bytes"
	"fmt"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

const ingestSchemaID = "https://statly.dev/schema/ingest.schema.json"

// IngestValidator validates raw ingest batch JSON against the canonical schema.
// Compile once at startup and reuse; Validate is safe for concurrent use.
type IngestValidator struct {
	schema *jsonschema.Schema
}

// NewIngestValidator compiles the embedded ingest schema.
func NewIngestValidator() (*IngestValidator, error) {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(IngestSchemaJSON))
	if err != nil {
		return nil, fmt.Errorf("parse ingest schema: %w", err)
	}
	c := jsonschema.NewCompiler()
	if err := c.AddResource(ingestSchemaID, doc); err != nil {
		return nil, fmt.Errorf("add ingest schema: %w", err)
	}
	sch, err := c.Compile(ingestSchemaID)
	if err != nil {
		return nil, fmt.Errorf("compile ingest schema: %w", err)
	}
	return &IngestValidator{schema: sch}, nil
}

// Validate reports whether raw is a valid ingest batch. The returned error, if
// any, describes the first schema violation.
func (v *IngestValidator) Validate(raw []byte) error {
	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("invalid json: %w", err)
	}
	if err := v.schema.Validate(inst); err != nil {
		return err
	}
	return nil
}
