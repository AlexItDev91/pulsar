//go:build !linux && !windows

package access

import "context"

func setupAgent(context.Context) error { return nil }
