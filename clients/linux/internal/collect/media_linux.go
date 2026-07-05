//go:build linux

package collect

import (
	"context"
	"time"

	"github.com/godbus/dbus/v5"

	"github.com/linusthoreson/statly/shared/statlyschema"
)

// MediaCollector records MPRIS play/pause/stop/track-change events (session
// bus). Track title/artist are intentionally NOT captured (privacy default).
type MediaCollector struct {
	conn *dbus.Conn
	buf  eventBuffer[statlyschema.MediaEvent]
	sigs chan *dbus.Signal
}

func NewMediaCollector() *MediaCollector { return &MediaCollector{} }

func (c *MediaCollector) Name() string { return MetricMedia }

func (c *MediaCollector) Start(ctx context.Context) error {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return err
	}
	if err := conn.AddMatchSignal(
		dbus.WithMatchInterface("org.freedesktop.DBus.Properties"),
		dbus.WithMatchMember("PropertiesChanged"),
		dbus.WithMatchObjectPath("/org/mpris/MediaPlayer2"),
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

func (c *MediaCollector) listen(ctx context.Context) {
	var last string // dedupe repeated PlaybackStatus
	for {
		select {
		case <-ctx.Done():
			return
		case sig, ok := <-c.sigs:
			if !ok {
				return
			}
			iface, changed := parsePropsChanged(sig)
			if iface != "org.mpris.MediaPlayer2.Player" {
				continue
			}
			v, ok := changed["PlaybackStatus"]
			if !ok {
				continue
			}
			status, _ := v.Value().(string)
			var t statlyschema.MediaEventType
			switch status {
			case "Playing":
				t = statlyschema.MediaPlay
			case "Paused":
				t = statlyschema.MediaPause
			case "Stopped":
				t = statlyschema.MediaStop
			default:
				continue
			}
			key := string(sig.Sender) + status
			if key == last {
				continue
			}
			last = key
			c.buf.add(statlyschema.MediaEvent{
				At: time.Now().UTC(), Type: t, Player: playerName(sig.Sender),
			})
		}
	}
}

func (c *MediaCollector) Flush(m *statlyschema.Metrics, _ time.Time, _ int) {
	m.Media = append(m.Media, c.buf.drain()...)
}

func (c *MediaCollector) Stop() {
	if c.conn != nil {
		c.conn.Close()
	}
}

// parsePropsChanged decodes an org.freedesktop.DBus.Properties.PropertiesChanged
// signal body: (interface string, changed map[string]Variant, invalidated []string).
func parsePropsChanged(sig *dbus.Signal) (iface string, changed map[string]dbus.Variant) {
	if len(sig.Body) < 2 {
		return "", nil
	}
	iface, _ = sig.Body[0].(string)
	changed, _ = sig.Body[1].(map[string]dbus.Variant)
	return iface, changed
}

// playerName derives a short player label from the DBus sender. The unique bus
// name is opaque, so we fall back to it; a future refinement can query Identity.
func playerName(sender string) string {
	if sender == "" {
		return "unknown"
	}
	return sender
}
