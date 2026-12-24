package terminal

import (
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

func TestProfileHeaderResizesWithTerminal(t *testing.T) {
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	defer s.Fini()
	d := Dashboard{Profile: ServerProfile{ID: "office", Node: "web-01", Address: "192.0.2.10"}}
	f := DemoFrame(0, 1)
	d.Accept(f)
	draw := func(width int, now time.Time) string {
		s.SetSize(width, 24)
		d.Draw(s, now)
		var out strings.Builder
		for y := 0; y <= len(logo)+1; y++ {
			var line strings.Builder
			for x := 0; x < width; x++ {
				cell, style, _ := s.Get(x, y)
				if !d.ASCII && y == len(logo)+1 && cell != " " {
					fg, _, _ := style.Decompose()
					want := int32(amber)
					if strings.Contains(line.String(), "LIVE  ") {
						want = green
					}
					if fg != tcell.NewHexColor(want) {
						t.Fatalf("expected %x at column %d, got %v", want, x, fg)
					}
				}
				line.WriteString(cell)
			}
			if !d.ASCII && y < len(logo) && !strings.HasPrefix(line.String(), "  "+logo[y]) {
				t.Errorf("logo overwritten on row %d", y)
			}
			if !d.ASCII && y == len(logo) && strings.TrimSpace(line.String()) != "" {
				t.Fatal("missing space below logo")
			}
			if !d.ASCII && y == len(logo)+1 && strings.ContainsAny(line.String(), "╱╲─") {
				t.Fatal("unexpected decoration in server row")
			}
			out.WriteString(line.String() + "\n")
		}
		return out.String()
	}
	for _, w := range []int{120, 80, 83} {
		header := draw(w, f.At)
		if !strings.Contains(header, "web-01 / 192.0.2.10") || !strings.Contains(header, "LIVE  HEALTHY") {
			t.Errorf("width %d: %s", w, header)
		}
	}
	d.Profile.Node = strings.Repeat("a", 40)
	if h := draw(80, f.At.Add(time.Minute)); !strings.Contains(h, d.Profile.label()+"  ") || !strings.Contains(h, "STALE") {
		t.Error(h)
	}
	if h := draw(120, f.At); !strings.Contains(h, d.Profile.label()) || !strings.Contains(h, "LIVE") {
		t.Error(h)
	}
	d.ASCII = true
	d.Key(tcell.NewEventKey(tcell.KeyRune, ' ', tcell.ModNone))
	if h := draw(60, f.At); !strings.Contains(h, "... / 192.0.2.10  PAUSED") || !strings.Contains(h, "PULSAR") {
		t.Error(h)
	}
}

func TestLongProfileKeepsBothLabelsVisible(t *testing.T) {
	for _, ascii := range []bool{false, true} {
		profile := strings.Repeat("x", 48) + " / " + strings.Repeat("z", 128)
		label := fitLabel(profile, 22, ascii)
		if len([]rune(label)) != 22 || !strings.Contains(label, "x") || !strings.Contains(label, " / z") {
			t.Errorf("got %q", label)
		}
	}
}

func TestLocalHeaderBesideRankings(t *testing.T) {
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	defer s.Fini()
	for _, demo := range []bool{false, true} {
		d := Dashboard{Demo: demo}
		f := DemoFrame(0, 1)
		f.Processes.Partial = true
		for len(f.Live) < 10 {
			extra := f.Live[0]
			extra.PID = 1000 + len(f.Live)
			f.Live = append(f.Live, extra)
		}
		d.Accept(f)
		for _, w := range []int{104, 120} {
			s.SetSize(w, 24)
			d.Draw(s, f.At)
			cells, _, _ := s.GetContents()
			var out strings.Builder
			for _, cell := range cells {
				out.WriteString(string(cell.Runes))
			}
			text := out.String()
			state := "LIVE"
			if demo {
				state = "DEMO  LIVE"
			}
			for _, want := range []string{logo[0], state, "PARTIAL", "TOP CPU", "TOP RAM"} {
				if !strings.Contains(text, want) {
					t.Errorf("width %d demo %t missing %q in first row %q", w, demo, want, string([]rune(text)[:w]))
				}
			}
		}
	}
}
