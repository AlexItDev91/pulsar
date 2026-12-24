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
