//go:build linux

package collect

import (
	"context"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"

	"github.com/linusthoreson/statly/shared/statlyschema"
)

// SessionCollector records lock/unlock events from systemd-logind (system bus).
type SessionCollector struct {
	conn *dbus.Conn
	buf  eventBuffer[statlyschema.SessionEvent]
	sigs chan *dbus.Signal
}

func NewSessionCollector() *SessionCollector { return &SessionCollector{} }

func (c *SessionCollector) Name() string { return MetricSession }

func (c *SessionCollector) Start(ctx context.Context) error {
	conn, err := dbus.ConnectSystemBus()
	if err != nil {
		return err
	}
	// login1 emits Lock/Unlock on the session object interface.
	if err := conn.AddMatchSignal(
		dbus.WithMatchInterface("org.freedesktop.login1.Session"),
	); err != nil {
		conn.Close()
		return err
	}
	c.conn = conn
	c.sigs = make(chan *dbus.Signal, 32)
	conn.Signal(c.sigs)
	go c.listen(ctx)
	return nil
}

func (c *SessionCollector) listen(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case sig, ok := <-c.sigs:
			if !ok {
				return
			}
			var t statlyschema.SessionEventType
			switch {
			case strings.HasSuffix(sig.Name, ".Lock"):
				t = statlyschema.SessionLock
			case strings.HasSuffix(sig.Name, ".Unlock"):
				t = statlyschema.SessionUnlock
			default:
				continue
			}
			c.buf.add(statlyschema.SessionEvent{At: time.Now().UTC(), Type: t})
		}
	}
}

func (c *SessionCollector) Flush(m *statlyschema.Metrics, _ time.Time, _ int) {
	m.Sessions = append(m.Sessions, c.buf.drain()...)
}

func (c *SessionCollector) Stop() {
	if c.conn != nil {
		c.conn.Close()
	}
}
