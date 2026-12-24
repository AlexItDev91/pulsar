package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/AlexItDev91/pulsar/internal/observe"
	p "github.com/AlexItDev91/pulsar/internal/protocol"
	"github.com/AlexItDev91/pulsar/internal/stream"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run() error {
	name := flag.String("name", "local", "public host ID")
	path := flag.String("socket", stream.DefaultSocket, "Unix socket in an existing private directory")
	stdout := flag.Bool("stdout", false, "write snapshots directly to stdout instead of serving a socket")
	docker := flag.String("docker", "", "optional Docker Engine Unix socket path")
	groupSocket := flag.Bool("group-socket", false, "allow the service group to read the live stream")
	flag.Parse()
	if !p.ValidLabel(*name) {
		return fmt.Errorf("invalid host ID")
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	var hub stream.Hub
	done := make(chan error, 1)
	if !*stdout {
		l, e := stream.Listen(*path)
		if e != nil {
			return e
		}
		defer l.Close()
		if *groupSocket {
			if e = os.Chmod(*path, 0660); e != nil {
				return e
			}
		}
		go func() { done <- hub.Serve(ctx, l); cancel() }()
	}
	s := sampler{name: *name, docker: *docker, generation: strconv.FormatInt(time.Now().UnixNano(), 10)}
	if *stdout {
		return s.collect(ctx, nil)
	}
	for session := hub.Wait(ctx); session != nil; session = hub.Wait(ctx) {
		if err := s.collect(session, &hub); err != nil {
			return err
		}
	}
	if err := <-done; !errors.Is(err, net.ErrClosed) {
		return err
	}
	return nil
}

const liveInterval = 2500 * time.Millisecond

type sampler struct {
	name, docker, generation string
	seq                      uint64
}

func (s *sampler) collect(ctx context.Context, hub *stream.Hub) error {
	var host observe.Host
	var processes observe.Processes
	var engine *observe.Docker
	if s.docker != "" {
		engine = observe.NewDocker(s.docker)
		defer engine.CloseIdleConnections()
	}

	tick := time.NewTicker(liveInterval)
	defer tick.Stop()
	for ctx.Err() == nil {
		s.seq++
		f := p.New(s.name, s.generation, s.seq)
		f.Host = host.Sample()
		processes.Sample(&f)
		if engine != nil {
			engine.Sample(ctx, &f)
		} else {
			f.Docker = p.Disabled
		}
		if hub == nil {
			b, e := stream.Encode(f)
			if e != nil {
				return e
			}
			if _, e = os.Stdout.Write(b); e != nil {
				return e
			}
		} else if e := hub.Publish(ctx, f); e != nil {
			return e
		}
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
		}
	}
	return nil
}
