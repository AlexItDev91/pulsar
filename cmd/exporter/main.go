package main

import (
	"flag"
	"fmt"
	"github.com/AlexItDev91/pulsar/internal/stream"
	"io"
	"net"
	"os"
	"time"
)

func main() {
	socket := flag.String("socket", stream.DefaultSocket, "collector Unix socket")
	flag.Parse()
	slot, e := reserveViewerSlot()
	if e != nil {
		fmt.Fprintln(os.Stderr, "viewer session unavailable")
		os.Exit(1)
	}
	if slot != nil {
		defer slot.Close()
	}
	c, e := net.DialTimeout("unix", *socket, 3*time.Second)
	if e != nil {
		fmt.Fprintln(os.Stderr, "collector unavailable")
		os.Exit(1)
	}
	defer c.Close()
	if _, e = io.Copy(os.Stdout, c); e != nil {
		fmt.Fprintln(os.Stderr, "stream interrupted")
	}
}
