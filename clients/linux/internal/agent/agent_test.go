package agent_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/linusthoreson/statly/clients/linux/internal/agent"
	"github.com/linusthoreson/statly/clients/linux/internal/queue"
	"github.com/linusthoreson/statly/shared"
)

// TestQueueRoundTrip covers the durable buffer in isolation.
func TestQueueRoundTrip(t *testing.T) {
	dir := t.TempDir()
	q, err := queue.Open(filepath.Join(dir, "q.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer q.Close()
	ctx := context.Background()

	if err := q.Enqueue(ctx, "b1", []byte(`{"a":1}`)); err != nil {
		t.Fatal(err)
	}
	if err := q.Enqueue(ctx, "b1", []byte(`{"a":1}`)); err != nil { // dup ignored
		t.Fatal(err)
	}
	if n, _ := q.Count(ctx); n != 1 {
		t.Fatalf("want 1 pending after dup, got %d", n)
	}
	items, err := q.Pending(ctx, 10)
	if err != nil || len(items) != 1 {
		t.Fatalf("pending: %v len=%d", err, len(items))
	}
	if err := q.Delete(ctx, items[0].ID); err != nil {
		t.Fatal(err)
	}
	if n, _ := q.Count(ctx); n != 0 {
		t.Fatalf("want 0 after delete, got %d", n)
	}
}

// TestAgentEndToEnd runs the real agent against a mock server: collectors ->
// aggregation -> queue -> upload, and asserts a schema-valid batch arrives.
func TestAgentEndToEnd(t *testing.T) {
	validator, err := shared.NewIngestValidator()
	if err != nil {
		t.Fatal(err)
	}

	var (
		mu       sync.Mutex
		received [][]byte
	)
	got := make(chan struct{}, 1)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/client/config":
			_, _ = w.Write([]byte(`{}`))
		case "/api/v1/ingest":
			if r.Header.Get("Authorization") != "Bearer statly_test" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			body, _ := io.ReadAll(r.Body)
			mu.Lock()
			received = append(received, body)
			mu.Unlock()
			w.WriteHeader(http.StatusCreated)
			select {
			case got <- struct{}{}:
			default:
			}
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	cfg := agent.Config{
		ServerURL:       srv.URL,
		APIKey:          "statly_test",
		BucketSeconds:   1,
		UploadSeconds:   1,
		ConfigPollSecs:  60,
		QueuePath:       filepath.Join(t.TempDir(), "q.db"),
		QueueRetainDays: 1,
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		_ = agent.New(cfg).Run(ctx)
		close(done)
	}()

	select {
	case <-got:
	case <-time.After(10 * time.Second):
		cancel()
		<-done
		t.Fatal("timed out waiting for the agent to upload a batch")
	}
	cancel()
	<-done

	mu.Lock()
	defer mu.Unlock()
	if len(received) == 0 {
		t.Fatal("no batches received")
	}
	// The uploaded batch must satisfy the canonical ingest schema.
	if err := validator.Validate(received[0]); err != nil {
		t.Fatalf("uploaded batch failed schema validation: %v\n%s", err, received[0])
	}
	// And it should carry system metrics (CPU/mem are always available).
	var parsed struct {
		Client  struct{ Kind string } `json:"client"`
		Metrics struct {
			System []json.RawMessage `json:"system"`
		} `json:"metrics"`
	}
	if err := json.Unmarshal(received[0], &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed.Client.Kind != "linux" {
		t.Fatalf("want client kind linux, got %q", parsed.Client.Kind)
	}
	if len(parsed.Metrics.System) == 0 {
		t.Fatal("expected system metrics in the batch")
	}
}
