package terminal

import (
	"strings"
	"testing"

	p "github.com/AlexItDev91/pulsar/internal/protocol"
	"github.com/gdamore/tcell/v2"
)

func TestContainerMetricHistory(t *testing.T) {
	s := healthScreen(t)
	var d Dashboard
	f := DemoFrame(0, 1)
	f.Items = f.Items[:2]
	a := &f.Items[0]
	a.Metrics = p.Metrics{CPU: p.Value(25), Memory: p.Value(512 * mib), Capacity: p.Value(gib), Read: p.Value(8 * mib), Write: p.Value(mib), RX: p.Value(500000), TX: p.Value(125000)}
	d.Accept(f)
	f.Seq++
	a.Metrics.CPU = p.Value(160)
	a.Metrics.Capacity = p.Value(2 * gib)
	a.Metrics.Read = p.Value(4 * mib)
	a.Metrics.Write = p.Value(4 * mib)
	a.Metrics.RX = p.Value(125000)
	a.Metrics.TX = p.Value(250000)
	f.Items[0], f.Items[1] = f.Items[1], f.Items[0]
	d.Accept(f)
	d.Key(tcell.NewEventKey(tcell.KeyRune, 'a', 0))
	d.Key(tcell.NewEventKey(tcell.KeyEnter, 0, 0))
	d.Draw(s, f.At)
	check := func(y int, want ...string) {
		t.Helper()
		line := screenLine(s, y)
		for _, part := range want {
			if !strings.Contains(line, part) {
				t.Errorf("missing %q in %q", part, line)
			}
		}
	}
	check(8, "CPU", "160.0%", "▂↑")
	check(9, "RAM", "25%", "512.0 MiB", "2048.0 MiB", "▄▂")
	check(11, "READ", "4.0 / 10.0 MiB/s", "▇▄")
	check(12, "WRITE", "4.0 / 10.0 MiB/s", "▂▄")
	check(14, "NET RX", "1.0 / 10.0 Mb/s", "▄▂")
	check(15, "NET TX", "2.0 / 10.0 Mb/s", "▂▂")
	for y, n := range map[int]int{8: 16, 9: 4, 11: 6, 12: 6, 14: 2, 15: 3} {
		if got := strings.Count(screenLine(s, y), "━"); got != n {
			t.Errorf("row %d: %d filled cells, want %d", y, got, n)
		}
	}
	f.Seq += 2
	f.Items[1].Metrics.Capacity = p.Metric{}
	f.Items[1].Metrics.Read = p.Metric{}
	d.Accept(f)
	d.Draw(s, f.At)
	check(9, "512.0 MiB", "--", "▄▂")
	check(11, "--", "▇▄")
	check(15, "▂▂ ▂")
	for _, y := range []int{9, 11} {
		if strings.Contains(screenLine(s, y), "━") {
			t.Error("invented bar for missing data")
		}
	}
}

func TestContainerHistoryWindow(t *testing.T) {
	s := healthScreen(t)
	var d Dashboard
	f := DemoFrame(0, 1)
	f.Items = f.Items[:1]
	f.Items[0].Metrics.Read = p.Value(100 * mib)
	d.Accept(f)
	for i := 0; i < historySize; i++ {
		f.Seq++
		f.Items[0].Metrics.Read = p.Value(50 * mib)
		d.Accept(f)
	}
	d.detail = f.Items[0].ID
	d.Draw(s, f.At)
	if line := screenLine(s, 11); !strings.Contains(line, strings.Repeat("▅", historySize)) || strings.Count(line, "━") != 8 {
		t.Fatal(line)
	}
	d.ASCII = true
	s.SetSize(60, 16)
	d.Draw(s, f.At)
	var out strings.Builder
	for i := 0; i < 16; i++ {
		out.WriteString(screenLine(s, i))
	}
	for _, want := range []string{"50.0 MiB/s", "1024.0 MiB", "NET RX", "NET TX", "B Back", "++++", "########"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q at 60x16", want)
		}
	}
	f.Items = nil
	f.Seq++
	d.Accept(f)
	d.Draw(s, f.At)
	if !strings.Contains(screenLine(s, 3), "Instance no longer present") {
		t.Fatal("missing instance not reported")
	}
}

func TestContainerMemoryColorsAndPause(t *testing.T) {
	s := healthScreen(t)
	var d Dashboard
	f := DemoFrame(0, 1)
	f.Items = f.Items[:1]
	f.Items[0].Metrics.Memory = f.Items[0].Metrics.Capacity
	d.Accept(f)
	d.detail = f.Items[0].ID
	d.Key(tcell.NewEventKey(tcell.KeyRune, ' ', 0))
	f.Seq++
	f.Items = append([]p.Item(nil), f.Items...)
	f.Items[0].Metrics.Memory = p.Value(0)
	d.Accept(f)
	d.Draw(s, f.At)
	if !strings.Contains(screenLine(s, 9), "100%") {
		t.Fatal("paused memory display changed")
	}
	d.Key(tcell.NewEventKey(tcell.KeyRune, ' ', 0))
	d.Draw(s, f.At)
	for x, want := range []int32{red, violet} {
		_, style, _ := s.Get(88+x, 9)
		fg, _, _ := style.Decompose()
		if fg != tcell.NewHexColor(want) {
			t.Errorf("wrong RAM history color at sample %d", x)
		}
	}
	if !strings.Contains(screenLine(s, 0), "HEALTHY") {
		t.Fatal("container changed host status")
	}
}

func TestNarrowContainerHeadingKeepsNameAndID(t *testing.T) {
	s := healthScreen(t)
	s.SetSize(60, 16)
	f := DemoFrame(0, 1)
	f.Items = f.Items[:1]
	item := &f.Items[0]
	item.ID = "0123456789abcdef"
	item.Name = "api"
	item.Project = "example-project"
	item.Environment = "production"
	var d Dashboard
	d.Accept(f)
	d.detail = item.ID
	d.Draw(s, f.At)

	line := strings.TrimSpace(screenLine(s, 3))
	if !strings.HasPrefix(line, "DOCKER CONTAINER  api ") || !strings.HasSuffix(line, "0123456789ab") {
		t.Fatalf("container identity lost in narrow heading: %q", line)
	}
}
