// Package httpapi wires up the Statly HTTP routes: health, auth, device/key
// management, ingest, stats, and (from M7) static hosting of the dashboard.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/linusthoreson/statly/server/internal/config"
	"github.com/linusthoreson/statly/server/internal/store"
	"github.com/linusthoreson/statly/shared"
	"github.com/linusthoreson/statly/shared/statlyschema"
)

// Store is the persistence surface the HTTP handlers depend on. *store.Store
// implements it; tests supply a fake.
type Store interface {
	// accounts
	AdminPasswordHash(ctx context.Context, email string) (uuid.UUID, string, error)
	CreateSession(ctx context.Context, tokenHash string, adminID uuid.UUID, expires time.Time) error
	SessionAdmin(ctx context.Context, tokenHash string) (store.Admin, error)
	DeleteSession(ctx context.Context, tokenHash string) error
	// devices
	CreateDevice(ctx context.Context, name, kind string, config json.RawMessage) (store.Device, error)
	ListDevices(ctx context.Context) ([]store.Device, error)
	DeleteDevice(ctx context.Context, id uuid.UUID) error
	SetDeviceAPIKeyHash(ctx context.Context, id uuid.UUID, hash string) error
	GetDeviceConfig(ctx context.Context, id uuid.UUID) (json.RawMessage, error)
	SetDeviceConfig(ctx context.Context, id uuid.UUID, config json.RawMessage) error
	DeviceByAPIKeyHash(ctx context.Context, hash string) (store.Device, error)
	// ingest
	IngestBatch(ctx context.Context, deviceID uuid.UUID, b statlyschema.Batch) (bool, error)
	// stats
	Overview(ctx context.Context, from, to time.Time) (store.Overview, error)
	InputTimeSeries(ctx context.Context, from, to time.Time, interval time.Duration) ([]store.InputPoint, error)
	TopApps(ctx context.Context, from, to time.Time, limit int) ([]store.NameSeconds, error)
	TopSites(ctx context.Context, from, to time.Time, limit int) ([]store.NameSeconds, error)
}

// Server holds handler dependencies.
type Server struct {
	cfg       config.Config
	store     Store
	validator *shared.IngestValidator
}

const sessionCookie = "statly_session"
const sessionTTL = 30 * 24 * time.Hour

// NewRouter builds the top-level HTTP handler.
func NewRouter(cfg config.Config, st Store, v *shared.IngestValidator) http.Handler {
	s := &Server{cfg: cfg, store: st, validator: v}
	mux := http.NewServeMux()

	// Health (public).
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /api/v1/health", s.handleHealth)

	// Auth (public login; logout/me require a session).
	mux.HandleFunc("POST /api/v1/auth/login", s.handleLogin)
	mux.HandleFunc("POST /api/v1/auth/logout", s.requireSession(s.handleLogout))
	mux.HandleFunc("GET /api/v1/auth/me", s.requireSession(s.handleMe))

	// Ingest (API-key auth).
	mux.HandleFunc("POST /api/v1/ingest", s.requireAPIKey(s.handleIngest))

	// Device config the client polls (API-key auth; returns its own config).
	mux.HandleFunc("GET /api/v1/client/config", s.requireAPIKey(s.handleClientConfig))

	// Device & key management (session auth).
	mux.HandleFunc("GET /api/v1/devices", s.requireSession(s.handleListDevices))
	mux.HandleFunc("POST /api/v1/devices", s.requireSession(s.handleCreateDevice))
	mux.HandleFunc("DELETE /api/v1/devices/{id}", s.requireSession(s.handleDeleteDevice))
	mux.HandleFunc("POST /api/v1/devices/{id}/key", s.requireSession(s.handleRotateKey))
	mux.HandleFunc("PUT /api/v1/devices/{id}/config", s.requireSession(s.handleSetConfig))

	// Stats (session auth).
	mux.HandleFunc("GET /api/v1/stats/overview", s.requireSession(s.handleOverview))
	mux.HandleFunc("GET /api/v1/stats/input", s.requireSession(s.handleInputSeries))
	mux.HandleFunc("GET /api/v1/stats/top-apps", s.requireSession(s.handleTopApps))
	mux.HandleFunc("GET /api/v1/stats/top-sites", s.requireSession(s.handleTopSites))

	// Static dashboard (catch-all; more specific API routes take precedence).
	mux.Handle("GET /", staticHandler())

	return securityHeaders(logRequests(mux))
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"time":   time.Now().UTC().Format(time.RFC3339),
	})
}

// ---- helpers ----

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// notFound maps store.ErrNotFound to 404, everything else to 500.
func (s *Server) dbError(w http.ResponseWriter, err error) {
	if errors.Is(err, store.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	writeErr(w, http.StatusInternalServerError, "internal error")
}
