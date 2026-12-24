package protocol

import (
	"math"
	"time"
)

const (
	TopProcesses  = 5
	ProcessWindow = 5 * time.Minute
	MaxSamples    = int(ProcessWindow / time.Second)
)

// Start is the process start tick since boot. CPU is a share of the host.
type Process struct {
	PID   int
	Start uint64
	Name  string
	CPU   Metric
	RSS   uint64
}

type ProcessSample struct {
	At       time.Time
	HostCPU  Metric
	CPU, RAM []Process
	Partial  bool `json:",omitempty"`
}

type ProcessHistory []ProcessSample

// Samples are immutable once published. Keep both the time and size bounded.
func (h *ProcessHistory) Add(s ProcessSample) {
	a := *h
	if len(a) > 0 && !s.At.After(a[len(a)-1].At) {
		a = nil
	}
	for len(a) > 0 && (len(a) >= MaxSamples || s.At.Sub(a[0].At) >= ProcessWindow) {
		a = a[1:]
	}
	*h = append(a, s)
}

func validShare(v Metric) bool {
	return (v.State == Unknown && v.N == 0) || (v.State == OK && v.N >= 0 && v.N <= 100 && !math.IsNaN(v.N))
}

func (s ProcessSample) valid() bool {
	if s.At.IsZero() || !validShare(s.HostCPU) {
		return false
	}
	for i, rows := range [][]Process{s.CPU, s.RAM} {
		if len(rows) > TopProcesses {
			return false
		}
		for j, r := range rows {
			if r.PID <= 0 || len(r.Name) > 32 || !ValidLabel(r.Name) || !validShare(r.CPU) || i == 0 && r.CPU.State != OK {
				return false
			}
			for _, before := range rows[:j] {
				if before.PID == r.PID {
					return false
				}
			}
		}
	}
	return true
}

func (f Frame) validProcesses() bool {
	if f.Processes == nil {
		return len(f.Recent) == 0
	}
	if !f.Processes.At.Equal(f.At) || !f.Processes.valid() || len(f.Recent) >= MaxSamples {
		return false
	}
	last := f.At.Add(-ProcessWindow)
	for _, s := range f.Recent {
		if !s.At.After(last) || !s.At.Before(f.At) || !s.valid() {
			return false
		}
		last = s.At
	}
	return true
}
