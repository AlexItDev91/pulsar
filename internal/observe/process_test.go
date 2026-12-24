package observe

import (
	"fmt"
	p "github.com/AlexItDev91/pulsar/internal/protocol"
	"github.com/AlexItDev91/pulsar/internal/stream"
	"testing"
)

func TestProcessStat(t *testing.T) {
	v, ok := parseProcess("42 (weird) name\x1b) S 1 2 3 4 5 6 7 8 9 10 21 9 0 0 0 0 1 0 123 8888 7", 4096)
	if !ok || v.ppid != 1 || v.pid != 42 || v.start != 123 || v.ticks != 30 || v.rss != 28672 || !p.ValidLabel(v.name) {
		t.Fatal(v, ok)
	}
	for _, s := range []string{"", "42 (bad", "1 (short) S", "0 (bad) S 1 2 3 4 5 6 7 8 9 10 21 9 0 0 0 0 1 0 123 8888 7"} {
		if _, ok := parseProcess(s, 4096); ok {
			t.Fatal(s)
		}
	}
}
func TestProcessRankings(t *testing.T) {
	var tracker Processes
	var list []processStat
	for i := 1; i <= 8; i++ {
		list = append(list, processStat{pid: i, start: 1, ticks: 20, rss: uint64(10-i) * 1024, name: fmt.Sprintf("p%d", i)})
	}
	first, live := tracker.rank(list, 1000, 100)
	if len(live) != 8 || live[7].PID != 8 {
		t.Fatal(live)
	}
	if len(first.CPU) != 0 || len(first.RAM) != 5 || first.RAM[0].PID != 1 {
		t.Fatal(first)
	}
	for i := range list {
		list[i].ticks += uint64(i + 1)
	}
	list[0].start = 99
	list[0].ticks = 999
	sample, _ := tracker.rank(list, 1200, 200)
	if len(sample.CPU) != 5 || sample.CPU[0].PID != 8 || sample.CPU[0].CPU.N != 4 || sample.RAM[0].CPU.State != p.Unknown {
		t.Fatal(sample)
	}
	list[0].start = 201
	list[0].ticks = 30
	next, _ := tracker.rank(list[:1], 1300, 300)
	if len(next.CPU) != 1 || next.CPU[0].CPU.N != 30 || sample.CPU[0].PID != 8 {
		t.Fatal(next)
	}
	if got, _ := tracker.rank(nil, 1350, 350); len(got.CPU)+len(got.RAM) != 0 {
		t.Fatal(got)
	}
}

func TestBoundedLiveList(t *testing.T) {
	var tracker Processes
	list := make([]processStat, p.MaxLiveProcesses+1)
	for i := range list {
		list[i] = processStat{pid: i + 1, name: "job", start: 1}
	}
	tracker.rank(list, 100, 10)
	list[len(list)-1].ticks = 10
	sample, live := tracker.rank(list, 200, 110)
	if !sample.Partial || len(live) != p.MaxLiveProcesses || live[0].PID != len(list) {
		t.Fatal("truncation lost busiest process")
	}
}

func TestLiveLimitKeepsMemoryLeaders(t *testing.T) {
	var tracker Processes
	const leaders = 10
	list := make([]processStat, p.MaxLiveProcesses+leaders)
	for i := range list {
		list[i] = processStat{pid: i + 1, name: "job", start: 1}
	}
	tracker.rank(list, 100, 10)
	for i := 0; i < p.MaxLiveProcesses; i++ {
		list[i].ticks = 1
	}
	for i := 0; i < leaders; i++ {
		list[p.MaxLiveProcesses+i].rss = 100
	}
	_, live := tracker.rank(list, 200, 20)
	seen := map[int]bool{}
	for _, r := range live {
		seen[r.PID] = true
	}
	if len(seen) != p.MaxLiveProcesses {
		t.Fatal("missing or duplicate processes")
	}
	for i := 1; i <= leaders; i++ {
		if !seen[i] || !seen[p.MaxLiveProcesses+i] {
			t.Fatalf("missing CPU or RAM leader %d", i)
		}
	}
}

func TestOnlyCollectorIdentifiesItself(t *testing.T) {
	var tracker Processes
	list := []processStat{{pid: 7, name: "collector", start: 2}, {pid: 11, name: "renamed", start: 1, self: true, rss: 100}}
	_, live := tracker.rank(list, 100, 50)
	if live[0].Name != "collector" || live[1].Name != p.CollectorName || live[1].CPU.State != p.Unknown {
		t.Fatal(live)
	}
	list[1].ticks = 1
	second, live := tracker.rank(list, 200, 150)
	if len(second.CPU) != 1 || second.CPU[0] != live[1] || live[1].Name != p.CollectorName || live[1].CPU.N != 1 || live[1].RSS != 100 {
		t.Fatal(second)
	}
}

func TestEmptyProcessNameInSnapshot(t *testing.T) {
	const fields = " S 1 2 3 4 5 6 7 8 9 10 21 9 0 0 0 0 1 0 123 8888 7"
	for _, tc := range []struct{ comm, want string }{{"worker", "worker"}, {"", "unnamed"}} {
		stat, ok := parseProcess("123 ("+tc.comm+")"+fields, 4096)
		if !ok {
			t.Fatalf("dropped valid process with comm %q", tc.comm)
		}
		var tracker Processes
		sample, live := tracker.rank([]processStat{stat}, 1000, 200)
		f := p.New("node", "boot", 1)
		sample.At = f.At
		f.Processes = &sample
		f.Live = live
		if _, err := stream.Encode(f); err != nil {
			t.Fatalf("comm %q: %v", tc.comm, err)
		}
		if len(live) != 1 || live[0].PID != 123 || live[0].Name != tc.want {
			t.Fatal(live)
		}
	}
}
