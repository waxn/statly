package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"

	"github.com/linusthoreson/statly/server/internal/auth"
	"github.com/linusthoreson/statly/server/internal/store"
)

func (s *Server) handleListDevices(w http.ResponseWriter, r *http.Request) {
	devices, err := s.store.ListDevices(r.Context())
	if err != nil {
		s.dbError(w, err)
		return
	}
	if devices == nil {
		devices = []store.Device{} // serialize as [] not null
	}
	writeJSON(w, http.StatusOK, map[string]any{"devices": devices})
}

func (s *Server) handleCreateDevice(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name   string          `json:"name"`
		Kind   string          `json:"kind"`
		Config json.RawMessage `json:"config"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	if req.Name == "" || req.Kind == "" {
		writeErr(w, http.StatusBadRequest, "name and kind are required")
		return
	}
	dev, err := s.store.CreateDevice(r.Context(), req.Name, req.Kind, req.Config)
	if err != nil {
		s.dbError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, dev)
}

func (s *Server) handleDeleteDevice(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid device id")
		return
	}
	if err := s.store.DeleteDevice(r.Context(), id); err != nil {
		s.dbError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// handleRotateKey generates a fresh API key for a device, returns the raw key
// once, and stores only its hash.
func (s *Server) handleRotateKey(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid device id")
		return
	}
	key, hash, err := auth.GenerateAPIKey()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	if err := s.store.SetDeviceAPIKeyHash(r.Context(), id, hash); err != nil {
		s.dbError(w, err)
		return
	}
	// The raw key is shown exactly once.
	writeJSON(w, http.StatusCreated, map[string]string{"api_key": key})
}

func (s *Server) handleSetConfig(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid device id")
		return
	}
	var cfg json.RawMessage
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&cfg); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid config json")
		return
	}
	if err := s.store.SetDeviceConfig(r.Context(), id, cfg); err != nil {
		s.dbError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
