package main

import (
	"context"
	"flag"
	"fmt"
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
		go func() { done <- hub.Serve(ctx, l) }()
	}
	var host observe.Host
	var processes observe.Processes
	var engine *observe.Docker
	if *docker != "" {
		engine = observe.NewDocker(*docker)
	}
	generation := strconv.FormatInt(time.Now().UnixNano(), 10)
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for seq := uint64(1); ; seq++ {
		f := p.New(*name, generation, seq)
		f.Host = host.Sample()
		processes.Sample(&f)
		if engine != nil {
			engine.Sample(ctx, &f)
		} else {
			f.Docker = p.Disabled
		}
		if *stdout {
			b, e := stream.Encode(f)
			if e != nil {
				return e
			}
			if _, e = os.Stdout.Write(b); e != nil {
				return e
			}
		} else if e := hub.Publish(f); e != nil {
			return e
		}
		select {
		case <-ctx.Done():
			return nil
		case e := <-done:
			if ctx.Err() != nil {
				return nil
			}
			return e
		case <-tick.C:
		}
	}
}
