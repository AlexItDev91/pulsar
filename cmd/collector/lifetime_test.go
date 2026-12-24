//go:build !windows

package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	p "github.com/AlexItDev91/pulsar/internal/protocol"
	"github.com/AlexItDev91/pulsar/internal/stream"
)

func TestDockerSocketClosedAfterLastViewer(t *testing.T) {
	dir := t.TempDir()
	docker, err := net.Listen("unix", filepath.Join(dir, "d"))
	if err != nil {
		t.Fatal(err)
	}
	defer docker.Close()
	closed := make(chan struct{}, 1)
	server := http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/version" {
				io.WriteString(w, `{"ApiVersion":"1.45"}`)
				return
			}
			io.WriteString(w, "[]")
		}),
		ConnState: func(_ net.Conn, state http.ConnState) {
			if state == http.StateClosed {
				select {
				case closed <- struct{}{}:
				default:
				}
			}
		},
	}
	go server.Serve(docker)
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	l, err := stream.Listen(filepath.Join(dir, "v"))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	var hub stream.Hub
	go hub.Serve(ctx, l)
	viewer, err := net.Dial("unix", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer viewer.Close()
	session := hub.Wait(ctx)
	if session == nil {
		t.Fatal("viewer did not connect")
	}
	s := sampler{name: "demo", generation: "test", docker: docker.Addr().String()}
	done := make(chan error, 1)
	go func() { done <- s.collect(session, &hub) }()
	viewer.SetReadDeadline(time.Now().Add(3 * time.Second))
	frame, err := p.NewReader(viewer).Next()
	if err != nil || frame.Docker != p.OK {
		t.Fatal("failed to sample Docker", err)
	}
	viewer.Close()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	select {
	case <-closed:
	case <-time.After(time.Second):
		t.Fatal("Docker keep-alive socket still open after last viewer disconnected")
	}
}
