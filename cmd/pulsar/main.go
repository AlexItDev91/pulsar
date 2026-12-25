package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/AlexItDev91/pulsar/internal/access"
	p "github.com/AlexItDev91/pulsar/internal/protocol"
	"github.com/AlexItDev91/pulsar/internal/terminal"
	"github.com/gdamore/tcell/v2"
)

func snapshot(in io.Reader, out io.Writer) error {
	f, e := p.NewReader(in).Next()
	if e != nil {
		return e
	}
	return json.NewEncoder(out).Encode(f)
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, "pulsar:", e)
		os.Exit(1)
	}
}
func run() error {
	demo := flag.Bool("demo", false, "explore fictional hosts without network access")
	stdin := flag.Bool("stdin", false, "read snapshots from standard input")
	socket := flag.String("socket", "", "local collector Unix socket")
	ascii := flag.Bool("ascii", false, "use only ASCII terminal glyphs")
	once := flag.Bool("once", false, "print one validated JSON snapshot and exit")
	flag.Parse()
	if flag.NArg() == 1 && flag.Arg(0) == access.InstallCommand {
		line, err := installCommand()
		if err == nil {
			fmt.Println(line)
		}
		return err
	}
	if (flag.NArg() != 0 && (*demo || *stdin || *socket != "")) || (*demo && (*stdin || *socket != "")) || (*stdin && *socket != "") {
		return fmt.Errorf("select one source: --demo, --stdin or --socket PATH")
	}
	_, mono := os.LookupEnv("NO_COLOR")
	d := terminal.Dashboard{Demo: *demo, ASCII: *ascii, Mono: mono}
	if !*demo && !*stdin && *socket == "" {
		return remote(flag.Args(), d, *once)
	}
	var in io.Reader = os.Stdin
	if *socket != "" {
		conn, e := net.DialTimeout("unix", *socket, 3*time.Second)
		if e != nil {
			return e
		}
		defer conn.Close()
		in = conn
	}
	if *once {
		if *demo {
			return json.NewEncoder(os.Stdout).Encode(terminal.DemoFrame(0, 1))
		}
		return snapshot(in, os.Stdout)
	}
	return display(&d, localFeed(p.NewReader(in)))
}
func display(d *terminal.Dashboard, feed streamFeed) error {
	s, e := tcell.NewScreen()
	if e != nil {
		return e
	}
	if e = s.Init(); e != nil {
		return e
	}
	defer s.Fini()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	events := make(chan tcell.Event, 8)
	go s.ChannelEvents(events, ctx.Done())
	data := make(chan update)
	done := make(chan error, 1)
	if d.Demo {
		for range 30 {
			d.AdvanceDemo()
		}
	} else {
		go func() { defer close(done); done <- feed(ctx, data) }()
		if d.Profile.ID != "" {
			defer func() { cancel(); <-done }()
		}
	}
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		d.Draw(s, time.Now())
		select {
		case <-ctx.Done():
			return nil
		case e := <-done:
			if e == io.EOF {
				return nil
			}
			return e
		case u := <-data:
			d.Reconnecting = u.reconnecting
			if !u.reconnecting {
				d.Accept(u.frame)
			}
		case <-tick.C:
			if d.Demo {
				d.AdvanceDemo()
			}
		case ev, ok := <-events:
			if !ok {
				return nil
			}
			switch key := ev.(type) {
			case *tcell.EventResize:
				s.Sync()
			case *tcell.EventKey:
				if d.Key(key) {
					return nil
				}
				if d.SwitchTo != "" {
					return errSwitchServer
				}
			}
		}
	}
}
