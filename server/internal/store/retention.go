package store

import (
	"context"
	"time"
)

// metricTables are purged by bucket_start; eventTables by at.
var metricTables = []string{
	"input_metrics", "app_usage", "site_usage",
	"system_metrics", "power_metrics", "network_metrics",
}
var eventTables = []string{"session_events", "bluetooth_events", "media_events"}

// PurgeOlderThan deletes time-series data older than cutoff and clears expired
// sessions and stale ingest-ledger rows. Portable to plain Postgres (no
// Timescale retention policy required).
func (s *Store) PurgeOlderThan(ctx context.Context, cutoff time.Time) error {
	for _, t := range metricTables {
		if _, err := s.pool.Exec(ctx, "DELETE FROM "+t+" WHERE bucket_start < $1", cutoff); err != nil {
			return err
		}
	}
	for _, t := range eventTables {
		if _, err := s.pool.Exec(ctx, "DELETE FROM "+t+" WHERE at < $1", cutoff); err != nil {
			return err
		}
	}
	if _, err := s.pool.Exec(ctx, "DELETE FROM ingest_batches WHERE received_at < $1", cutoff); err != nil {
		return err
	}
	if _, err := s.pool.Exec(ctx, "DELETE FROM sessions WHERE expires_at < now()"); err != nil {
		return err
	}
	return nil
}
