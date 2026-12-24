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
	if e := hub.Publish(f); e != nil {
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
		if e := h.Publish(f); e != nil {
			t.Fatal(e)
		}
	}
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
