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
	if flag.NArg() != 0 || (*demo && (*stdin || *socket != "")) || (*stdin && *socket != "") {
		return fmt.Errorf("select one source: --demo, --stdin or --socket PATH")
	}
	if !*demo && !*stdin && *socket == "" {
		flag.Usage()
		return nil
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
	_, mono := os.LookupEnv("NO_COLOR")
	d := terminal.Dashboard{Demo: *demo, ASCII: *ascii, Mono: mono}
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
	data := make(chan p.Frame)
	done := make(chan error, 1)
	var seq uint64
	if *demo {
		for seq = 1; seq <= 30; seq++ {
			d.Accept(terminal.DemoFrame(0, seq))
		}
	} else {
		go func() {
			r := p.NewReader(in)
			for {
				f, e := r.Next()
				if e != nil {
					done <- e
					return
				}
				select {
				case data <- f:
				case <-ctx.Done():
					return
				}
			}
		}()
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
		case f := <-data:
			d.Accept(f)
		case <-tick.C:
			if *demo {
				d.Accept(terminal.DemoFrame(d.Server, seq))
				seq++
			}
		case ev, ok := <-events:
			if !ok {
				return nil
			}
			switch key := ev.(type) {
			case *tcell.EventResize:
				s.Sync()
			case *tcell.EventKey:
				previous := d.Server
				if d.Key(key) {
					return nil
				}
				if *demo && d.Server != previous {
					seq = 2
				}
			}
		}
	}
}
