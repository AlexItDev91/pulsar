package terminal

import (
	"fmt"
	"sort"

	p "github.com/AlexItDev91/pulsar/internal/protocol"
	"github.com/gdamore/tcell/v2"
)

type liveSnapshot struct {
	sample p.ProcessSample
	rows   []p.Process
}

type liveList struct {
	rows     []p.Process
	offset   int
	byMemory bool
	frozen   *liveSnapshot
}

func (l *liveList) key(key tcell.Key, ch string, s p.ProcessSample) bool {
	switch {
	case key == tcell.KeyUp:
		l.offset--
	case key == tcell.KeyDown:
		l.offset++
	case ch == "m":
		l.byMemory = !l.byMemory
		l.offset = 0
	case ch == " ":
		if l.frozen == nil {
			l.frozen = &liveSnapshot{sample: s, rows: l.rows}
		} else {
			l.frozen = nil
		}
	default:
		return false
	}
	l.offset = max(0, l.offset)
	return true
}

func (l *liveList) draw(c canvas, y int, s p.ProcessSample) {
	source := l.rows
	if l.frozen != nil {
		s, source = l.frozen.sample, l.frozen.rows
	}
	rows := sortedProcesses(source, l.byMemory)
	parents := make(map[int]string, len(rows))
	for _, r := range rows {
		parents[r.PID] = r.Name
	}
	count := min(len(rows), c.h-y-4)
	l.offset = max(0, min(l.offset, len(rows)-count))
	c.put(1, y, white, fmt.Sprintf("%s UTC  Host CPU %s  %d-%d/%d", s.At.UTC().Format("15:04:05"), number(s.HostCPU, 1, "%"), l.offset+1, l.offset+count, len(rows)))
	if s.Partial {
		c.put(c.w-9, y, amber, "PARTIAL")
	}
	width := min(32, (c.w-42)/2)
	x := 1 + width + 1
	c.put(1, y+1, cyan, "Process")
	c.put(x, y+1, muted, "    PID    PPID Parent")
	cpu := x + 16 + width + 1
	c.put(cpu, y+1, cyan, "Process CPU")
	c.put(cpu+12, y+1, violet, "       RAM")
	for i, r := range rows[l.offset : l.offset+count] {
		line := y + i + 2
		parent := parents[r.PPID]
		if parent == "" {
			parent = "--"
		}
		c.put(1, line, white, fmt.Sprintf("%.*s", width, r.Name))
		c.put(x, line, muted, fmt.Sprintf("%7d %7d %.*s", r.PID, r.PPID, width, parent))
		c.put(cpu, line, cyan, fmt.Sprintf("%11s", number(r.CPU, 1, "%")))
		c.put(cpu+12, line, violet, fmt.Sprintf("%10s", memorySize(r.RSS)))
	}
	order, action := "CPU", "Pause"
	if l.byMemory {
		order = "RAM"
	}
	if l.frozen != nil {
		action = "Resume"
	}
	c.put(1, c.h-2, muted, "UP/DOWN Scroll  M Sort ("+order+")  SPACE "+action)
	c.put(1, c.h-1, muted, "LEFT/RIGHT Time  K Peak  L Live  B Back  Q Quit")
}

func sortedProcesses(source []p.Process, byMemory bool) []p.Process {
	rows := append([]p.Process(nil), source...)
	sort.Slice(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if byMemory && a.RSS != b.RSS {
			return a.RSS > b.RSS
		}
		if a.CPU.N != b.CPU.N {
			return a.CPU.N > b.CPU.N
		}
		if a.RSS != b.RSS {
			return a.RSS > b.RSS
		}
		return a.PID < b.PID
	})
	return rows
}
