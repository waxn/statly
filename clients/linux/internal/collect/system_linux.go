//go:build linux

package collect

import (
	"bufio"
	"context"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/linusthoreson/statly/shared/statlyschema"
)

// SystemCollector reports CPU and memory utilisation from /proc.
type SystemCollector struct {
	prevIdle, prevTotal uint64
	haveCPU             bool
}

func NewSystemCollector() *SystemCollector { return &SystemCollector{} }

func (c *SystemCollector) Name() string { return MetricSystem }

func (c *SystemCollector) Start(context.Context) error {
	// Prime the CPU baseline so the first Flush produces a real delta.
	idle, total, err := readCPU()
	if err != nil {
		return err
	}
	c.prevIdle, c.prevTotal, c.haveCPU = idle, total, true
	return nil
}

func (c *SystemCollector) Flush(m *statlyschema.Metrics, start time.Time, seconds int) {
	cpuPct := c.cpuPercent()
	memPct := readMemPercent()
	b := statlyschema.SystemBucket{
		Bucket: newBucket(start, seconds),
		CPUPct: round2(cpuPct),
		MemPct: round2(memPct),
	}
	if l, ok := readLoad1(); ok {
		b.Load1 = &l
	}
	m.System = append(m.System, b)
}

func (c *SystemCollector) Stop() {}

func (c *SystemCollector) cpuPercent() float64 {
	idle, total, err := readCPU()
	if err != nil || !c.haveCPU {
		return 0
	}
	dTotal := float64(total - c.prevTotal)
	dIdle := float64(idle - c.prevIdle)
	c.prevIdle, c.prevTotal = idle, total
	if dTotal <= 0 {
		return 0
	}
	pct := (1 - dIdle/dTotal) * 100
	return clampPct(pct)
}

// readCPU returns idle and total jiffies from the aggregate /proc/stat line.
func readCPU() (idle, total uint64, err error) {
	f, err := os.Open("/proc/stat")
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	if !s.Scan() {
		return 0, 0, s.Err()
	}
	fields := strings.Fields(s.Text()) // cpu user nice system idle iowait irq softirq steal ...
	for i := 1; i < len(fields); i++ {
		v, _ := strconv.ParseUint(fields[i], 10, 64)
		total += v
		if i == 4 || i == 5 { // idle + iowait
			idle += v
		}
	}
	return idle, total, nil
}

func readMemPercent() float64 {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return 0
	}
	defer f.Close()
	var memTotal, memAvail float64
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := s.Text()
		switch {
		case strings.HasPrefix(line, "MemTotal:"):
			memTotal = parseKB(line)
		case strings.HasPrefix(line, "MemAvailable:"):
			memAvail = parseKB(line)
		}
	}
	if memTotal <= 0 {
		return 0
	}
	return clampPct((1 - memAvail/memTotal) * 100)
}

func readLoad1() (float64, bool) {
	b, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return 0, false
	}
	fields := strings.Fields(string(b))
	if len(fields) == 0 {
		return 0, false
	}
	v, err := strconv.ParseFloat(fields[0], 64)
	return v, err == nil
}

func parseKB(line string) float64 {
	fields := strings.Fields(line) // "MemTotal:  16384000 kB"
	if len(fields) < 2 {
		return 0
	}
	v, _ := strconv.ParseFloat(fields[1], 64)
	return v
}

func clampPct(p float64) float64 {
	if p < 0 {
		return 0
	}
	if p > 100 {
		return 100
	}
	return p
}

func round2(f float64) float64 {
	return float64(int64(f*100+0.5)) / 100
}
