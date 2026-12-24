package terminal

import (
	"strings"
	"testing"
	"time"

	p "github.com/AlexItDev91/pulsar/internal/protocol"
	"github.com/gdamore/tcell/v2"
)

func healthScreen(t *testing.T) tcell.SimulationScreen {
	t.Helper()
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Fini)
	s.SetSize(120, 24)
	return s
}

func screenLine(s tcell.Screen, y int) string {
	var line strings.Builder
	w, _ := s.Size()
	for x := 0; x < w; x++ {
		cell, _, _ := s.Get(x, y)
		line.WriteString(cell)
	}
	return line.String()
}

func TestHostIndicators(t *testing.T) {
	s := healthScreen(t)
	var d Dashboard
	f := DemoFrame(0, 1)
	f.Host.CPU = p.Value(100)
	f.Host.Memory, f.Host.Capacity = p.Value(80), p.Value(100)
	f.Host.Disk, f.Host.DiskTotal = p.Value(84), p.Value(100)
	d.Accept(f)
	d.Draw(s, f.At)
	check := func(x, y int, want int32) {
		t.Helper()
		cell, style, _ := s.Get(x, y)
		fg, _, _ := style.Decompose()
		if cell == " " || fg != tcell.NewHexColor(want) {
			t.Errorf("cell %d,%d %q color %v, want %x", x, y, cell, fg, want)
		}
	}
	const red = 0xff606b
	for _, x := range []int{2, 9, 32, 56} {
		check(x, 7, red)
		check(x, 8, amber)
	}
	check(27, 8, amber)
	check(9, 9, muted)
	f.Seq++
	f.Host.CPU = p.Value(20)
	f.Host.Memory = p.Value(95)
	f.Host.Disk = p.Value(85)
	d.Accept(f)
	d.Draw(s, f.At)
	check(56, 7, red)
	check(57, 7, cyan)
	check(56, 8, amber)
	check(57, 8, red)
	check(9, 9, amber)
	d.Key(tcell.NewEventKey(tcell.KeyRune, 'h', 0))
	d.Draw(s, f.At)
	check(88, 8, red)
	check(89, 8, cyan)
	check(2, 9, red)
	check(2, 11, amber)
}

func TestHostStatus(t *testing.T) {
	s := healthScreen(t)
	s.SetSize(60, 16)
	d := Dashboard{ASCII: true, Mono: true}
	f := DemoFrame(0, 1)
	start := f.At
	show := func(sec int, want string) {
		t.Helper()
		f.At = start.Add(time.Duration(sec) * time.Second)
		f.Processes.At = f.At
		d.Accept(f)
		d.Draw(s, f.At)
		if line := screenLine(s, 0); !strings.Contains(line, "LIVE  "+want) {
			t.Fatalf("at %ds: %q, want %s", sec, line, want)
		}
		f.Seq++
	}
	f.Host.CPU = p.Value(100)
	for i := 0; i < 30; i += 5 {
		show(i, "HEALTHY")
	}
	show(30, "WARNING")
	d.Key(tcell.NewEventKey(tcell.KeyRune, 'p', 0))
	for i := 35; i < 120; i += 5 {
		show(i, "WARNING")
	}
	show(120, "CRITICAL")
	f.Host.CPU = p.Value(90)
	show(125, "WARNING")
	f.Host.CPU = p.Value(20)
	show(130, "HEALTHY")
	f.Host.DiskTotal = p.Value(100)
	f.Host.Disk = p.Value(85)
	show(135, "WARNING")
	f.Host.Disk = p.Value(95)
	show(140, "CRITICAL")
	f.Host.Disk = p.Metric{}
	show(145, "UNKNOWN")
	f.Host.Memory = f.Host.Capacity
	show(150, "CRITICAL")
	d.Draw(s, f.At.Add(time.Minute))
	if line := screenLine(s, 0); !strings.Contains(line, "STALE") || strings.Contains(line, "CRITICAL") {
		t.Error(line)
	}
}

func TestCPUDurationRequiresContinuousFrames(t *testing.T) {
	s := healthScreen(t)
	s.SetSize(60, 16)
	for _, breakAt := range []string{"gap", "generation", "missing", "stale", "dip", "clock"} {
		t.Run(breakAt, func(t *testing.T) {
			var d Dashboard
			f := DemoFrame(0, 1)
			f.Host.CPU = p.Value(95)
			for i := 0; i <= 6; i++ {
				if i == 5 {
					switch breakAt {
					case "gap":
						f.Seq++
					case "generation":
						f.Generation = "next"
					case "missing":
						f.Host.CPU = p.Metric{}
					case "stale":
						f.At = f.At.Add(time.Minute)
					case "dip":
						f.Host.CPU = p.Value(79)
					case "clock":
						f.At = f.At.Add(-5 * time.Second)
					}
				}
				d.Accept(f)
				f.Seq++
				f.At = f.At.Add(5 * time.Second)
				f.Host.CPU = p.Value(95)
			}
			d.Draw(s, f.At)
			if line := screenLine(s, 0); !strings.Contains(line, "HEALTHY") {
				t.Error(line)
			}
		})
	}
}
