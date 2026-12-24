//go:build !linux

package observe

import p "github.com/AlexItDev91/pulsar/internal/protocol"

type Host struct{}

func (*Host) Sample() p.Metrics {
	n := p.Missing(p.Unsupported)
	return p.Metrics{CPU: n, Memory: n, Capacity: n, Disk: n, DiskTotal: n, Read: n, Write: n, RX: n, TX: n}
}
