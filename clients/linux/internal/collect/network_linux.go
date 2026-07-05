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

// NetworkCollector reports per-interface byte deltas from /proc/net/dev. It
// skips loopback and virtual interfaces and emits deltas since the last flush.
type NetworkCollector struct {
	prev map[string][2]uint64 // iface -> {rx, tx}
}

func NewNetworkCollector() *NetworkCollector {
	return &NetworkCollector{prev: map[string][2]uint64{}}
}

func (c *NetworkCollector) Name() string { return MetricNetwork }

func (c *NetworkCollector) Start(context.Context) error {
	_, err := readNetDev()
	if err != nil {
		return err
	}
	c.prev, _ = readNetDev() // prime baseline
	return nil
}

func (c *NetworkCollector) Flush(m *statlyschema.Metrics, start time.Time, seconds int) {
	cur, err := readNetDev()
	if err != nil {
		return
	}
	for iface, rxtx := range cur {
		prev, ok := c.prev[iface]
		if !ok {
			continue // first sighting; wait for next window to get a delta
		}
		rx := deltaU64(prev[0], rxtx[0])
		tx := deltaU64(prev[1], rxtx[1])
		if rx == 0 && tx == 0 {
			continue
		}
		m.Network = append(m.Network, statlyschema.NetworkBucket{
			Bucket:    newBucket(start, seconds),
			Interface: iface,
			RxBytes:   int64(rx),
			TxBytes:   int64(tx),
		})
	}
	c.prev = cur
}

func (c *NetworkCollector) Stop() {}

// deltaU64 handles counter resets (reboot / wrap) by treating a decrease as 0.
func deltaU64(prev, cur uint64) uint64 {
	if cur < prev {
		return 0
	}
	return cur - prev
}

// readNetDev parses /proc/net/dev into iface -> {rxBytes, txBytes}, skipping
// loopback and common virtual interfaces.
func readNetDev() (map[string][2]uint64, error) {
	f, err := os.Open("/proc/net/dev")
	if err != nil {
		return nil, err
	}
	defer f.Close()

	out := map[string][2]uint64{}
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := s.Text()
		colon := strings.IndexByte(line, ':')
		if colon < 0 {
			continue // header lines
		}
		iface := strings.TrimSpace(line[:colon])
		if skipIface(iface) {
			continue
		}
		fields := strings.Fields(line[colon+1:])
		if len(fields) < 9 {
			continue
		}
		rx, _ := strconv.ParseUint(fields[0], 10, 64) // receive bytes
		tx, _ := strconv.ParseUint(fields[8], 10, 64) // transmit bytes
		out[iface] = [2]uint64{rx, tx}
	}
	return out, s.Err()
}

func skipIface(name string) bool {
	if name == "lo" {
		return true
	}
	for _, p := range []string{"docker", "veth", "br-", "virbr", "tun", "tap"} {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}
