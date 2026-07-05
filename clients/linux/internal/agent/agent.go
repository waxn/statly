// Package agent orchestrates the Linux client: it starts collectors, rolls
// their output into per-bucket batches, buffers them locally, and uploads them
// to the server. Metric toggles are polled from the server so the device can be
// configured from the dashboard.
package agent

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/linusthoreson/statly/clients/linux/internal/collect"
	"github.com/linusthoreson/statly/clients/linux/internal/queue"
	"github.com/linusthoreson/statly/shared/statlyschema"
)

// version is stamped at build time and reported in each batch.
var Version = "dev"

// Agent ties together collectors, the local queue, and the uploader.
type Agent struct {
	cfg        Config
	q          *queue.Queue
	up         *uploader
	collectors []collect.Collector

	mu sync.RWMutex
	rc RemoteConfig
}

// New constructs an agent from config.
func New(cfg Config) *Agent {
	return &Agent{
		cfg: cfg,
		up:  newUploader(cfg.ServerURL, cfg.APIKey),
		rc:  ParseRemoteConfig(nil), // everything enabled until first poll
	}
}

// Run starts the agent and blocks until ctx is cancelled.
func (a *Agent) Run(ctx context.Context) error {
	q, err := queue.Open(a.cfg.QueuePath)
	if err != nil {
		return err
	}
	a.q = q
	defer q.Close()
	_ = q.Prune(ctx, time.Duration(a.cfg.QueueRetainDays)*24*time.Hour)

	// Best-effort initial config fetch.
	if rc, err := a.up.fetchConfig(ctx); err == nil {
		a.setRemoteConfig(rc)
	} else {
		slog.Warn("initial config fetch failed; defaulting to all enabled", "err", err)
	}

	// Start available collectors.
	for _, c := range collect.Default() {
		if err := c.Start(ctx); err != nil {
			slog.Warn("collector unavailable, skipping", "collector", c.Name(), "err", err)
			continue
		}
		a.collectors = append(a.collectors, c)
		slog.Info("collector started", "collector", c.Name())
	}
	defer a.stopCollectors()

	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); a.uploadLoop(ctx) }()
	go func() { defer wg.Done(); a.configLoop(ctx) }()

	a.sampleLoop(ctx) // blocks until ctx done
	wg.Wait()
	return nil
}

// sampleLoop flushes collectors into a batch once per bucket interval.
func (a *Agent) sampleLoop(ctx context.Context) {
	interval := time.Duration(a.cfg.BucketSeconds) * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	windowStart := time.Now()
	for {
		select {
		case <-ctx.Done():
			a.collectBatch(ctx, windowStart, time.Now()) // final partial flush
			return
		case now := <-ticker.C:
			a.collectBatch(ctx, windowStart, now)
			windowStart = now
		}
	}
}

// collectBatch flushes enabled collectors for [start,end) and enqueues a batch
// if it contains anything.
func (a *Agent) collectBatch(ctx context.Context, start, end time.Time) {
	seconds := int(end.Sub(start).Seconds())
	if seconds <= 0 {
		seconds = a.cfg.BucketSeconds
	}
	rc := a.remoteConfig()

	var m statlyschema.Metrics
	var discard statlyschema.Metrics
	for _, c := range a.collectors {
		target := &m
		if !rc.Enabled(c.Name()) {
			target = &discard // still flush to reset accumulators, but drop
		}
		c.Flush(target, start, seconds)
	}
	if metricsEmpty(&m) {
		return
	}

	batch := statlyschema.Batch{
		SchemaVersion: statlyschema.SchemaVersion,
		BatchID:       uuid.NewString(),
		Client:        statlyschema.Client{Kind: statlyschema.ClientLinux, Version: Version},
		Metrics:       m,
	}
	payload, err := json.Marshal(batch)
	if err != nil {
		slog.Error("marshal batch", "err", err)
		return
	}
	if err := a.q.Enqueue(ctx, batch.BatchID, payload); err != nil {
		slog.Error("enqueue batch", "err", err)
	}
}

// uploadLoop drains the queue to the server.
func (a *Agent) uploadLoop(ctx context.Context) {
	ticker := time.NewTicker(time.Duration(a.cfg.UploadSeconds) * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			a.drain(ctx)
		}
	}
}

func (a *Agent) drain(ctx context.Context) {
	items, err := a.q.Pending(ctx, 100)
	if err != nil {
		slog.Error("read queue", "err", err)
		return
	}
	for _, it := range items {
		res, err := a.up.upload(ctx, it.Payload)
		switch res {
		case uploadOK:
			_ = a.q.Delete(ctx, it.ID)
		case uploadDrop:
			slog.Warn("dropping rejected batch", "err", err)
			_ = a.q.Delete(ctx, it.ID)
		case uploadRetry:
			slog.Warn("upload failed, will retry", "err", err)
			return // stop; try again next tick to preserve order/backoff
		}
	}
}

// configLoop periodically refreshes metric toggles from the server.
func (a *Agent) configLoop(ctx context.Context) {
	ticker := time.NewTicker(time.Duration(a.cfg.ConfigPollSecs) * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if rc, err := a.up.fetchConfig(ctx); err == nil {
				a.setRemoteConfig(rc)
			}
		}
	}
}

func (a *Agent) stopCollectors() {
	for _, c := range a.collectors {
		c.Stop()
	}
}

func (a *Agent) remoteConfig() RemoteConfig {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.rc
}

func (a *Agent) setRemoteConfig(rc RemoteConfig) {
	a.mu.Lock()
	a.rc = rc
	a.mu.Unlock()
}

func metricsEmpty(m *statlyschema.Metrics) bool {
	return len(m.Input) == 0 && len(m.AppUsage) == 0 && len(m.SiteUsage) == 0 &&
		len(m.System) == 0 && len(m.Power) == 0 && len(m.Network) == 0 &&
		len(m.Sessions) == 0 && len(m.Bluetooth) == 0 && len(m.Media) == 0
}
