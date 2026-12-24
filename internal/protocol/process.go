package protocol

import (
	"math"
	"sort"
	"time"
)

const (
	CollectorName    = "pulsar-collector"
	TopProcesses     = 5
	MaxLiveProcesses = 2048
	OverviewLimit    = 10
	ProcessWindow    = 5 * time.Minute
	MaxSamples       = int(ProcessWindow / time.Second)
)

// Start is the process start tick since boot. CPU is a share of the host.
type Process struct {
	PID   int
	PPID  int `json:",omitempty"`
	Start uint64
	Name  string
	CPU   Metric
	RSS   uint64
}

type ProcessSample struct {
	At        time.Time
	HostCPU   Metric
	Collector *Process `json:",omitempty"`
	CPU, RAM  []Process
	Partial   bool `json:",omitempty"`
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

func (r Process) valid() bool {
	return r.PID > 0 && r.PPID >= 0 && len(r.Name) <= 32 && ValidLabel(r.Name) && validShare(r.CPU)
}

func (s ProcessSample) valid() bool {
	if s.At.IsZero() || !validShare(s.HostCPU) {
		return false
	}
	if s.Collector != nil && (s.Collector.Name != CollectorName || !s.Collector.valid()) {
		return false
	}
	for i, rows := range [][]Process{s.CPU, s.RAM} {
		if len(rows) > TopProcesses {
			return false
		}
		for j, r := range rows {
			if !r.valid() || i == 0 && r.CPU.State != OK {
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
		return len(f.Recent) == 0 && len(f.Live) == 0
	}
	if !f.Processes.At.Equal(f.At) || !f.Processes.valid() || len(f.Recent) >= MaxSamples {
		return false
	}
	if len(f.Live) > MaxLiveProcesses {
		return false
	}
	seen := make(map[int]bool, len(f.Live))
	for _, r := range f.Live {
		if !r.valid() || seen[r.PID] {
			return false
		}
		seen[r.PID] = true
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

// SortLiveProcesses keeps collector truncation and dashboard tie breaks consistent.
func SortLiveProcesses(rows []Process, byMemory bool) {
	sort.Slice(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if byMemory && a.RSS != b.RSS {
			return a.RSS > b.RSS
		}
		if a.CPU.N != b.CPU.N {
			return a.CPU.N > b.CPU.N
		}
		if a.RSS != b.RSS {
			return a.RSS > b.RSS
		}
		return a.PID < b.PID
	})
}
