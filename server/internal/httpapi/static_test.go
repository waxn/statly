//go:build embedweb

package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestStaticServesDashboard verifies the embedded SvelteKit build is served,
// with SPA fallback for client-side routes. Run with: go test -tags embedweb ./...
func TestStaticServesDashboard(t *testing.T) {
	h := staticHandler()

	// Root serves index.html.
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /: want 200, got %d", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Fatalf("GET /: want html content-type, got %q", ct)
	}
	if !strings.Contains(strings.ToLower(rr.Body.String()), "<!doctype html") {
		t.Fatalf("GET /: body doesn't look like the dashboard index")
	}

	// A client-side route that isn't a real file falls back to index.html (200).
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/devices", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /devices (SPA fallback): want 200, got %d", rr.Code)
	}
}
