//go:build linux

package collect

import (
	"context"
	"time"

	"github.com/godbus/dbus/v5"

	"github.com/linusthoreson/statly/shared/statlyschema"
)

// BluetoothCollector records device connect/disconnect events from BlueZ
// (system bus). Device names/addresses are NOT captured (privacy default).
type BluetoothCollector struct {
	conn *dbus.Conn
	buf  eventBuffer[statlyschema.BluetoothEvent]
	sigs chan *dbus.Signal
}

func NewBluetoothCollector() *BluetoothCollector { return &BluetoothCollector{} }

func (c *BluetoothCollector) Name() string { return MetricBluetooth }

func (c *BluetoothCollector) Start(ctx context.Context) error {
	conn, err := dbus.ConnectSystemBus()
	if err != nil {
		return err
	}
	if err := conn.AddMatchSignal(
		dbus.WithMatchInterface("org.freedesktop.DBus.Properties"),
		dbus.WithMatchMember("PropertiesChanged"),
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

func (c *BluetoothCollector) listen(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case sig, ok := <-c.sigs:
			if !ok {
				return
			}
			iface, changed := parsePropsChanged(sig)
			if iface != "org.bluez.Device1" {
				continue
			}
			v, ok := changed["Connected"]
			if !ok {
				continue
			}
			connected, _ := v.Value().(bool)
			t := statlyschema.BluetoothDisconnect
			if connected {
				t = statlyschema.BluetoothConnect
			}
			c.buf.add(statlyschema.BluetoothEvent{At: time.Now().UTC(), Type: t})
		}
	}
}

func (c *BluetoothCollector) Flush(m *statlyschema.Metrics, _ time.Time, _ int) {
	m.Bluetooth = append(m.Bluetooth, c.buf.drain()...)
}

func (c *BluetoothCollector) Stop() {
	if c.conn != nil {
		c.conn.Close()
	}
}
