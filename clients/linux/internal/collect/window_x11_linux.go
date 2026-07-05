//go:build linux

package collect

import (
	"bytes"
	"errors"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

// x11Source reads the focused app via EWMH _NET_ACTIVE_WINDOW + WM_CLASS.
type x11Source struct {
	conn         *xgb.Conn
	root         xproto.Window
	activeWindow xproto.Atom
}

func newX11Source() (*x11Source, error) {
	conn, err := xgb.NewConn()
	if err != nil {
		return nil, err
	}
	setup := xproto.Setup(conn)
	screen := setup.DefaultScreen(conn)

	atom, err := internAtom(conn, "_NET_ACTIVE_WINDOW")
	if err != nil {
		conn.Close()
		return nil, err
	}
	s := &x11Source{conn: conn, root: screen.Root, activeWindow: atom}
	if _, ok := s.activeApp(); !ok {
		// Still return it — some desktops have no active window momentarily.
		// But if the connection is fundamentally broken, surface that.
		if s.conn == nil {
			return nil, errors.New("x11: connection failed")
		}
	}
	return s, nil
}

func (s *x11Source) activeApp() (string, bool) {
	p, err := xproto.GetProperty(s.conn, false, s.root, s.activeWindow,
		xproto.AtomWindow, 0, 1).Reply()
	if err != nil || len(p.Value) < 4 {
		return "", false
	}
	win := xproto.Window(xgb.Get32(p.Value))
	if win == 0 {
		return "", false
	}
	// WM_CLASS is "instance\0class\0"; prefer the class (second field).
	cp, err := xproto.GetProperty(s.conn, false, win, xproto.AtomWmClass,
		xproto.AtomString, 0, 256).Reply()
	if err != nil || len(cp.Value) == 0 {
		return "", false
	}
	parts := bytes.Split(cp.Value, []byte{0})
	if len(parts) >= 2 && len(parts[1]) > 0 {
		return string(parts[1]), true
	}
	if len(parts[0]) > 0 {
		return string(parts[0]), true
	}
	return "", false
}

func (s *x11Source) close() {
	if s.conn != nil {
		s.conn.Close()
	}
}

func internAtom(conn *xgb.Conn, name string) (xproto.Atom, error) {
	reply, err := xproto.InternAtom(conn, true, uint16(len(name)), name).Reply()
	if err != nil {
		return 0, err
	}
	return reply.Atom, nil
}
