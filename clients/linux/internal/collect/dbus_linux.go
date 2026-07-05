//go:build linux

package collect

import (
	"sync"
)

// eventBuffer is a goroutine-safe scratch area for point-in-time collectors
// (session/media/bluetooth). A background listener appends; Flush drains under
// the agent loop. The generic payload is applied to the outgoing Metrics.
type eventBuffer[T any] struct {
	mu   sync.Mutex
	pend []T
}

func (b *eventBuffer[T]) add(v T) {
	b.mu.Lock()
	b.pend = append(b.pend, v)
	b.mu.Unlock()
}

// drain returns and clears the buffered events.
func (b *eventBuffer[T]) drain() []T {
	b.mu.Lock()
	out := b.pend
	b.pend = nil
	b.mu.Unlock()
	return out
}
