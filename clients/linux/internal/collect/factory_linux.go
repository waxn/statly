//go:build linux

package collect

// Default returns the platform collectors in a stable order. Unavailable ones
// (no battery, no input permission) are dropped by the agent at Start.
func Default() []Collector {
	return []Collector{
		NewInputCollector(),
		NewSystemCollector(),
		NewPowerCollector(),
		NewNetworkCollector(),
		NewAppUsageCollector(),
		NewSessionCollector(),
		NewMediaCollector(),
		NewBluetoothCollector(),
	}
}
