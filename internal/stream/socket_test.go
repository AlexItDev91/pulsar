//go:build !windows

package stream

import (
	"context"
	p "github.com/AlexItDev91/pulsar/internal/protocol"
	"net"
	"path/filepath"
	"testing"
	"time"
)

func TestSharedSocket(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p.sock")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	hub := new(Hub)
	listener, e := Listen(path)
	if e != nil {
		t.Fatal(e)
	}
	defer listener.Close()
	go hub.Serve(ctx, listener)
	if l, e := Listen(path); e == nil {
		l.Close()
		t.Fatal("overwrote live socket")
	}
	a, e := net.Dial("unix", path)
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	b, e := net.Dial("unix", path)
	if e != nil {
		t.Fatal(e)
	}
	defer b.Close()
	f := p.New("demo", "gen", 9)
	if e := hub.Publish(hub.Wait(ctx), f); e != nil {
		t.Fatal(e)
	}
	for _, c := range []net.Conn{a, b} {
		c.SetReadDeadline(time.Now().Add(time.Second))
		got, e := p.NewReader(c).Next()
		if e != nil || got.Seq != 9 {
			t.Fatal(e, got)
		}
	}
}

func TestProcessBacklogOnlyOnConnect(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	l, e := Listen(filepath.Join(t.TempDir(), "p.sock"))
	if e != nil {
		t.Fatal(e)
	}
	var h Hub
	go h.Serve(ctx, l)
	f := p.New("node", "boot", 1)
	start := f.At
	publish := func(n uint64) {
		f.Seq = n
		f.At = start.Add(time.Duration(n) * time.Second)
		f.Processes = &p.ProcessSample{At: f.At, CPU: []p.Process{{PID: int(n), Start: 1, Name: "worker", CPU: p.Value(80)}}}
		f.Live = f.Processes.CPU
		if e := h.Publish(h.Wait(ctx), f); e != nil {
			t.Fatal(e)
		}
	}
	anchor, err := net.Dial("unix", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer anchor.Close()
	publish(1)
	publish(2)
	c, e := net.Dial("unix", l.Addr().String())
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	c.SetReadDeadline(time.Now().Add(3 * time.Second))
	r := p.NewReader(c)
	first, e := r.Next()
	if e != nil || len(first.Live) != 1 || first.Live[0].PID != 2 || len(first.Recent) != 1 || first.Recent[0].CPU[0].PID != 1 {
		t.Fatal(e, first)
	}
	publish(3)
	next, e := r.Next()
	if e != nil || len(next.Recent) != 0 || next.Processes.CPU[0].PID != 3 {
		t.Fatal(e, next)
	}
}

func TestViewerLifetime(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	l, err := Listen(filepath.Join(t.TempDir(), "p.sock"))
	if err != nil {
		t.Fatal(err)
	}
	var h Hub
	go h.Serve(ctx, l)
	dial := func() net.Conn {
		c, e := net.Dial("unix", l.Addr().String())
		if e != nil {
			t.Fatal(e)
		}
		c.SetDeadline(time.Now().Add(time.Second))
		t.Cleanup(func() { c.Close() })
		return c
	}
	a := dial()
	session := h.Wait(ctx)
	if session == nil {
		t.Fatal("no subscriber")
	}
	f := p.New("node", "boot", 1)
	f.Processes = &p.ProcessSample{At: f.At}
	if e := h.Publish(session, f); e != nil {
		t.Fatal(e)
	}
	b := dial()
	if _, e := p.NewReader(b).Next(); e != nil {
		t.Fatal(e)
	}
	a.Close()
	if h.Wait(ctx) != session {
		t.Fatal("second subscriber restarted collection")
	}
	b.Close()
	select {
	case <-session.Done():
	case <-time.After(time.Second):
		t.Fatal("still active")
	}
	idle, stop := context.WithTimeout(ctx, 20*time.Millisecond)
	defer stop()
	if h.Wait(idle) != nil {
		t.Fatal("collecting while idle")
	}
	c := dial()
	next := h.Wait(ctx)
	if next == nil || next == session {
		t.Fatal("missing fresh session")
	}
	f.Seq++
	f.At = f.At.Add(time.Second)
	f.Processes = &p.ProcessSample{At: f.At}
	if e := h.Publish(next, f); e != nil {
		t.Fatal(e)
	}
	got, e := p.NewReader(c).Next()
	if e != nil || got.Seq != 2 || len(got.Recent) != 1 {
		t.Fatal(e, got)
	}
}
