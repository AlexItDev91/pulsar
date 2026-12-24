package health

import (
	"fmt"
	"strconv"
	"strings"
)

func OOMCount(vm string) *uint64 {
	for _, line := range strings.Split(vm, "\n") {
		if v, ok := strings.CutPrefix(line, "oom_kill "); ok {
			n, err := strconv.ParseUint(strings.TrimSpace(v), 10, 64)
			if err == nil {
				return &n
			}
		}
	}
	return nil
}
func Pressure(data string) *float64 {
	for _, line := range strings.Split(data, "\n") {
		if !strings.HasPrefix(line, "full ") {
			continue
		}
		for _, field := range strings.Fields(line) {
			if v, ok := strings.CutPrefix(field, "avg60="); ok {
				pct, err := strconv.ParseFloat(v, 64)
				if err == nil && pct >= 0 && pct <= 100 {
					return &pct
				}
			}
		}
	}
	return nil
}

const Event Level = "EVENT"

type Reboot struct{}

func (Reboot) Key() string { return "reboot" }
func (Reboot) Evaluate(f Facts, _ Level) Result {
	if f.Previous.Boot == "" || f.Boot == "" {
		return Result{}
	}
	if f.Previous.Boot != f.Boot {
		return Result{Event, "INFO · host reboot detected"}
	}
	return Result{}
}

type OOM struct{}

func (OOM) Key() string { return "oom" }
func (OOM) Evaluate(f Facts, _ Level) Result {
	if f.Boot == "" || f.Boot != f.Previous.Boot || f.OOM == nil || f.Previous.OOM == nil || *f.OOM <= *f.Previous.OOM {
		return Result{}
	}
	return Result{Event, fmt.Sprintf("CRITICAL · OOM kills +%d", *f.OOM-*f.Previous.OOM)}
}

type Memory struct{}

func (Memory) Key() string { return "memory" }

const (
	stallLimit    = 10
	stallRecovery = 5
)

func (Memory) Evaluate(f Facts, last Level) Result {
	if f.Stall == nil {
		return Result{}
	}
	level := Normal
	if *f.Stall >= stallLimit || (last == Critical && *f.Stall >= stallRecovery) {
		level = Critical
	}
	return Result{level, fmt.Sprintf("memory pressure (full avg60) %.2f%%", *f.Stall)}
}
