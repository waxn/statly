package store_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/linusthoreson/statly/server/internal/auth"
	"github.com/linusthoreson/statly/server/internal/store"
	"github.com/linusthoreson/statly/shared/statlyschema"
)

// TestStoreIntegration exercises migrations, ingest, and stats against a real
// Postgres/Timescale. Run it with:
//
//	STATLY_TEST_DATABASE_URL='postgres://statly:pw@localhost:5432/statly?sslmode=disable' \
//	  go test ./server/internal/store -run Integration -v
//
// Point it at a throwaway database — it writes real rows.
func TestStoreIntegration(t *testing.T) {
	dsn := os.Getenv("STATLY_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set STATLY_TEST_DATABASE_URL to run the store integration test")
	}
	ctx := context.Background()
	st, err := store.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer st.Close()

	if err := st.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	// Admin round-trip.
	hash, _ := auth.HashPassword("pw")
	admin, err := st.CreateAdmin(ctx, "it+"+time.Now().Format("150405.000")+"@example.com", hash)
	if err != nil {
		t.Fatalf("create admin: %v", err)
	}
	if _, _, err := st.AdminPasswordHash(ctx, admin.Email); err != nil {
		t.Fatalf("admin lookup: %v", err)
	}

	// Device + API key round-trip.
	dev, err := st.CreateDevice(ctx, "it-laptop", "linux", nil)
	if err != nil {
		t.Fatalf("create device: %v", err)
	}
	key, keyHash, _ := auth.GenerateAPIKey()
	if err := st.SetDeviceAPIKeyHash(ctx, dev.ID, keyHash); err != nil {
		t.Fatalf("set key: %v", err)
	}
	got, err := st.DeviceByAPIKeyHash(ctx, auth.HashAPIKey(key))
	if err != nil || got.ID != dev.ID {
		t.Fatalf("resolve device by key: %v (%v)", err, got.ID)
	}

	// Ingest a batch, then confirm idempotency.
	now := time.Now().UTC().Truncate(time.Minute)
	batch := statlyschema.Batch{
		SchemaVersion: 1,
		BatchID:       "it-" + now.Format("20060102150405"),
		Client:        statlyschema.Client{Kind: statlyschema.ClientLinux, Version: "test"},
		Metrics: statlyschema.Metrics{
			Input: []statlyschema.InputBucket{{
				Bucket:   statlyschema.Bucket{BucketStart: now, BucketSeconds: 60},
				KeyCount: 100, ClickCount: 20, ScrollCount: 5,
			}},
			AppUsage: []statlyschema.AppUsageBucket{{
				Bucket: statlyschema.Bucket{BucketStart: now, BucketSeconds: 60},
				App:    "firefox", ActiveSeconds: 55, FocusCount: 1,
			}},
			System: []statlyschema.SystemBucket{{
				Bucket: statlyschema.Bucket{BucketStart: now, BucketSeconds: 60},
				CPUPct: 20, MemPct: 40,
			}},
		},
	}
	inserted, err := st.IngestBatch(ctx, dev.ID, batch)
	if err != nil || !inserted {
		t.Fatalf("first ingest: inserted=%v err=%v", inserted, err)
	}
	inserted, err = st.IngestBatch(ctx, dev.ID, batch)
	if err != nil || inserted {
		t.Fatalf("replay should be idempotent: inserted=%v err=%v", inserted, err)
	}

	// Stats read-back.
	from, to := now.Add(-time.Hour), now.Add(time.Hour)
	ov, err := st.Overview(ctx, from, to)
	if err != nil {
		t.Fatalf("overview: %v", err)
	}
	if ov.Keys < 100 || ov.Clicks < 20 {
		t.Fatalf("overview totals too low: %+v", ov)
	}
	apps, err := st.TopApps(ctx, from, to, 5)
	if err != nil {
		t.Fatalf("top apps: %v", err)
	}
	if len(apps) == 0 || apps[0].Name != "firefox" {
		t.Fatalf("expected firefox in top apps, got %+v", apps)
	}
	pts, err := st.InputTimeSeries(ctx, from, to, time.Minute)
	if err != nil {
		t.Fatalf("input series: %v", err)
	}
	if len(pts) == 0 {
		t.Fatal("expected input time-series points")
	}

	// Cleanup.
	if err := st.DeleteDevice(ctx, dev.ID); err != nil {
		t.Fatalf("cleanup device: %v", err)
	}
}
