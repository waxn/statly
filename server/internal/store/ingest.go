package store

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/linusthoreson/statly/shared/statlyschema"
)

// IngestBatch records a batch and bulk-inserts its metrics for a device. It is
// idempotent: a batch_id already seen is skipped and inserted=false is returned.
func (s *Store) IngestBatch(ctx context.Context, deviceID uuid.UUID, b statlyschema.Batch) (inserted bool, err error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	tag, err := tx.Exec(ctx,
		`INSERT INTO ingest_batches (batch_id, device_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		b.BatchID, deviceID)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() == 0 {
		// Already processed; commit the (empty) tx so last_seen updates elsewhere.
		return false, tx.Commit(ctx)
	}

	if err := s.encryptSensitive(&b.Metrics); err != nil {
		return false, err
	}
	if err := copyMetrics(ctx, tx, deviceID, b.Metrics); err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return true, nil
}

// encryptSensitive encrypts the opt-in free-text fields in place before they
// are written. Counts and timestamps stay plaintext for aggregation.
func (s *Store) encryptSensitive(m *statlyschema.Metrics) error {
	if s.cipher == nil {
		return nil
	}
	for i := range m.AppUsage {
		if err := s.cipher.EncryptPtr(m.AppUsage[i].Title); err != nil {
			return err
		}
	}
	for i := range m.Media {
		if err := s.cipher.EncryptPtr(m.Media[i].Title); err != nil {
			return err
		}
		if err := s.cipher.EncryptPtr(m.Media[i].Artist); err != nil {
			return err
		}
	}
	for i := range m.Bluetooth {
		if err := s.cipher.EncryptPtr(m.Bluetooth[i].Device); err != nil {
			return err
		}
		if err := s.cipher.EncryptPtr(m.Bluetooth[i].Address); err != nil {
			return err
		}
	}
	return nil
}

func copyMetrics(ctx context.Context, tx pgx.Tx, dev uuid.UUID, m statlyschema.Metrics) error {
	copies := []struct {
		table string
		cols  []string
		rows  [][]any
	}{
		{"input_metrics",
			[]string{"device_id", "bucket_start", "bucket_seconds", "context", "key_count", "click_count", "scroll_count", "move_distance"},
			rowsInput(dev, m.Input)},
		{"app_usage",
			[]string{"device_id", "bucket_start", "bucket_seconds", "app", "title", "active_seconds", "focus_count"},
			rowsApp(dev, m.AppUsage)},
		{"site_usage",
			[]string{"device_id", "bucket_start", "bucket_seconds", "domain", "active_seconds", "focus_count", "nav_count"},
			rowsSite(dev, m.SiteUsage)},
		{"system_metrics",
			[]string{"device_id", "bucket_start", "bucket_seconds", "cpu_pct", "mem_pct", "load1"},
			rowsSystem(dev, m.System)},
		{"power_metrics",
			[]string{"device_id", "bucket_start", "bucket_seconds", "battery_pct", "charging", "power_now_w"},
			rowsPower(dev, m.Power)},
		{"network_metrics",
			[]string{"device_id", "bucket_start", "bucket_seconds", "interface", "rx_bytes", "tx_bytes"},
			rowsNetwork(dev, m.Network)},
		{"session_events",
			[]string{"device_id", "at", "type"},
			rowsSession(dev, m.Sessions)},
		{"bluetooth_events",
			[]string{"device_id", "at", "type", "device", "address"},
			rowsBluetooth(dev, m.Bluetooth)},
		{"media_events",
			[]string{"device_id", "at", "type", "player", "title", "artist"},
			rowsMedia(dev, m.Media)},
	}
	for _, c := range copies {
		if len(c.rows) == 0 {
			continue
		}
		if _, err := tx.CopyFrom(ctx, pgx.Identifier{c.table}, c.cols, pgx.CopyFromRows(c.rows)); err != nil {
			return err
		}
	}
	return nil
}

func rowsInput(dev uuid.UUID, in []statlyschema.InputBucket) [][]any {
	out := make([][]any, len(in))
	for i, b := range in {
		out[i] = []any{dev, b.BucketStart, b.BucketSeconds, b.Context, b.KeyCount, b.ClickCount, b.ScrollCount, b.MoveDistance}
	}
	return out
}

func rowsApp(dev uuid.UUID, in []statlyschema.AppUsageBucket) [][]any {
	out := make([][]any, len(in))
	for i, b := range in {
		out[i] = []any{dev, b.BucketStart, b.BucketSeconds, b.App, b.Title, b.ActiveSeconds, b.FocusCount}
	}
	return out
}

func rowsSite(dev uuid.UUID, in []statlyschema.SiteUsageBucket) [][]any {
	out := make([][]any, len(in))
	for i, b := range in {
		out[i] = []any{dev, b.BucketStart, b.BucketSeconds, b.Domain, b.ActiveSeconds, b.FocusCount, b.NavCount}
	}
	return out
}

func rowsSystem(dev uuid.UUID, in []statlyschema.SystemBucket) [][]any {
	out := make([][]any, len(in))
	for i, b := range in {
		out[i] = []any{dev, b.BucketStart, b.BucketSeconds, b.CPUPct, b.MemPct, b.Load1}
	}
	return out
}

func rowsPower(dev uuid.UUID, in []statlyschema.PowerBucket) [][]any {
	out := make([][]any, len(in))
	for i, b := range in {
		out[i] = []any{dev, b.BucketStart, b.BucketSeconds, b.BatteryPct, b.Charging, b.PowerNowW}
	}
	return out
}

func rowsNetwork(dev uuid.UUID, in []statlyschema.NetworkBucket) [][]any {
	out := make([][]any, len(in))
	for i, b := range in {
		out[i] = []any{dev, b.BucketStart, b.BucketSeconds, b.Interface, b.RxBytes, b.TxBytes}
	}
	return out
}

func rowsSession(dev uuid.UUID, in []statlyschema.SessionEvent) [][]any {
	out := make([][]any, len(in))
	for i, e := range in {
		out[i] = []any{dev, e.At, string(e.Type)}
	}
	return out
}

func rowsBluetooth(dev uuid.UUID, in []statlyschema.BluetoothEvent) [][]any {
	out := make([][]any, len(in))
	for i, e := range in {
		out[i] = []any{dev, e.At, string(e.Type), e.Device, e.Address}
	}
	return out
}

func rowsMedia(dev uuid.UUID, in []statlyschema.MediaEvent) [][]any {
	out := make([][]any, len(in))
	for i, e := range in {
		out[i] = []any{dev, e.At, string(e.Type), e.Player, e.Title, e.Artist}
	}
	return out
}
