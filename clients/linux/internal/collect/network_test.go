//go:build linux

package collect

import "testing"

func TestDeltaU64(t *testing.T) {
	if got := deltaU64(5, 10); got != 5 {
		t.Fatalf("normal delta: want 5, got %d", got)
	}
	if got := deltaU64(10, 5); got != 0 { // counter reset -> 0, not underflow
		t.Fatalf("reset delta: want 0, got %d", got)
	}
}

func TestSkipIface(t *testing.T) {
	skip := map[string]bool{"lo": true, "docker0": true, "veth123": true, "virbr0": true}
	keep := []string{"eth0", "wlan0", "enp3s0", "wlp2s0"}
	for name, want := range skip {
		if skipIface(name) != want {
			t.Errorf("skipIface(%q) = %v, want %v", name, !want, want)
		}
	}
	for _, name := range keep {
		if skipIface(name) {
			t.Errorf("skipIface(%q) skipped a real interface", name)
		}
	}
}

// TestReadNetDev is a smoke test against the host's /proc/net/dev.
func TestReadNetDev(t *testing.T) {
	m, err := readNetDev()
	if err != nil {
		t.Fatalf("readNetDev: %v", err)
	}
	for iface, rxtx := range m {
		if iface == "lo" {
			t.Errorf("loopback should have been skipped")
		}
		_ = rxtx
	}
}
