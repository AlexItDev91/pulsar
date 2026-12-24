package terminal

import (
	"strings"
	"testing"
	"time"

	p "github.com/AlexItDev91/pulsar/internal/protocol"
	"github.com/gdamore/tcell/v2"
)

func TestProcessHistoryAfterExit(t *testing.T) {
	s := tcell.NewSimulationScreen("UTF-8")
	if e := s.Init(); e != nil {
		t.Fatal(e)
	}
	defer s.Fini()
	var d Dashboard
	f := p.New("host", "boot", 10)
	f.Docker = p.Disabled
	f.At = time.Date(2026, 1, 1, 10, 0, 12, 0, time.UTC)
	worker := p.Process{PID: 45, Start: 1, Name: "old-worker", CPU: p.Value(90), RSS: 40 * mib}
	f.Recent = p.ProcessHistory{{At: f.At.Add(-11 * time.Second), HostCPU: p.Value(99), CPU: []p.Process{worker}}}
	f.Processes = &p.ProcessSample{At: f.At, HostCPU: p.Value(3), RAM: []p.Process{{PID: 45, Start: 2, Name: "new-worker", RSS: 70 * mib}}}
	d.Accept(f)
	key := func(r rune) { d.Key(tcell.NewEventKey(tcell.KeyRune, r, 0)) }
	screen := func(w, h int) string {
		s.SetSize(w, h)
		d.Draw(s, f.At)
		cells, _, _ := s.GetContents()
		var out strings.Builder
		for _, c := range cells {
			out.WriteString(string(c.Runes))
		}
		return out.String()
	}
	if text := screen(120, 24); !strings.Contains(text, "new-worker") || strings.Contains(text, "DISK    "+"▁") {
		t.Fatal(text)
	}
	key('p')
	if text := screen(80, 24); !strings.Contains(text, "new-worker") || !strings.Contains(text, "old-worker") {
		t.Fatal(text)
	}
	key('k')
	f.Recent = nil
	f.Seq++
	f.At = f.At.Add(time.Second)
	f.Processes = &p.ProcessSample{At: f.At}
	d.Accept(f)
	for _, size := range [][2]int{{60, 16}, {80, 24}, {120, 30}} {
		text := screen(size[0], size[1])
		for _, want := range []string{"HISTORY", "10:00:01", "old-worker", "90.0%"} {
			if !strings.Contains(text, want) {
				t.Fatal(want, text)
			}
		}
	}
	key('l')
	if text := screen(80, 24); !strings.Contains(text, "LIVE") {
		t.Fatal(text)
	}
	d.Key(tcell.NewEventKey(tcell.KeyLeft, 0, 0))
	if text := screen(80, 24); !strings.Contains(text, "10:00:12") {
		t.Fatal(text)
	}
	key('b')
	if text := screen(80, 24); !strings.Contains(text, "HOST HISTORY") {
		t.Fatal(text)
	}
}
