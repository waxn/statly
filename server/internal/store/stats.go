package store

import (
	"context"
	"time"
)

// InputPoint is one time bucket of aggregated input activity.
type InputPoint struct {
	Bucket  time.Time `json:"bucket"`
	Keys    int64     `json:"keys"`
	Clicks  int64     `json:"clicks"`
	Scrolls int64     `json:"scrolls"`
}

// NameSeconds is a labelled duration (top apps/sites).
type NameSeconds struct {
	Name    string `json:"name"`
	Seconds int64  `json:"seconds"`
}

// Overview holds headline totals for a time range.
type Overview struct {
	Keys        int64   `json:"keys"`
	Clicks      int64   `json:"clicks"`
	AppSeconds  int64   `json:"app_seconds"`
	SiteSeconds int64   `json:"site_seconds"`
	AvgCPU      float64 `json:"avg_cpu"`
}

// InputTimeSeries buckets input counts by the given interval over [from,to).
// date_bin (Postgres 14+) keeps this portable to plain Postgres.
func (s *Store) InputTimeSeries(ctx context.Context, from, to time.Time, interval time.Duration) ([]InputPoint, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT date_bin($1::interval, bucket_start, $2) AS b,
		       COALESCE(sum(key_count),0), COALESCE(sum(click_count),0), COALESCE(sum(scroll_count),0)
		  FROM input_metrics
		 WHERE bucket_start >= $2 AND bucket_start < $3
		 GROUP BY b ORDER BY b`,
		interval.String(), from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []InputPoint
	for rows.Next() {
		var p InputPoint
		if err := rows.Scan(&p.Bucket, &p.Keys, &p.Clicks, &p.Scrolls); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// TopApps returns the apps with the most active time over [from,to).
func (s *Store) TopApps(ctx context.Context, from, to time.Time, limit int) ([]NameSeconds, error) {
	return s.topBy(ctx, `
		SELECT app, sum(active_seconds) AS s FROM app_usage
		 WHERE bucket_start >= $1 AND bucket_start < $2
		 GROUP BY app ORDER BY s DESC LIMIT $3`, from, to, limit)
}

// TopSites returns the domains with the most active time over [from,to).
func (s *Store) TopSites(ctx context.Context, from, to time.Time, limit int) ([]NameSeconds, error) {
	return s.topBy(ctx, `
		SELECT domain, sum(active_seconds) AS s FROM site_usage
		 WHERE bucket_start >= $1 AND bucket_start < $2
		 GROUP BY domain ORDER BY s DESC LIMIT $3`, from, to, limit)
}

func (s *Store) topBy(ctx context.Context, sql string, from, to time.Time, limit int) ([]NameSeconds, error) {
	rows, err := s.pool.Query(ctx, sql, from, to, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []NameSeconds
	for rows.Next() {
		var ns NameSeconds
		if err := rows.Scan(&ns.Name, &ns.Seconds); err != nil {
			return nil, err
		}
		out = append(out, ns)
	}
	return out, rows.Err()
}

// Overview computes headline totals over [from,to).
func (s *Store) Overview(ctx context.Context, from, to time.Time) (Overview, error) {
	var o Overview
	err := s.pool.QueryRow(ctx, `
		SELECT
		  COALESCE((SELECT sum(key_count)   FROM input_metrics WHERE bucket_start >= $1 AND bucket_start < $2), 0),
		  COALESCE((SELECT sum(click_count) FROM input_metrics WHERE bucket_start >= $1 AND bucket_start < $2), 0),
		  COALESCE((SELECT sum(active_seconds) FROM app_usage  WHERE bucket_start >= $1 AND bucket_start < $2), 0),
		  COALESCE((SELECT sum(active_seconds) FROM site_usage WHERE bucket_start >= $1 AND bucket_start < $2), 0),
		  COALESCE((SELECT avg(cpu_pct) FROM system_metrics    WHERE bucket_start >= $1 AND bucket_start < $2), 0)
	`, from, to).Scan(&o.Keys, &o.Clicks, &o.AppSeconds, &o.SiteSeconds, &o.AvgCPU)
	return o, err
}
