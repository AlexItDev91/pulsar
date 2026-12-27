package terminal

import (
	p "github.com/AlexItDev91/pulsar/internal/protocol"
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
	"time"
)

func TestDashboard(t *testing.T) {
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	defer s.Fini()
	d := Dashboard{Demo: true, ASCII: true, Mono: true}
	d.Accept(DemoFrame(0, 1))
	show := func(w, h int) string {
		s.SetSize(w, h)
		d.Draw(s, time.Now())
		cells, _, _ := s.GetContents()
		var out strings.Builder
		for _, c := range cells {
			for _, r := range c.Runes {
				if r > 127 {
					t.Fatal("non-ascii")
				}
				out.WriteRune(r)
			}
		}
		return out.String()
	}
	expect := func(w, h int, v string) {
		t.Helper()
		if !strings.Contains(show(w, h), v) {
			t.Error("missing", v)
		}
	}
	press := func(key tcell.Key, ch rune) { d.Key(tcell.NewEventKey(key, ch, tcell.ModNone)) }
	typeKey := func(ch rune) { press(tcell.KeyRune, ch) }
	expect(80, 24, "PULSAR")
	for _, width := range []int{60, 80, 100} {
		screen := show(width, 24)
		for _, action := range []string{"ENTER Open", "G Projects", "I Stopped", "H Host", "P Processes", "SPACE Pause", "Q Quit", "S Servers"} {
			if !strings.Contains(screen, action) {
				t.Errorf("missing %q at width %d", action, width)
			}
		}
	}
	expect(60, 16, "DOCKER CONTAINERS")
	expect(60, 16, "atlas-gateway")
	if len(d.rows()) != len(d.frame.Items) {
		t.Error("expected one row per container")
	}
	typeKey('P')
	expect(60, 16, "PROCESSES")
	for _, width := range []int{60, 80, 120} {
		for _, label := range []string{"PPID", "Parent", "Process CPU", "RAM", "idle-task", "K Peak"} {
			expect(width, 16, label)
		}
	}
	if strings.Contains(show(60, 16), "L Live") {
		t.Fatal("live list advertises an unnecessary live shortcut")
	}
	typeKey(' ')
	expect(60, 16, "SPACE Resume")
	next := DemoFrame(0, 2)
	next.Live = next.Live[:1]
	d.Accept(next)
	expect(80, 24, "idle-task")
	typeKey(' ')
	if strings.Contains(show(80, 24), "idle-task") {
		t.Fatal("stale live list after resume")
	}
	d.Accept(DemoFrame(0, 3))
	expect(80, 24, "M Sort (Name)")
	typeKey('m')
	expect(80, 24, "M Sort (CPU)")
	typeKey('M')
	expect(80, 24, "M Sort (RAM)")
	typeKey('m')
	expect(80, 24, "M Sort (Name)")
	typeKey('m')
	typeKey('b')
	typeKey('p')
	expect(80, 24, "M Sort (Name)")
	typeKey('k')
	expect(60, 16, "Host CPU")
	expect(60, 16, "L Back to Live")
	expect(60, 16, "Q Quit")
	expect(60, 16, "Top Process")
	expect(60, 16, "Proc CPU")
	typeKey('l')
	expect(80, 24, "idle-task")
	typeKey('b')
	expect(80, 24, "DOCKER CONTAINERS")
	typeKey('i')
	expect(60, 16, "STOPPED CONTAINERS")
	expect(60, 16, "atlas-worker")
	typeKey('h')
	expect(60, 16, "HOST")
	typeKey('b')
	expect(60, 16, "STOPPED CONTAINERS")
	typeKey('b')
	expect(60, 16, "DOCKER CONTAINERS")
	press(tcell.KeyEnter, 0)
	expect(80, 24, "DOCKER CONTAINER")
	expect(80, 24, "NET RX")
	typeKey('b')
	typeKey('g')
	expect(80, 24, "DOCKER PROJECTS")
	press(tcell.KeyEnter, 0)
	expect(80, 24, "atlas-worker")
	press(tcell.KeyEnter, 0)
	expect(100, 30, "NET RX")
	typeKey('b')
	typeKey('b')
	typeKey('h')
	expect(80, 24, "DISK")
	typeKey('b')
	typeKey(' ')
	d.Accept(DemoFrame(0, 2))
	expect(80, 24, "PAUSED")
	typeKey(' ')
	expect(80, 24, "LIVE")
	typeKey('s')
	expect(80, 24, "Select Server")
	press(tcell.KeyDown, 0)
	press(tcell.KeyEnter, 0)
	d.Accept(DemoFrame(d.Server, 3))
	expect(80, 24, "eu-lab")
	show(10, 4)
}
func TestSelectionAndGaps(t *testing.T) {
	var d Dashboard
	f := DemoFrame(0, 1)
	d.Accept(f)
	d.Key(tcell.NewEventKey(tcell.KeyRune, 'a', 0))
	d.Key(tcell.NewEventKey(tcell.KeyDown, 0, 0))
	id := d.selected
	f.Items = append([]p.Item{{ID: "first", Name: "aaa", Project: "aaa"}}, f.Items...)
	f.Seq = 4
	d.Accept(f)
	if id == "" || id != d.selected || d.gaps != 2 {
		t.Fatal(id, d.selected, d.gaps)
	}
	d.Key(tcell.NewEventKey(tcell.KeyRune, 'i', 0))
	for _, r := range d.rows() {
		if r.running {
			t.Fatal("filter")
		}
	}
}

func TestStandaloneHostScreen(t *testing.T) {
	s := tcell.NewSimulationScreen("UTF-8")
	if e := s.Init(); e != nil {
		t.Fatal(e)
	}
	defer s.Fini()
	s.SetSize(100, 24)
	var d Dashboard
	f := DemoFrame(0, 1)
	f.Items = nil
	f.Docker = p.Disabled
	d.Accept(f)
	d.Draw(s, time.Now())
	cells, _, _ := s.GetContents()
	var out strings.Builder
	for _, c := range cells {
		out.WriteString(string(c.Runes))
	}
	for _, word := range []string{"Docker", "PROJECT", "CONTAINER", "I Stopped"} {
		if strings.Contains(out.String(), word) {
			t.Errorf("irrelevant %q in host view", word)
		}
	}
	for _, word := range []string{"CPU", "RAM", "DISK", "READ", "WRITE", "RX", "TX", "SPACE Pause"} {
		if !strings.Contains(out.String(), word) {
			t.Errorf("missing %q", word)
		}
	}
}

func TestWorkloadEnvironments(t *testing.T) {
	f := p.New("node", "boot", 1)
	for i, env := range []string{"production", "staging", "", "production"} {
		f.Items = append(f.Items, p.Item{ID: string(rune('a' + i)), Project: "store", Name: "api", Environment: env, Running: true, Metrics: p.Metrics{CPU: p.Value(2)}})
	}
	var d Dashboard
	d.Accept(f)
	d.Key(tcell.NewEventKey(tcell.KeyRune, 'g', 0))
	rows := d.rows()
	if len(rows) != 3 || rows[0].name != "store" || rows[1].name != "store / production" || rows[1].metrics.CPU.N != 4 || rows[2].name != "store / staging" {
		t.Fatal(rows)
	}
	d.move(1)
	d.Key(tcell.NewEventKey(tcell.KeyEnter, 0, 0))
	if rows = d.rows(); len(rows) != 2 || rows[0].name != "api / production" || rows[1].name != "api / production" {
		t.Fatal(rows)
	}
}
