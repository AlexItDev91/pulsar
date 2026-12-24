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
	mu         sync.Mutex
	latest     []byte
	history    p.ProcessHistory
	generation string
	viewers    map[chan []byte]struct{}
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
	if f.Processes == nil || h.generation != f.Generation {
		h.history = nil
	}
	h.generation = f.Generation
	if f.Processes != nil {
		h.history.Add(*f.Processes)
	}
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
		first := h.latest
		var recent p.ProcessHistory
		if n := len(h.history); n > 1 {
			recent = append(recent, h.history[:n-1]...)
		}
		h.mu.Unlock()
		// A slow connection cannot block sampling or drop its initial history.
		go h.send(ctx, c, subscription{q, first, recent})
	}
}

type subscription struct {
	queue  chan []byte
	first  []byte
	recent p.ProcessHistory
}

func (s subscription) initial() []byte {
	if len(s.recent) == 0 {
		return s.first
	}
	var f p.Frame
	if json.Unmarshal(s.first, &f) != nil {
		return s.first
	}
	f.Recent = s.recent
	for len(f.Recent) > 0 {
		if b, e := Encode(f); e == nil {
			return b
		}
		f.Recent = f.Recent[(len(f.Recent)+1)/2:]
	}
	return s.first
}
func (h *Hub) send(ctx context.Context, c net.Conn, sub subscription) {
	q := sub.queue
	defer func() { c.Close(); h.mu.Lock(); delete(h.viewers, q); h.mu.Unlock() }()
	if sub.first != nil {
		c.SetWriteDeadline(time.Now().Add(5 * time.Second))
		if _, e := c.Write(sub.initial()); e != nil {
			return
		}
		sub = subscription{}
	}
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
