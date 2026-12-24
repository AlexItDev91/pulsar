//go:build !linux

package main

import "io"

// Only Linux supports the managed SSH viewer.
func reserveViewerSlot() (io.Closer, error) { return nil, nil }
