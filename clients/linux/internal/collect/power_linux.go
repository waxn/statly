//go:build linux

package collect

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/linusthoreson/statly/shared/statlyschema"
)

// PowerCollector reports battery percentage and charging state from
// /sys/class/power_supply. On desktops without a battery it reports
// unavailable at Start and is skipped.
type PowerCollector struct {
	battPath string
}

func NewPowerCollector() *PowerCollector { return &PowerCollector{} }

func (c *PowerCollector) Name() string { return MetricPower }

func (c *PowerCollector) Start(context.Context) error {
	// Find the first supply of type "Battery".
	supplies, _ := filepath.Glob("/sys/class/power_supply/*")
	for _, s := range supplies {
		if t, _ := os.ReadFile(filepath.Join(s, "type")); strings.TrimSpace(string(t)) == "Battery" {
			c.battPath = s
			return nil
		}
	}
	return errors.New("power: no battery found")
}

func (c *PowerCollector) Flush(m *statlyschema.Metrics, start time.Time, seconds int) {
	pct, ok := c.readInt("capacity")
	if !ok {
		return
	}
	status := c.readString("status") // Charging, Discharging, Full, Not charging
	charging := status == "Charging" || status == "Full"
	b := statlyschema.PowerBucket{
		Bucket:     newBucket(start, seconds),
		BatteryPct: clampPct(float64(pct)),
		Charging:   charging,
	}
	if uw, ok := c.readInt("power_now"); ok { // microwatts
		w := float64(uw) / 1e6
		b.PowerNowW = &w
	}
	m.Power = append(m.Power, b)
}

func (c *PowerCollector) Stop() {}

func (c *PowerCollector) readString(name string) string {
	b, err := os.ReadFile(filepath.Join(c.battPath, name))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func (c *PowerCollector) readInt(name string) (int, bool) {
	s := c.readString(name)
	if s == "" {
		return 0, false
	}
	v, err := strconv.Atoi(s)
	return v, err == nil
}
