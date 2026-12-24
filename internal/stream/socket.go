package stream

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"sync"
	"time"

	p "github.com/AlexItDev91/pulsar/internal/protocol"
)

const DefaultSocket = "/run/pulsar/metrics.sock"

// The parent directory must be private. Never unlink an existing path.
func Listen(path string) (net.Listener, error) {
	l, e := net.Listen("unix", path)
	if e != nil {
		return nil, e
	}
	if e = os.Chmod(path, 0600); e != nil {
		l.Close()
		return nil, e
	}
	return l, nil
}

type Hub struct {
	mu      sync.Mutex
	latest  []byte
	viewers map[chan []byte]struct{}
}

func Encode(f p.Frame) ([]byte, error) {
	if e := f.Validate(); e != nil {
		return nil, e
	}
	b, e := json.Marshal(f)
	if e != nil {
		return nil, e
	}
	if len(b) >= p.MaxFrame {
		return nil, p.ErrFrame
	}
	return append(b, '\n'), nil
}

func (h *Hub) Publish(f p.Frame) error {
	b, e := Encode(f)
	if e != nil {
		return e
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.latest = b
	for q := range h.viewers {
		// A lagging viewer can detect skipped snapshots by sequence number.
		select {
		case <-q:
		default:
		}
		q <- b
	}
	return nil
}
func (h *Hub) Serve(ctx context.Context, l net.Listener) error {
	stop := context.AfterFunc(ctx, func() { l.Close() })
	defer stop()
	for {
		c, e := l.Accept()
		if e != nil {
			return e
		}
		h.mu.Lock()
		if h.viewers == nil {
			h.viewers = make(map[chan []byte]struct{})
		}
		if len(h.viewers) >= 16 {
			h.mu.Unlock()
			c.Close()
			continue
		}
		q := make(chan []byte, 1)
		h.viewers[q] = struct{}{}
		if h.latest != nil {
			q <- h.latest
		}
		h.mu.Unlock()
		go h.send(ctx, c, q)
	}
}
func (h *Hub) send(ctx context.Context, c net.Conn, q chan []byte) {
	defer func() { c.Close(); h.mu.Lock(); delete(h.viewers, q); h.mu.Unlock() }()
	for {
		select {
		case <-ctx.Done():
			return
		case b := <-q:
			c.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if _, e := c.Write(b); e != nil {
				return
			}
		}
	}
}
