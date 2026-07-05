// Package collect implements the Linux agent's metric collectors. Each
// collector accumulates activity and, once per bucket interval, flushes a
// contribution to the outgoing batch. Collectors degrade gracefully: if a
// source is unavailable (permissions, missing hardware), the collector reports
// unavailable at start and is skipped rather than failing the agent.
package collect

import (
	"context"
	"time"

	"github.com/linusthoreson/statly/shared/statlyschema"
)

// Metric names double as config toggle keys (device config JSON uses these).
const (
	MetricInput     = "input"
	MetricSystem    = "system"
	MetricPower     = "power"
	MetricNetwork   = "network"
	MetricApp       = "app_usage"
	MetricSession   = "session"
	MetricMedia     = "media"
	MetricBluetooth = "bluetooth"
)

// Collector is one metric source.
type Collector interface {
	// Name is the metric/toggle key this collector produces.
	Name() string
	// Start begins any background work (e.g. reading input devices). It returns
	// an error if the source is unavailable, in which case the collector is
	// dropped by the agent.
	Start(ctx context.Context) error
	// Flush appends this collector's contribution for the elapsed window into
	// the batch and resets internal accumulators. It is called from the agent's
	// single loop goroutine.
	Flush(m *statlyschema.Metrics, bucketStart time.Time, bucketSeconds int)
	// Stop releases resources.
	Stop()
}

func newBucket(start time.Time, seconds int) statlyschema.Bucket {
	return statlyschema.Bucket{BucketStart: start.UTC(), BucketSeconds: seconds}
}
