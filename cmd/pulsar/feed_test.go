package main

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	p "github.com/AlexItDev91/pulsar/internal/protocol"
)

type testConnection struct {
	frame  p.Frame
	end    error
	closed bool
}

func (c *testConnection) Next() (p.Frame, error) {
	if c.frame.Seq == 0 {
		return p.Frame{}, c.end
	}
	f := c.frame
	c.frame = p.Frame{}
	return f, nil
}
func (c *testConnection) Close()  { c.closed = true }
func immediate(int) time.Duration { return 0 }
func TestReconnectAfterSSHClosure(t *testing.T) {
	out := make(chan update, 20)
	var sessions []*testConnection
	feed := remoteFeed(func(context.Context) (connection, error) {
		if len(sessions) > 0 && !sessions[len(sessions)-1].closed {
			t.Fatal("overlapping sessions")
		}
		s := &testConnection{frame: p.New("node", "boot", uint64(len(sessions)+1)), end: io.EOF}
		if len(sessions) == 6 {
			s.end = p.ErrFrame
		}
		sessions = append(sessions, s)
		return s, nil
	}, immediate)
	if err := feed(t.Context(), out); !errors.Is(err, p.ErrFrame) || len(sessions) != 7 || !sessions[6].closed || len(out) != 13 {
		t.Fatalf("err %v sessions %d updates %d", err, len(sessions), len(out))
	}
	for i := range 13 {
		u := <-out
		if u.reconnecting != (i%2 == 1) || !u.reconnecting && u.frame.Seq != uint64(i/2+1) {
			t.Fatalf("update %d", i)
		}
	}
}
func TestRejectedSSHIsBounded(t *testing.T) {
	out := make(chan update, 10)
	attempts := 0
	feed := remoteFeed(func(context.Context) (connection, error) { attempts++; return &testConnection{end: io.EOF}, nil }, immediate)
	if err := feed(t.Context(), out); !errors.Is(err, io.EOF) || attempts != 5 {
		t.Fatalf("attempts %d err %v", attempts, err)
	}
}
func TestCancelReconnect(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	feed := remoteFeed(func(context.Context) (connection, error) { return &testConnection{end: io.EOF}, nil }, func(int) time.Duration { cancel(); return time.Hour })
	if err := feed(ctx, make(chan update, 1)); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
