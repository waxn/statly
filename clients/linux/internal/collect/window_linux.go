//go:build linux

package collect

import (
	"context"
	"errors"
	"os"
	"sync"
	"time"

	"github.com/linusthoreson/statly/shared/statlyschema"
)

// windowPollInterval is how often the active window is sampled.
const windowPollInterval = 2 * time.Second

// windowSource abstracts the desktop-specific way to read the focused app.
type windowSource interface {
	activeApp() (string, bool)
	close()
}

// AppUsageCollector attributes foreground time to applications by polling the
// active window. Backends: sway (wlroots IPC) and X11. On unsupported desktops
// (e.g. GNOME/KDE Wayland without a backend) it reports unavailable and the
// agent skips it. Window titles are NOT captured (privacy default).
type AppUsageCollector struct {
	src windowSource

	mu      sync.Mutex
	seconds map[string]int
	focus   map[string]int
	last    string
}

func NewAppUsageCollector() *AppUsageCollector {
	return &AppUsageCollector{seconds: map[string]int{}, focus: map[string]int{}}
}

func (c *AppUsageCollector) Name() string { return MetricApp }

func (c *AppUsageCollector) Start(ctx context.Context) error {
	src, err := detectWindowSource()
	if err != nil {
		return err
	}
	c.src = src
	go c.poll(ctx)
	return nil
}

func (c *AppUsageCollector) poll(ctx context.Context) {
	ticker := time.NewTicker(windowPollInterval)
	defer ticker.Stop()
	step := int(windowPollInterval / time.Second)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			app, ok := c.src.activeApp()
			if !ok || app == "" {
				continue
			}
			c.mu.Lock()
			c.seconds[app] += step
			if app != c.last {
				c.focus[app]++
				c.last = app
			}
			c.mu.Unlock()
		}
	}
}

func (c *AppUsageCollector) Flush(m *statlyschema.Metrics, start time.Time, seconds int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for app, secs := range c.seconds {
		m.AppUsage = append(m.AppUsage, statlyschema.AppUsageBucket{
			Bucket:        newBucket(start, seconds),
			App:           app,
			ActiveSeconds: secs,
			FocusCount:    c.focus[app],
		})
	}
	c.seconds = map[string]int{}
	c.focus = map[string]int{}
}

func (c *AppUsageCollector) Stop() {
	if c.src != nil {
		c.src.close()
	}
}

// detectWindowSource picks a backend based on the environment.
func detectWindowSource() (windowSource, error) {
	if sock := os.Getenv("SWAYSOCK"); sock != "" {
		if s, err := newSwaySource(sock); err == nil {
			return s, nil
		}
	}
	if os.Getenv("DISPLAY") != "" {
		if s, err := newX11Source(); err == nil {
			return s, nil
		}
	}
	return nil, errors.New("app_usage: no supported window source (need sway IPC or X11; GNOME/KDE backends pending)")
}
