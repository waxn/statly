// Package httpapi wires up the Statly HTTP routes: health, the versioned
// API (ingest, stats, devices, auth — added in later milestones), and static
// hosting of the web dashboard.
package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/linusthoreson/statly/server/internal/config"
)

// NewRouter builds the top-level HTTP handler. Uses the stdlib ServeMux
// (Go 1.22+ method+pattern routing); a richer router can be swapped in later
// without changing call sites.
func NewRouter(cfg config.Config) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handleHealth)
	mux.HandleFunc("GET /api/v1/health", handleHealth)

	return logRequests(mux)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"time":   time.Now().UTC().Format(time.RFC3339),
	})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
