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
	session    context.Context
	stop       context.CancelFunc
	ready      chan struct{}
	viewers    map[chan struct{}]struct{}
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

// Wait returns a shared sampling lifetime, canceled when the last viewer leaves.
func (h *Hub) Wait(ctx context.Context) context.Context {
	for ctx.Err() == nil {
		h.mu.Lock()
		session := h.session
		if session != nil {
			h.mu.Unlock()
			return session
		}
		if h.ready == nil {
			h.ready = make(chan struct{})
		}
		ready := h.ready
		h.mu.Unlock()
		select {
		case <-ctx.Done():
			return nil
		case <-ready:
		}
	}
	return nil
}

func (h *Hub) Publish(session context.Context, f p.Frame) error {
	if session.Err() != nil {
		return nil
	}
	b, e := Encode(f)
	if e != nil {
		return e
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if session != h.session {
		return nil
	}
	if f.Processes == nil || h.generation != f.Generation {
		h.history = nil
	}
	h.generation = f.Generation
	if f.Processes != nil {
		h.history.Add(*f.Processes)
	}
	h.latest = b
	for q := range h.viewers {
		select {
		case q <- struct{}{}:
		default:
		}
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
			h.viewers = make(map[chan struct{}]struct{})
		}
		if len(h.viewers) >= 16 {
			h.mu.Unlock()
			c.Close()
			continue
		}
		if len(h.viewers) == 0 {
			h.session, h.stop = context.WithCancel(ctx)
			if h.ready != nil {
				close(h.ready)
				h.ready = nil
			}
		}
		q := make(chan struct{}, 1)
		h.viewers[q] = struct{}{}
		if h.latest != nil {
			q <- struct{}{}
		}
		h.mu.Unlock()
		go h.send(ctx, c, q)
	}
}

func (h *Hub) snapshot(q chan struct{}, first bool) subscription {
	h.mu.Lock()
	defer h.mu.Unlock()
	// Coalesce any publication since the wake-up with this snapshot.
	select {
	case <-q:
	default:
	}
	sub := subscription{first: h.latest}
	if n := len(h.history); first && n > 1 {
		sub.recent = append(p.ProcessHistory(nil), h.history[:n-1]...)
	}
	return sub
}

type subscription struct {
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
func (h *Hub) send(ctx context.Context, c net.Conn, q chan struct{}) {
	defer func() {
		c.Close()
		h.mu.Lock()
		defer h.mu.Unlock()
		delete(h.viewers, q)
		if len(h.viewers) == 0 {
			h.stop()
			h.session, h.stop, h.latest = nil, nil, nil
		}
	}()
	closed := make(chan struct{})
	go func() {
		// The viewing protocol is one-way. EOF or input ends the subscription.
		var b [1]byte
		c.Read(b[:])
		close(closed)
	}()
	first := true
	for {
		select {
		case <-ctx.Done():
			return
		case <-closed:
			return
		case <-q:
			b := h.snapshot(q, first).initial()
			first = false
			c.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if _, e := c.Write(b); e != nil {
				return
			}
		}
	}
}
