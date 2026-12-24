package terminal

import (
	"time"

	p "github.com/AlexItDev91/pulsar/internal/protocol"
)

const (
	loadWarning      = 80
	diskWarning      = 85
	loadCritical     = 95
	cpuWarningAfter  = 30 * time.Second
	cpuCriticalAfter = 2 * time.Minute
)

type severity uint8

const (
	healthy severity = iota
	unknown
	warning
	critical
)

func level(percent p.Metric, warnAt float64) severity {
	switch {
	case percent.State != p.OK:
		return unknown
	case percent.N >= loadCritical:
		return critical
	case percent.N >= warnAt:
		return warning
	default:
		return healthy
	}
}

func (l severity) label() string {
	return [...]string{healthy: "HEALTHY", unknown: "UNKNOWN", warning: "WARNING", critical: "CRITICAL"}[l]
}

func (l severity) color(normal int32) int32 {
	switch l {
	case warning:
		return amber
	case critical:
		return red
	default:
		return normal
	}
}

type hostStatus struct {
	cpu, ram, disk           severity
	highSince, criticalSince time.Time
	overall                  severity
}

func (h *hostStatus) accept(previous, current p.Frame) {
	if previous.Seq+1 != current.Seq || previous.Generation != current.Generation || previous.Name != current.Name || !current.At.After(previous.At) || previous.Stale(current.At) {
		h.highSince, h.criticalSince = time.Time{}, time.Time{}
	}
	m := current.Host
	h.cpu = level(m.CPU, loadWarning)
	h.ram = level(utilization(m.Memory, m.Capacity), loadWarning)
	h.disk = level(utilization(m.Disk, m.DiskTotal), diskWarning)
	h.overall = max(h.ram, h.disk, h.sustainedCPU(current.At))
}

// Track overlapping windows so a move from 95% to 90% preserves warning time.
func (h *hostStatus) sustainedCPU(at time.Time) severity {
	if h.cpu < critical {
		h.criticalSince = time.Time{}
	} else if h.criticalSince.IsZero() {
		h.criticalSince = at
	}
	if h.cpu < warning {
		h.highSince = time.Time{}
		return h.cpu
	}
	if h.highSince.IsZero() {
		h.highSince = at
	}
	if !h.criticalSince.IsZero() && at.Sub(h.criticalSince) >= cpuCriticalAfter {
		return critical
	}
	if at.Sub(h.highSince) >= cpuWarningAfter {
		return warning
	}
	return healthy
}
