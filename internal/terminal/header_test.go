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
	d := Dashboard{Profile: "dravit / production"}
	f := DemoFrame(0, 1)
	d.Accept(f)
	draw := func(width int, now time.Time) string {
		s.SetSize(width, 24)
		d.Draw(s, now)
		var out strings.Builder
		for y := 0; y < len(logo); y++ {
			var line strings.Builder
			for x := 0; x < width; x++ {
				r, _, _, _ := s.GetContent(x, y)
				line.WriteRune(r)
			}
			if !d.ASCII && !strings.HasPrefix(line.String(), "  "+logo[y]) {
				t.Errorf("logo overwritten on row %d", y)
			}
			out.WriteString(line.String() + "\n")
		}
		return out.String()
	}
	for _, w := range []int{120, 80, 83} {
		header := draw(w, f.At)
		if !strings.Contains(header, d.Profile) || !strings.Contains(header, "LIVE") {
			t.Errorf("width %d: %s", w, header)
		}
	}
	d.Profile = strings.Repeat("a", 40) + " / production"
	if h := draw(80, f.At.Add(time.Minute)); !strings.Contains(h, "… / production") || !strings.Contains(h, "STALE") {
		t.Error(h)
	}
	if h := draw(120, f.At); !strings.Contains(h, d.Profile+"  LIVE") {
		t.Error(h)
	}
	d.ASCII = true
	d.Key(tcell.NewEventKey(tcell.KeyRune, ' ', tcell.ModNone))
	if h := draw(60, f.At); !strings.Contains(h, "... / production  PAUSED") || !strings.Contains(h, "PULSAR") {
		t.Error(h)
	}
}

func TestLongProfileKeepsBothLabelsVisible(t *testing.T) {
	for _, ascii := range []bool{false, true} {
		profile := strings.Repeat("x", 48) + " / " + strings.Repeat("z", 128)
		label := fitProfile(profile, 22, ascii)
		if len([]rune(label)) != 22 || !strings.Contains(label, "x") || !strings.Contains(label, " / z") {
			t.Errorf("got %q", label)
		}
	}
}
