package observe

import (
	"strconv"
	"strings"
	"time"

	p "github.com/AlexItDev91/pulsar/internal/protocol"
)

type cpu struct{ total, idle uint64 }

func parseCPU(raw string) cpu {
	line, _, _ := strings.Cut(raw, "\n")
	f := strings.Fields(line)
	if len(f) < 9 || f[0] != "cpu" {
		return cpu{}
	}
	var c cpu
	// Guest ticks are included in user and nice already.
	for i, s := range f[1:9] {
		n, e := strconv.ParseUint(s, 10, 64)
		if e != nil {
			return cpu{}
		}
		c.total += n
		if i == 3 || i == 4 {
			c.idle += n
		}
	}
	return c
}
func cpuLoad(a, b cpu) p.Metric {
	if a.total == 0 || b.total <= a.total || b.idle < a.idle || b.idle-a.idle > b.total-a.total {
		return p.Metric{}
	}
	return p.Value(100 * float64((b.total-a.total)-(b.idle-a.idle)) / float64(b.total-a.total))
}
func parseMemory(raw string) p.Metrics {
	var m p.Metrics
	var available p.Metric
	for line := range strings.SplitSeq(raw, "\n") {
		f := strings.Fields(line)
		if len(f) != 3 || f[2] != "kB" {
			continue
		}
		n, e := strconv.ParseUint(f[1], 10, 64)
		if e != nil {
			continue
		}
		switch f[0] {
		case "MemTotal:":
			m.Capacity = p.Value(float64(n) * 1024)
		case "MemAvailable:":
			available = p.Value(float64(n) * 1024)
		}
	}
	if available.State == p.OK && m.Capacity.N >= available.N && m.Capacity.N > 0 {
		m.Memory = p.Value(m.Capacity.N - available.N)
	}
	return m
}

type counters struct {
	at                         time.Time
	nanos, rx, tx, read, write uint64
	network, block             bool
}

func rate(before, after uint64, elapsed time.Duration) p.Metric {
	if elapsed <= 0 || after < before {
		return p.Metric{}
	}
	return p.Value(float64(after-before) / elapsed.Seconds())
}
func (c counters) apply(prev counters, m *p.Metrics) {
	if prev.at.IsZero() {
		return
	}
	dt := c.at.Sub(prev.at)
	if c.network && prev.network {
		m.RX = rate(prev.rx, c.rx, dt)
		m.TX = rate(prev.tx, c.tx, dt)
	}
	if c.block && prev.block {
		m.Read = rate(prev.read, c.read, dt)
		m.Write = rate(prev.write, c.write, dt)
	}
}
