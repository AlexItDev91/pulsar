package protocol

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestFrames(t *testing.T) {
	f := New("sample", "boot", 1)
	f.Host.CPU = Value(0)
	f.Host.Memory = Missing(Unsupported)
	f.Host.Disk = Missing(Disabled)
	raw, _ := json.Marshal(f)
	r := NewReader(strings.NewReader(string(raw) + "\n" + string(raw) + "\n"))
	first, err := r.Next()
	if err != nil || first.Host.CPU.State != OK || first.Host.Memory.State != Unsupported || first.Host.Disk.State != Disabled || first.Host.RX.State != Unknown {
		t.Fatal(first, err)
	}
	if _, err = r.Next(); err == nil {
		t.Fatal("duplicate sequence accepted")
	}
	if !first.Stale(first.At.Add(time.Minute)) {
		t.Fatal("old data marked fresh")
	}
}

func TestRejectInvalid(t *testing.T) {
	for _, change := range []func(*Frame){
		func(f *Frame) { f.Items = []Item{{ID: "api", Project: "app", Name: "worker", Environment: "bad\x1b"}} },
		func(f *Frame) { f.Version++ }, func(f *Frame) { f.Name = "bad\x1b[2J" },
		func(f *Frame) { f.Host.Memory = Value(-1) }, func(f *Frame) { f.Host.CPU = Metric{State: "bad"} },
		func(f *Frame) {
			f.Items = []Item{{ID: "a", Name: "job", Project: "ops"}, {ID: "a", Name: "b", Project: "ops"}}
		},
	} {
		f := New("node", "boot", 1)
		change(&f)
		b, _ := json.Marshal(f)
		if _, e := NewReader(strings.NewReader(string(b))).Next(); e == nil {
			t.Fatalf("accepted %s", b)
		}
	}
	if _, err := NewReader(strings.NewReader(strings.Repeat(" ", MaxFrame+1))).Next(); err == nil {
		t.Fatal("oversized frame")
	}
}
