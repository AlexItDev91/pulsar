package terminal

import (
	"math"
	"strings"
	"testing"

	p "github.com/AlexItDev91/pulsar/internal/protocol"
	"github.com/gdamore/tcell/v2"
)

func TestProjectSumOverflow(t *testing.T) {
	f := p.New("node", "boot", 1)
	for _, id := range []string{"api", "db"} {
		f.Items = append(f.Items, p.Item{ID: id, Name: id, Project: "demo", Running: true, Metrics: p.Metrics{CPU: p.Value(math.MaxFloat64), Memory: p.Value(20)}})
	}
	if err := f.Validate(); err != nil {
		t.Fatal(err)
	}
	d := Dashboard{grouped: true}
	d.Accept(f)
	got := d.rows()[0].metrics
	if got.CPU.State != p.Unknown || got.Memory != p.Value(40) {
		t.Fatalf("project totals: %+v", got)
	}
}

func TestGraphFiniteMax(t *testing.T) {
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	defer s.Fini()
	c := canvas{Screen: s, w: 4, h: 1, ascii: true}
	c.graph(0, 0, cyan, series{ceiling: math.MaxFloat64, samples: []p.Metric{p.Value(0), p.Value(math.MaxFloat64 / 2), p.Value(math.MaxFloat64)}})
	for x, want := range ".+@" {
		if got, _, _ := s.Get(x, 0); got != string(want) {
			t.Fatalf("column %d: got %q, want %q", x, got, want)
		}
	}
}

func TestUtilizationHistoryUsesFixedPercentages(t *testing.T) {
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	defer s.Fini()
	s.SetSize(120, 24)
	var d Dashboard
	f := DemoFrame(0, 1)
	f.Docker = p.Disabled
	f.Items = nil
	f.Host.CPU = p.Value(25)
	f.Host.Memory = p.Value(52)
	f.Host.Capacity = p.Value(100)
	f.Host.Disk = p.Value(750)
	f.Host.DiskTotal = p.Value(1000)
	f.Host.Read = p.Value(50 * mib)
	d.Accept(f)
	check := func(x, y int, want string) {
		t.Helper()
		for i, r := range []rune(want) {
			if got, _, _ := s.Get(x+i, y); got != string(r) {
				t.Errorf("cell (%d,%d) = %q, want %q", x+i, y, got, r)
			}
		}
	}
	d.Draw(s, f.At)
	check(10, 14, "▂")
	check(10, 15, "▄")
	f.Seq++
	f.Host.Capacity = p.Value(200)
	f.Host.Read = p.Value(100 * mib)
	d.Accept(f)
	f.Seq++
	f.Host.Capacity = p.Value(0)
	f.Host.CPU = p.Value(100)
	d.Accept(f)
	f.Seq += 2
	f.Host.Capacity = p.Metric{}
	f.Host.CPU = p.Value(0)
	d.Accept(f)
	d.Draw(s, f.At)
	check(10, 14, "▂▂█ ·")
	check(10, 15, "▄▂   ")
	check(10, 16, "▅██ █")
	d.detail = "@host"
	d.Draw(s, f.At)
	check(88, 8, "▂▂█ ·")
	check(88, 9, "▄▂   ")
	check(88, 11, "     ")
}

func TestContainerAndProjectCoreScale(t *testing.T) {
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	defer s.Fini()
	s.SetSize(120, 24)
	var d Dashboard
	f := DemoFrame(0, 1)
	f.Items = f.Items[:1]
	f.Host.CPU = p.Value(25)
	f.Host.Memory = p.Value(52)
	f.Host.Capacity = p.Value(100)
	f.Items[0].Metrics.CPU = p.Value(50)
	d.Accept(f)
	f.Seq++
	f.Items[0].Metrics.CPU = p.Value(180)
	d.Accept(f)
	for _, all := range []bool{false, true} {
		d.grouped = !all
		d.Draw(s, f.At)
		for pos, want := range map[[2]int]rune{{56, 7}: '▂', {56, 8}: '▄', {56, 14}: '▄', {57, 14}: '↑'} {
			if got, _, _ := s.Get(pos[0], pos[1]); got != string(want) {
				t.Errorf("all=%t %v = %q want %q", all, pos, got, want)
			}
		}
	}
	d.detail = f.Items[0].ID
	d.Draw(s, f.At)
	if got, _, _ := s.Get(88, 8); got != "▄" {
		t.Errorf("container detail %q", got)
	}
}

func TestPercentGlyphBoundaries(t *testing.T) {
	for _, tc := range []struct {
		n            float64
		block, ascii string
	}{
		{0, "·", "."}, {1, "▁", ":"}, {25, "▂", "_"}, {52, "▄", "="}, {75, "▆", "*"}, {99, "▇", "#"}, {100, "█", "@"}, {101, "↑", "^"},
	} {
		if percentGlyph(tc.n, false) != tc.block || percentGlyph(tc.n, true) != tc.ascii {
			t.Errorf("unexpected level for %g%%", tc.n)
		}
	}
}

func TestTransferCeilings(t *testing.T) {
	s := healthScreen(t)
	var d Dashboard
	f := DemoFrame(0, 1)
	f.Items = f.Items[:2]
	f.Host.Read = p.Value(5 * mib)
	f.Host.RX = p.Value(5 * 125000)
	d.Accept(f)
	d.detail = "@host"
	d.Draw(s, f.At)
	for _, y := range []int{12, 14} {
		if got, _, _ := s.Get(88, y); got != "▅" {
			t.Errorf("initial half scale: got %s", got)
		}
	}
	f.Seq++
	f.Host.Read = p.Value(40 * mib)
	f.Items[0].Metrics.Read = p.Value(20 * mib)
	f.Items[1].Metrics.Read = p.Value(80 * mib)
	f.Items[0].Metrics.RX = p.Value(20 * 125000)
	d.Accept(f)
	f.Seq++
	f.Items[0].Metrics = p.Metrics{}
	d.Accept(f)
	f.Seq += historySize + 1
	f.Host.Read = p.Value(5 * mib)
	f.Items[0].Metrics = p.Metrics{Read: p.Value(5 * mib), Write: p.Value(5 * mib), RX: p.Value(5 * 125000), TX: p.Value(5 * 125000)}
	d.Accept(f)
	d.Draw(s, f.At)
	if got, _, _ := s.Get(117, 12); got != "▂" {
		t.Errorf("host peak lost: %s", got)
	}
	d.detail = f.Items[0].ID
	d.Draw(s, f.At)
	for y, n := range map[int]int{11: 4, 12: 8, 14: 4, 15: 8} {
		if line := screenLine(s, y); strings.Count(line, "━") != n {
			t.Errorf("want %d filled cells: %s", n, line)
		}
	}
}
