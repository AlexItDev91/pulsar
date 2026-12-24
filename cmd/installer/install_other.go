//go:build !linux

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "pulsar-installer: server installation requires Linux")
	os.Exit(1)
}
