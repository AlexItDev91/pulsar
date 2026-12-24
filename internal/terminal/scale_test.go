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
	c.graph(0, 0, cyan, []p.Metric{p.Value(0), p.Value(math.MaxFloat64 / 2), p.Value(math.MaxFloat64)})
	for x, want := range ".+@" {
		if got, _, _, _ := s.GetContent(x, 0); got != want {
			t.Fatalf("column %d: got %q, want %q", x, got, want)
		}
	}
}
