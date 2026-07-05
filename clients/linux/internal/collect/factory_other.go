//go:build !linux

package collect

// Default returns no collectors on non-Linux platforms (the agent is Linux-only
// today; this stub keeps the package building elsewhere).
func Default() []Collector { return nil }
