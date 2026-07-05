package shared_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/linusthoreson/statly/shared"
	"github.com/linusthoreson/statly/shared/statlyschema"
)

// sampleBatch returns a batch populated across every metric family, using the
// optional fields, to exercise the full contract.
func sampleBatch() statlyschema.Batch {
	t := time.Date(2026, 7, 5, 15, 0, 0, 0, time.UTC)
	move := 1200
	title := "Editing README"
	load := 0.75
	watt := 14.2
	dev := "Headphones"
	track := "Some Song"
	return statlyschema.Batch{
		SchemaVersion: statlyschema.SchemaVersion,
		BatchID:       "batch-0001-abcdef",
		Client:        statlyschema.Client{Kind: statlyschema.ClientLinux, Version: "0.1.0"},
		Metrics: statlyschema.Metrics{
			Input: []statlyschema.InputBucket{{
				Bucket:       statlyschema.Bucket{BucketStart: t, BucketSeconds: 60},
				Context:      "app:firefox",
				KeyCount:     120,
				ClickCount:   30,
				ScrollCount:  15,
				MoveDistance: &move,
			}},
			AppUsage: []statlyschema.AppUsageBucket{{
				Bucket:        statlyschema.Bucket{BucketStart: t, BucketSeconds: 60},
				App:           "firefox",
				Title:         &title,
				ActiveSeconds: 55,
				FocusCount:    2,
			}},
			SiteUsage: []statlyschema.SiteUsageBucket{{
				Bucket:        statlyschema.Bucket{BucketStart: t, BucketSeconds: 60},
				Domain:        "example.com",
				ActiveSeconds: 40,
				FocusCount:    1,
				NavCount:      3,
			}},
			System: []statlyschema.SystemBucket{{
				Bucket: statlyschema.Bucket{BucketStart: t, BucketSeconds: 60},
				CPUPct: 12.5, MemPct: 43.0, Load1: &load,
			}},
			Power: []statlyschema.PowerBucket{{
				Bucket:     statlyschema.Bucket{BucketStart: t, BucketSeconds: 60},
				BatteryPct: 87.0, Charging: true, PowerNowW: &watt,
			}},
			Network: []statlyschema.NetworkBucket{{
				Bucket:    statlyschema.Bucket{BucketStart: t, BucketSeconds: 60},
				Interface: "wlan0", RxBytes: 1_000_000, TxBytes: 250_000,
			}},
			Sessions: []statlyschema.SessionEvent{{At: t, Type: statlyschema.SessionUnlock}},
			Bluetooth: []statlyschema.BluetoothEvent{{
				At: t, Type: statlyschema.BluetoothConnect, Device: &dev,
			}},
			Media: []statlyschema.MediaEvent{{
				At: t, Type: statlyschema.MediaPlay, Player: "spotify", Title: &track,
			}},
		},
	}
}

// TestSampleBatchValidates proves the Go types marshal to JSON that satisfies
// the canonical schema — i.e. types.go and ingest.schema.json agree.
func TestSampleBatchValidates(t *testing.T) {
	v, err := shared.NewIngestValidator()
	if err != nil {
		t.Fatalf("compile validator: %v", err)
	}
	raw, err := json.Marshal(sampleBatch())
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if err := v.Validate(raw); err != nil {
		t.Fatalf("valid batch rejected: %v\npayload: %s", err, raw)
	}
}

// TestInvalidBatchesRejected checks the schema catches contract violations.
func TestInvalidBatchesRejected(t *testing.T) {
	v, err := shared.NewIngestValidator()
	if err != nil {
		t.Fatalf("compile validator: %v", err)
	}
	cases := map[string]string{
		"wrong schema_version": `{"schema_version":2,"batch_id":"batch-0001","client":{"kind":"linux","version":"0.1.0"},"metrics":{}}`,
		"bad client kind":      `{"schema_version":1,"batch_id":"batch-0001","client":{"kind":"toaster","version":"0.1.0"},"metrics":{}}`,
		"bad session type":     `{"schema_version":1,"batch_id":"batch-0001","client":{"kind":"linux","version":"0.1.0"},"metrics":{"sessions":[{"at":"2026-07-05T15:00:00Z","type":"explode"}]}}`,
		"negative key_count":   `{"schema_version":1,"batch_id":"batch-0001","client":{"kind":"linux","version":"0.1.0"},"metrics":{"input":[{"bucket_start":"2026-07-05T15:00:00Z","bucket_seconds":60,"key_count":-1,"click_count":0,"scroll_count":0}]}}`,
		"unknown field":        `{"schema_version":1,"batch_id":"batch-0001","client":{"kind":"linux","version":"0.1.0"},"metrics":{},"extra":true}`,
		"missing batch_id":     `{"schema_version":1,"client":{"kind":"linux","version":"0.1.0"},"metrics":{}}`,
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			if err := v.Validate([]byte(raw)); err == nil {
				t.Fatalf("expected rejection but batch passed: %s", raw)
			}
		})
	}
}
