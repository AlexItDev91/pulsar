package protocol

import (
	"testing"
	"time"
)

func TestProcessHistory(t *testing.T) {
	f := New("host", "boot", 1)
	sample := ProcessSample{At: f.At, HostCPU: Value(98), CPU: []Process{{PID: 12, Start: 1, Name: "php8.5", CPU: Value(72), RSS: 4096}}}
	f.Processes = &sample
	if f.Validate() != nil {
		t.Fatal("valid snapshot")
	}
	var history ProcessHistory
	history.Add(sample)
	next := ProcessSample{At: f.At.Add(time.Second)}
	history.Add(next)
	if len(history) != 2 || history[0].CPU[0].PID != 12 {
		t.Fatal(history)
	}
	history.Add(ProcessSample{At: f.At.Add(ProcessWindow)})
	if len(history) != 2 || len(history[0].CPU) != 0 {
		t.Fatal("expired sample retained")
	}
	sample.CPU[0].Name = "bad\x1b"
	if f.Validate() == nil {
		t.Fatal("unsafe name")
	}
	sample.CPU[0].Name = "ok"
	for _, value := range []float64{-1, 101} {
		sample.CPU[0].CPU = Value(value)
		if f.Validate() == nil {
			t.Fatal("invalid share")
		}
	}
	f.Processes = nil
	f.Recent = []ProcessSample{sample}
	if f.Validate() == nil {
		t.Fatal("invalid history")
	}
}

func TestLiveProcesses(t *testing.T) {
	f := New("node", "boot", 1)
	f.Processes = &ProcessSample{At: f.At}
	r := Process{PID: 7, PPID: 1, Name: "idle", CPU: Value(0)}
	f.Live = []Process{r}
	if f.Validate() != nil {
		t.Fatal("valid live process rejected")
	}
	for _, bad := range [][]Process{{r, r}, {{PID: 2, Name: "bad\x1b"}}, {{PID: 3, PPID: -1, Name: "idle"}}, {{PID: 4, Name: "idle", CPU: Value(101)}}} {
		f.Live = bad
		if f.Validate() == nil {
			t.Fatal(bad)
		}
	}
}

func TestCollectorValidation(t *testing.T) {
	s := ProcessSample{At: time.Now(), Collector: &Process{PID: 14, Name: CollectorName, CPU: Value(0)}}
	if !s.valid() {
		t.Fatal("rejected idle collector")
	}
	s.Collector.CPU = Value(101)
	if s.valid() {
		t.Fatal("accepted invalid CPU")
	}
	s.Collector.CPU = Value(0)
	s.Collector.Name = "other"
	if s.valid() {
		t.Fatal("accepted unrecognized collector name")
	}
}
