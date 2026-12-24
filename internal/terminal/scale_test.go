package terminal

import (
	"math"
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
	var d Dashboard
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
	c.rateGraph(0, 0, cyan, []p.Metric{p.Value(0), p.Value(math.MaxFloat64 / 2), p.Value(math.MaxFloat64)})
	for x, want := range ".+@" {
		if got, _, _, _ := s.GetContent(x, 0); got != want {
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
	f.Host.Read = p.Value(50)
	d.Accept(f)
	check := func(x, y int, want string) {
		t.Helper()
		for i, r := range []rune(want) {
			if got, _, _, _ := s.GetContent(x+i, y); got != r {
				t.Errorf("cell (%d,%d) = %q, want %q", x+i, y, got, r)
			}
		}
	}
	d.Draw(s, f.At)
	check(10, 14, "▂")
	check(10, 15, "▄")
	f.Seq++
	f.Host.Capacity = p.Value(200)
	f.Host.Read = p.Value(100)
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
	check(10, 16, "▆▆▆ ▆")
	check(10, 17, "▅██ █")
	d.detail = "@host"
	d.Draw(s, f.At)
	check(88, 8, "▂▂█ ·")
	check(88, 9, "▄▂   ")
	check(88, 11, "▆▆▆ ▆")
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
		d.all = all
		d.Draw(s, f.At)
		for pos, want := range map[[2]int]rune{{88, 7}: '▂', {88, 8}: '▄', {56, 14}: '▄', {57, 14}: '↑'} {
			if got, _, _, _ := s.GetContent(pos[0], pos[1]); got != want {
				t.Errorf("all=%t %v = %q want %q", all, pos, got, want)
			}
		}
	}
	d.detail = f.Items[0].ID
	d.Draw(s, f.At)
	if got, _, _, _ := s.GetContent(88, 8); got != '▄' {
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
