//go:build linux

package collect

import (
	"context"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/linusthoreson/statly/shared/statlyschema"
)

// Linux input_event layout on 64-bit: timeval(16) + type(2) + code(2) + value(4).
const inputEventSize = 24

// evdev event types / code ranges we care about.
const (
	evKey = 0x01
	evRel = 0x02

	btnMisc  = 0x100 // codes >= this are buttons (mouse/etc), below are keys
	relX     = 0x00
	relY     = 0x01
	relHWhl  = 0x06
	relWheel = 0x08
)

// InputCollector counts key presses, clicks, scroll ticks, and pointer travel
// across all readable input devices. It records counts only — never which keys.
type InputCollector struct {
	keys    atomic.Int64
	clicks  atomic.Int64
	scrolls atomic.Int64
	movePx  atomic.Int64

	mu      sync.Mutex
	files   []*os.File
	wg      sync.WaitGroup
	started bool
}

func NewInputCollector() *InputCollector { return &InputCollector{} }

func (c *InputCollector) Name() string { return MetricInput }

func (c *InputCollector) Start(ctx context.Context) error {
	paths, _ := filepath.Glob("/dev/input/event*")
	for _, p := range paths {
		f, err := os.OpenFile(p, os.O_RDONLY, 0)
		if err != nil {
			continue // no permission for this device; skip it
		}
		c.files = append(c.files, f)
		c.wg.Add(1)
		go c.readLoop(f)
	}
	if len(c.files) == 0 {
		return errors.New("input: no readable /dev/input/event* devices (add user to the 'input' group)")
	}
	c.started = true
	return nil
}

func (c *InputCollector) readLoop(f *os.File) {
	defer c.wg.Done()
	buf := make([]byte, inputEventSize)
	for {
		n, err := f.Read(buf)
		if err != nil {
			return // file closed on Stop, or device removed
		}
		if n != inputEventSize {
			continue
		}
		etype := binary.LittleEndian.Uint16(buf[16:18])
		code := binary.LittleEndian.Uint16(buf[18:20])
		value := int32(binary.LittleEndian.Uint32(buf[20:24]))

		switch etype {
		case evKey:
			if value != 1 { // count key-down only, ignore release/autorepeat
				continue
			}
			if code >= btnMisc {
				c.clicks.Add(1)
			} else {
				c.keys.Add(1)
			}
		case evRel:
			switch code {
			case relWheel, relHWhl:
				c.scrolls.Add(1)
			case relX, relY:
				if value < 0 {
					value = -value
				}
				c.movePx.Add(int64(value))
			}
		}
	}
}

func (c *InputCollector) Flush(m *statlyschema.Metrics, start time.Time, seconds int) {
	keys := c.keys.Swap(0)
	clicks := c.clicks.Swap(0)
	scrolls := c.scrolls.Swap(0)
	move := int(c.movePx.Swap(0))

	// Skip empty windows to keep the DB sparse.
	if keys == 0 && clicks == 0 && scrolls == 0 && move == 0 {
		return
	}
	m.Input = append(m.Input, statlyschema.InputBucket{
		Bucket:       newBucket(start, seconds),
		KeyCount:     int(keys),
		ClickCount:   int(clicks),
		ScrollCount:  int(scrolls),
		MoveDistance: &move,
	})
}

func (c *InputCollector) Stop() {
	c.mu.Lock()
	for _, f := range c.files {
		_ = f.Close()
	}
	c.mu.Unlock()
	c.wg.Wait()
}
