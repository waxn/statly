package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/linusthoreson/statly/server/internal/auth"
	"github.com/linusthoreson/statly/server/internal/config"
	"github.com/linusthoreson/statly/server/internal/httpapi"
	"github.com/linusthoreson/statly/server/internal/store"
	"github.com/linusthoreson/statly/shared"
	"github.com/linusthoreson/statly/shared/statlyschema"
)

// fakeStore is an in-memory implementation of httpapi.Store for handler tests.
type fakeStore struct {
	adminID   uuid.UUID
	adminHash string
	adminMail string

	sessions map[string]uuid.UUID    // tokenHash -> adminID
	apiKeys  map[string]store.Device // keyHash -> device
	ingested map[string]bool         // batchID -> seen
}

func newFake() *fakeStore {
	return &fakeStore{
		sessions: map[string]uuid.UUID{},
		apiKeys:  map[string]store.Device{},
		ingested: map[string]bool{},
	}
}

func (f *fakeStore) AdminPasswordHash(_ context.Context, email string) (uuid.UUID, string, error) {
	if email != f.adminMail {
		return uuid.Nil, "", store.ErrNotFound
	}
	return f.adminID, f.adminHash, nil
}
func (f *fakeStore) CreateSession(_ context.Context, tokenHash string, adminID uuid.UUID, _ time.Time) error {
	f.sessions[tokenHash] = adminID
	return nil
}
func (f *fakeStore) SessionAdmin(_ context.Context, tokenHash string) (store.Admin, error) {
	id, ok := f.sessions[tokenHash]
	if !ok {
		return store.Admin{}, store.ErrNotFound
	}
	return store.Admin{ID: id, Email: f.adminMail}, nil
}
func (f *fakeStore) DeleteSession(_ context.Context, tokenHash string) error {
	delete(f.sessions, tokenHash)
	return nil
}
func (f *fakeStore) CreateDevice(_ context.Context, name, kind string, cfg json.RawMessage) (store.Device, error) {
	return store.Device{ID: uuid.New(), Name: name, Kind: kind, Config: cfg}, nil
}
func (f *fakeStore) ListDevices(_ context.Context) ([]store.Device, error)              { return nil, nil }
func (f *fakeStore) DeleteDevice(_ context.Context, _ uuid.UUID) error                  { return nil }
func (f *fakeStore) SetDeviceAPIKeyHash(_ context.Context, _ uuid.UUID, _ string) error { return nil }
func (f *fakeStore) GetDeviceConfig(_ context.Context, _ uuid.UUID) (json.RawMessage, error) {
	return json.RawMessage(`{}`), nil
}
func (f *fakeStore) SetDeviceConfig(_ context.Context, _ uuid.UUID, _ json.RawMessage) error {
	return nil
}
func (f *fakeStore) DeviceByAPIKeyHash(_ context.Context, hash string) (store.Device, error) {
	d, ok := f.apiKeys[hash]
	if !ok {
		return store.Device{}, store.ErrNotFound
	}
	return d, nil
}
func (f *fakeStore) IngestBatch(_ context.Context, _ uuid.UUID, b statlyschema.Batch) (bool, error) {
	if f.ingested[b.BatchID] {
		return false, nil
	}
	f.ingested[b.BatchID] = true
	return true, nil
}
func (f *fakeStore) Overview(_ context.Context, _, _ time.Time) (store.Overview, error) {
	return store.Overview{}, nil
}
func (f *fakeStore) InputTimeSeries(_ context.Context, _, _ time.Time, _ time.Duration) ([]store.InputPoint, error) {
	return nil, nil
}
func (f *fakeStore) TopApps(_ context.Context, _, _ time.Time, _ int) ([]store.NameSeconds, error) {
	return nil, nil
}
func (f *fakeStore) TopSites(_ context.Context, _, _ time.Time, _ int) ([]store.NameSeconds, error) {
	return nil, nil
}

func newTestServer(t *testing.T) (http.Handler, *fakeStore) {
	t.Helper()
	v, err := shared.NewIngestValidator()
	if err != nil {
		t.Fatal(err)
	}
	f := newFake()
	return httpapi.NewRouter(config.Config{}, f, v), f
}

func validBatchJSON(batchID string) string {
	return `{"schema_version":1,"batch_id":"` + batchID + `","client":{"kind":"linux","version":"0.1.0"},` +
		`"metrics":{"input":[{"bucket_start":"2026-07-05T15:00:00Z","bucket_seconds":60,"key_count":10,"click_count":2,"scroll_count":1}]}}`
}

func TestIngestAuthAndIdempotency(t *testing.T) {
	h, f := newTestServer(t)

	key, hash, _ := auth.GenerateAPIKey()
	f.apiKeys[hash] = store.Device{ID: uuid.New(), Name: "laptop", Kind: "linux"}

	post := func(auth string, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/ingest", strings.NewReader(body))
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		return rr
	}

	// No key -> 401.
	if rr := post("", validBatchJSON("batch-0001")); rr.Code != http.StatusUnauthorized {
		t.Fatalf("no key: want 401, got %d", rr.Code)
	}
	// Bad key -> 401.
	if rr := post("Bearer statly_wrong", validBatchJSON("batch-0001")); rr.Code != http.StatusUnauthorized {
		t.Fatalf("bad key: want 401, got %d", rr.Code)
	}
	// Valid key + valid batch -> 201.
	if rr := post("Bearer "+key, validBatchJSON("batch-0001")); rr.Code != http.StatusCreated {
		t.Fatalf("valid: want 201, got %d (%s)", rr.Code, rr.Body)
	}
	// Replay same batch_id -> 200 (idempotent).
	if rr := post("Bearer "+key, validBatchJSON("batch-0001")); rr.Code != http.StatusOK {
		t.Fatalf("replay: want 200, got %d", rr.Code)
	}
	// Malformed (bad enum) -> 400.
	bad := `{"schema_version":1,"batch_id":"b2","client":{"kind":"toaster","version":"x"},"metrics":{}}`
	if rr := post("Bearer "+key, bad); rr.Code != http.StatusBadRequest {
		t.Fatalf("bad schema: want 400, got %d", rr.Code)
	}
}

func TestLoginAndSessionGate(t *testing.T) {
	h, f := newTestServer(t)
	hash, err := auth.HashPassword("hunter2")
	if err != nil {
		t.Fatal(err)
	}
	f.adminID, f.adminHash, f.adminMail = uuid.New(), hash, "me@example.com"

	// Protected route without a session -> 401.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/stats/overview", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("no session: want 401, got %d", rr.Code)
	}

	// Wrong password -> 401.
	login := func(pw string) *httptest.ResponseRecorder {
		body, _ := json.Marshal(map[string]string{"email": "me@example.com", "password": pw})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(string(body)))
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		return rr
	}
	if rr := login("wrong"); rr.Code != http.StatusUnauthorized {
		t.Fatalf("wrong pw: want 401, got %d", rr.Code)
	}

	// Correct password -> 200 + Set-Cookie; cookie then unlocks protected route.
	rr = login("hunter2")
	if rr.Code != http.StatusOK {
		t.Fatalf("login: want 200, got %d", rr.Code)
	}
	cookies := rr.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("expected session cookie")
	}
	req = httptest.NewRequest(http.MethodGet, "/api/v1/stats/overview", nil)
	req.AddCookie(cookies[0])
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("with session: want 200, got %d", rr.Code)
	}
}
