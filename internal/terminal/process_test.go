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

func TestOverviewCPUList(t *testing.T) {
	s := tcell.NewSimulationScreen("UTF-8")
	if e := s.Init(); e != nil {
		t.Fatal(e)
	}
	defer s.Fini()
	for _, docker := range []p.State{p.OK, p.Disabled} {
		f := DemoFrame(0, 1)
		f.Docker = docker
		f.Live = nil
		f.Processes.Partial = true
		for i := 1; i <= 11; i++ {
			f.Live = append(f.Live, p.Process{PID: 3000 + i, Name: "job-" + string(rune('a'+i-1)), CPU: p.Value(float64(i)), RSS: uint64(12-i) * mib})
		}
		var d Dashboard
		d.Accept(f)
		for _, width := range []int{80, 120, 150} {
			if docker == p.OK && width == 80 {
				continue
			}
			s.SetSize(width, 24)
			d.Draw(s, f.At)
			cells, _, _ := s.GetContents()
			var out strings.Builder
			for _, c := range cells {
				out.WriteString(string(c.Runes))
			}
			text := out.String()
			for _, want := range []string{"PARTIAL", "TOP CPU", "PID", "CPU", "RAM", "job-k", "3011", "11.0%", "1.0 MiB", "job-b", "P Processes"} {
				if !strings.Contains(text, want) {
					t.Fatalf("%d: missing %s", width, want)
				}
			}
			if width >= 104 {
				cpu, ram, ok := strings.Cut(text, "TOP RAM")
				if !ok || !strings.Contains(ram, "job-a") || !strings.Contains(ram, "job-j") || strings.Contains(ram, "job-k") || strings.Contains(cpu, "job-a") {
					t.Fatal("missing or incorrect stacked rankings")
				}
			} else {
				d.Key(tcell.NewEventKey(tcell.KeyRune, 't', 0))
				d.Draw(s, f.At)
				cells, _, _ = s.GetContents()
				var page strings.Builder
				for _, c := range cells {
					page.WriteString(string(c.Runes))
				}
				if !strings.Contains(page.String(), "TOP RAM") || !strings.Contains(page.String(), "job-a") {
					t.Fatal("missing RAM page")
				}
				d.Key(tcell.NewEventKey(tcell.KeyRune, 't', 0))
			}
			if strings.Index(text, "job-b") < strings.Index(text, "job-k") {
				t.Fatal("wrong ranking")
			}
		}
	}
}

func TestFrozenProcessNavigation(t *testing.T) {
	var d Dashboard
	send := func(sec int64) {
		f := DemoFrame(0, uint64(sec))
		f.At = time.Unix(sec, 0)
		f.Processes.At = f.At
		d.Accept(f)
	}
	press := func(key tcell.Key, ch rune) { d.Key(tcell.NewEventKey(key, ch, 0)) }
	send(9)
	send(10)
	press(tcell.KeyRune, 'P')
	press(tcell.KeyRune, ' ')
	for sec := int64(11); sec <= 15; sec++ {
		send(sec)
	}
	press(tcell.KeyLeft, 0)
	if got := d.processes.selected.Unix(); got != 9 {
		t.Errorf("left from frozen second 10: got %d, want 9", got)
	}
	press(tcell.KeyRune, 'L')
	if !d.processes.listing() || d.processes.list.frozen != nil || d.processes.samples[d.processes.index()].At.Unix() != 15 {
		t.Fatal("did not return to live list")
	}
	press(tcell.KeyRune, ' ')
	oldest := int64(15 + p.MaxSamples)
	send(oldest)
	send(oldest + 1)
	send(oldest + 2)
	press(tcell.KeyLeft, 0)
	if got := d.processes.selected.Unix(); got != oldest {
		t.Errorf("expired snapshot: got %d, want %d", got, oldest)
	}
}

func TestCollectorOnlyInProcessRows(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	f := DemoFrame(0, 1)
	f.Docker = p.Disabled
	f.Items = nil
	for i := 1; i <= 11; i++ {
		f.Live = append(f.Live, p.Process{PID: 100 + i, Name: "worker", CPU: p.Value(2), RSS: 20 * mib})
	}
	var d Dashboard
	d.Accept(f)
	for _, width := range []int{60, 104, 120} {
		screen.SetSize(width, 24)
		for _, key := range []rune{'b', 'p', 'k', 'b'} {
			d.Key(tcell.NewEventKey(tcell.KeyRune, key, 0))
			d.Draw(screen, f.At)
			cells, _, _ := screen.GetContents()
			var out strings.Builder
			for _, c := range cells {
				out.WriteString(string(c.Runes))
			}
			if strings.Contains(out.String(), "pulsar-collector  PID") || key != 'p' && strings.Contains(out.String(), p.CollectorName) {
				t.Fatalf("collector pinned at %d after %c", width, key)
			}
		}
	}

	d.Key(tcell.NewEventKey(tcell.KeyRune, 'p', 0))
	d.Key(tcell.NewEventKey(tcell.KeyDown, 0, 0))
	d.Draw(screen, f.At)
	cells, _, _ := screen.GetContents()
	var out strings.Builder
	for _, c := range cells {
		out.WriteString(string(c.Runes))
	}
	if strings.Count(out.String(), p.CollectorName) != 1 {
		t.Fatal("missing or duplicate collector row")
	}
}

func TestLiveListKeepsNameAndPIDOrder(t *testing.T) {
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	defer s.Fini()
	s.SetSize(120, 24)
	var d Dashboard
	for seq := uint64(1); seq <= 2; seq++ {
		f := DemoFrame(0, seq)
		f.Live = []p.Process{
			{Name: "worker", PID: 4213, CPU: p.Value(90), RSS: 3 * mib},
			{Name: "Zoo", PID: 4214, CPU: p.Value(20), RSS: 4 * mib},
			{Name: "agent", PID: 4211, CPU: p.Value(10), RSS: 2 * mib},
			{Name: "worker", PID: 4212, CPU: p.Value(5), RSS: mib},
		}
		if seq == 2 {
			f.Live[0].CPU, f.Live[3].CPU = f.Live[3].CPU, f.Live[0].CPU
			f.Live[0].RSS, f.Live[3].RSS = f.Live[3].RSS, f.Live[0].RSS
		}
		d.Accept(f)
		if seq == 1 {
			d.Key(tcell.NewEventKey(tcell.KeyRune, 'P', 0))
		}
		checkOrder := func(pids ...string) {
			t.Helper()
			d.Draw(s, f.At)
			cells, _, _ := s.GetContents()
			var out strings.Builder
			for _, cell := range cells {
				out.WriteString(string(cell.Runes))
			}
			last := -1
			for _, pid := range pids {
				pos := strings.Index(out.String(), pid)
				if pos <= last {
					t.Errorf("frame %d: unexpected position of PID %s", seq, pid)
				}
				last = pos
			}
		}
		checkOrder("4211", "4212", "4213", "4214")
		if seq == 2 {
			for _, order := range [][]string{
				{"4212", "4214", "4211", "4213"},
				{"4214", "4212", "4211", "4213"},
				{"4211", "4212", "4213", "4214"},
			} {
				d.Key(tcell.NewEventKey(tcell.KeyRune, 'M', 0))
				checkOrder(order...)
			}
		}
		if f.Live[0].PID != 4213 {
			t.Fatal("drawing changed the source snapshot")
		}
	}
}

func TestProcessSortHeaderColors(t *testing.T) {
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	defer s.Fini()
	s.SetSize(120, 24)
	c := canvas{Screen: s, w: 120, h: 24}
	check := func(x, y int, gold bool) {
		t.Helper()
		char, style, _ := s.Get(x, y)
		fg, _, _ := style.Decompose()
		if char == " " || (fg == tcell.NewHexColor(amber)) != gold {
			t.Errorf("cell %d,%d %q expected gold=%t", x, y, char, gold)
		}
	}
	f := DemoFrame(0, 1)
	list := liveList{rows: f.Live}
	for i := 0; i < 3; i++ {
		list.draw(c, 0, *f.Processes)
		check(1, 1, i == 0)
		check(83, 1, i == 1)
		check(102, 1, i == 2)
		list.key(tcell.KeyRune, "m", *f.Processes)
	}
	for i, title := range []string{"TOP CPU", "TOP RAM"} {
		c.rankTable(1, 0, ranking{title: title})
		check(103, 0, i == 0)
		check(115, 0, i == 1)
	}
}
