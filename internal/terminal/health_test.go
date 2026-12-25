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

func TestLiveStatusAcrossLayouts(t *testing.T) {
	s := healthScreen(t)
	d := Dashboard{Profile: ServerProfile{ID: "test", Node: "my-server", Address: "192.0.2.10"}}
	f := DemoFrame(0, 1)
	f.Host.Disk = p.Value(95)
	f.Host.DiskTotal = p.Value(100)
	d.Accept(f)
	for _, width := range []int{60, 80, 104, 120} {
		s.SetSize(width, 24)
		d.Draw(s, f.At)
		y := 0
		if width >= 80 {
			y = len(logo) + 1
		}
		line := screenLine(s, y)
		x := strings.Index(line, "CRITICAL")
		if x < 0 || !strings.Contains(line, "192.0.2.10") || !strings.Contains(line, "LIVE  CRITICAL") {
			t.Fatalf("width %d: %s", width, line)
		}
		_, style, _ := s.Get(x, y)
		fg, _, _ := style.Decompose()
		if fg != tcell.NewHexColor(red) {
			t.Errorf("critical color %v", fg)
		}
	}
	d.Key(tcell.NewEventKey(tcell.KeyRune, ' ', 0))
	d.Draw(s, f.At)
	if line := screenLine(s, len(logo)+1); !strings.Contains(line, "PAUSED") || strings.Contains(line, "CRITICAL") {
		t.Fatal(line)
	}
}

func TestCPUWarningDoesNotCountTowardCritical(t *testing.T) {
	var d Dashboard
	f := DemoFrame(0, 1)
	for sec := 0; sec <= 155; sec += 5 {
		f.Host.CPU = p.Value(80)
		if sec >= 35 {
			f.Host.CPU = p.Value(95)
		}
		d.Accept(f)
		want := healthy
		if sec >= 30 {
			want = warning
		}
		if sec == 155 {
			want = critical
		}
		if d.status.overall != want {
			t.Fatalf("second %d: got %s want %s", sec, d.status.overall.label(), want.label())
		}
		f.Seq++
		f.At = f.At.Add(5 * time.Second)
	}
}

func TestGaugeDoesNotRoundUpToThreshold(t *testing.T) {
	s := healthScreen(t)
	c := canvas{Screen: s, w: 120, h: 24}
	for y, tc := range []struct {
		label string
		used  float64
		want  string
	}{
		{"CPU", 79.99, "79.9%"}, {"CPU", 99.99, "99.9%"}, {"CPU", 100, "100.0%"},
		{"RAM", 79.99, "79%"}, {"RAM", 29, "29%"}, {"DISK", 58, "58%"},
		{"DISK", 94.7, "94%"}, {"DISK", 95, "95%"}, {"DISK", 99.99, "99%"}, {"DISK", 100, "100%"},
	} {
		c.gauge(y, hostGauge{label: tc.label, used: p.Value(tc.used), limit: p.Value(100)})
		line := screenLine(s, y)
		if got := strings.Fields(line)[2]; got != tc.want {
			t.Errorf("%s %g: got %s, want %s", tc.label, tc.used, got, tc.want)
		}
		if tc.used < 100 && strings.Contains(line, strings.Repeat("━", 16)) {
			t.Errorf("%s %g: full bar below 100%%", tc.label, tc.used)
		}
	}
}

func TestReconnectHidesLiveBadge(t *testing.T) {
	s := healthScreen(t)
	s.SetSize(60, 16)
	d := Dashboard{ASCII: true, Mono: true, Reconnecting: true}
	f := DemoFrame(0, 1)
	d.Accept(f)
	d.Draw(s, f.At)
	if line := screenLine(s, 0); !strings.Contains(line, "RECONNECTING") || strings.Contains(line, "LIVE") {
		t.Fatal(line)
	}
	d.Reconnecting = false
	f.Generation = "new"
	f.Seq += 10
	d.Accept(f)
	if d.gaps != 0 {
		t.Fatal("counted a gap across collector generations")
	}
	d.Draw(s, f.At)
	if line := screenLine(s, 0); !strings.Contains(line, "LIVE") {
		t.Fatal(line)
	}
}

func TestReconnectReplayPreservesCriticalCPUAndHistory(t *testing.T) {
	var d Dashboard
	f := DemoFrame(0, 1)
	f.Host.CPU = p.Value(100)
	d.Accept(f)
	for elapsed := time.Duration(0); elapsed < cpuCriticalAfter; elapsed += 5 * time.Second {
		f.At = f.At.Add(5 * time.Second)
		f.Processes.At = f.At
		f.Seq++
		d.Accept(f)
	}
	if d.status.overall != critical {
		t.Fatal("expected critical sustained CPU before reconnect")
	}
	n := len(d.history["CPU"].samples)
	d.Accept(f)
	if d.status.overall != critical {
		t.Errorf("replaying latest snapshot reset status to %s", d.status.overall.label())
	}
	if got := len(d.history["CPU"].samples); got != n {
		t.Errorf("history grew from %d to %d on replay", n, got)
	}
	f.Generation = "another-boot"
	d.Accept(f)
	if d.frame.Generation != f.Generation || d.status.overall != healthy || len(d.history["CPU"].samples) != 1 {
		t.Error("new generation must start fresh at the same sequence")
	}
	f.Name = "another-server"
	d.Accept(f)
	if d.frame.Name != f.Name {
		t.Error("same sequence from another server discarded")
	}
}
