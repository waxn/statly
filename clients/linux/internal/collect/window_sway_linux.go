//go:build linux

package collect

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net"
	"time"
)

// swaySource reads the focused app via the sway/wlroots IPC socket.
type swaySource struct {
	socketPath string
}

const (
	swayMagic       = "i3-ipc"
	swayMsgGetTree  = 4
	swayDialTimeout = 500 * time.Millisecond
)

func newSwaySource(path string) (*swaySource, error) {
	s := &swaySource{socketPath: path}
	// Verify we can talk to it now so detection can fall through on failure.
	if _, ok := s.activeApp(); !ok {
		return nil, errors.New("sway: could not query tree")
	}
	return s, nil
}

func (s *swaySource) activeApp() (string, bool) {
	conn, err := net.DialTimeout("unix", s.socketPath, swayDialTimeout)
	if err != nil {
		return "", false
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(swayDialTimeout))

	if err := writeSwayMsg(conn, swayMsgGetTree, nil); err != nil {
		return "", false
	}
	payload, err := readSwayMsg(conn)
	if err != nil {
		return "", false
	}
	var root swayNode
	if err := json.Unmarshal(payload, &root); err != nil {
		return "", false
	}
	if n := findFocused(&root); n != nil {
		if n.AppID != "" {
			return n.AppID, true
		}
		if n.WindowProps.Class != "" {
			return n.WindowProps.Class, true
		}
	}
	return "", false
}

func (s *swaySource) close() {}

type swayNode struct {
	Focused     bool   `json:"focused"`
	AppID       string `json:"app_id"`
	WindowProps struct {
		Class string `json:"class"`
	} `json:"window_properties"`
	Nodes         []swayNode `json:"nodes"`
	FloatingNodes []swayNode `json:"floating_nodes"`
}

func findFocused(n *swayNode) *swayNode {
	if n.Focused {
		return n
	}
	for i := range n.Nodes {
		if f := findFocused(&n.Nodes[i]); f != nil {
			return f
		}
	}
	for i := range n.FloatingNodes {
		if f := findFocused(&n.FloatingNodes[i]); f != nil {
			return f
		}
	}
	return nil
}

func writeSwayMsg(w io.Writer, msgType uint32, payload []byte) error {
	header := make([]byte, len(swayMagic)+8)
	copy(header, swayMagic)
	binary.LittleEndian.PutUint32(header[6:10], uint32(len(payload)))
	binary.LittleEndian.PutUint32(header[10:14], msgType)
	if _, err := w.Write(header); err != nil {
		return err
	}
	if len(payload) > 0 {
		_, err := w.Write(payload)
		return err
	}
	return nil
}

func readSwayMsg(r io.Reader) ([]byte, error) {
	header := make([]byte, len(swayMagic)+8)
	if _, err := io.ReadFull(r, header); err != nil {
		return nil, err
	}
	length := binary.LittleEndian.Uint32(header[6:10])
	payload := make([]byte, length)
	if _, err := io.ReadFull(r, payload); err != nil {
		return nil, err
	}
	return payload, nil
}
