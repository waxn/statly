package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/linusthoreson/statly/server/internal/auth"
	"github.com/linusthoreson/statly/server/internal/store"
	"github.com/linusthoreson/statly/shared/statlyschema"
)

// maxIngestBytes caps a single ingest payload.
const maxIngestBytes = 8 << 20 // 8 MiB

// requireAPIKey authenticates a client via "Authorization: Bearer <key>" and
// puts the resolved device in the request context.
func (s *Server) requireAPIKey(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		h := r.Header.Get("Authorization")
		key, ok := strings.CutPrefix(h, "Bearer ")
		if !ok || key == "" {
			writeErr(w, http.StatusUnauthorized, "missing api key")
			return
		}
		dev, err := s.store.DeviceByAPIKeyHash(r.Context(), auth.HashAPIKey(key))
		if err != nil {
			writeErr(w, http.StatusUnauthorized, "invalid api key")
			return
		}
		ctx := context.WithValue(r.Context(), ctxDevice, dev)
		next(w, r.WithContext(ctx))
	}
}

func (s *Server) handleIngest(w http.ResponseWriter, r *http.Request) {
	dev, _ := r.Context().Value(ctxDevice).(store.Device)

	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxIngestBytes))
	if err != nil {
		writeErr(w, http.StatusRequestEntityTooLarge, "payload too large")
		return
	}
	// Validate against the canonical schema before touching the DB.
	if err := s.validator.Validate(raw); err != nil {
		writeErr(w, http.StatusBadRequest, "schema validation failed: "+err.Error())
		return
	}

	var batch statlyschema.Batch
	if err := json.Unmarshal(raw, &batch); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}

	inserted, err := s.store.IngestBatch(r.Context(), dev.ID, batch)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "ingest failed")
		return
	}
	status := http.StatusCreated
	if !inserted {
		status = http.StatusOK // idempotent replay
	}
	writeJSON(w, status, map[string]any{"accepted": inserted, "batch_id": batch.BatchID})
}

// handleClientConfig returns the calling device's config (metric toggles) so
// the client can apply settings changed from the dashboard.
func (s *Server) handleClientConfig(w http.ResponseWriter, r *http.Request) {
	dev, _ := r.Context().Value(ctxDevice).(store.Device)
	cfg := dev.Config
	if len(cfg) == 0 {
		cfg = json.RawMessage(`{}`)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(cfg)
}
