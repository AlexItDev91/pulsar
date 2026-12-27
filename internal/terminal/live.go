package terminal

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	p "github.com/AlexItDev91/pulsar/internal/protocol"
	"github.com/gdamore/tcell/v2"
)

type liveSnapshot struct {
	sample p.ProcessSample
	rows   []p.Process
}

type processOrder uint8

const (
	orderName processOrder = iota
	orderCPU
	orderRAM
)

func (order processOrder) headerColor(column processOrder) int32 {
	if order == column {
		return amber
	}
	if column == orderRAM {
		return violet
	}
	return cyan
}

type liveList struct {
	order  processOrder
	rows   []p.Process
	offset int
	frozen *liveSnapshot
}

func (l *liveList) key(key tcell.Key, ch string, s p.ProcessSample) bool {
	switch {
	case key == tcell.KeyUp:
		l.offset--
	case key == tcell.KeyDown:
		l.offset++
	case ch == "m":
		switch l.order {
		case orderName:
			l.order = orderCPU
		case orderCPU:
			l.order = orderRAM
		case orderRAM:
			l.order = orderName
		}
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
	rows := slices.Clone(source)
	if l.order == orderName {
		slices.SortFunc(rows, func(a, b p.Process) int {
			if order := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); order != 0 {
				return order
			}
			return cmp.Compare(a.PID, b.PID)
		})
	} else {
		p.SortLiveProcesses(rows, l.order == orderRAM)
	}
	parents := make(map[int]string, len(rows))
	for _, r := range rows {
		parents[r.PID] = r.Name
	}
	count := min(len(rows), c.h-y-4)
	l.offset = max(0, min(l.offset, len(rows)-count))
	title := "PROCESSES  " + s.At.UTC().Format("15:04:05 UTC")
	page := fmt.Sprintf("%d-%d/%d", l.offset+1, l.offset+count, len(rows))
	end := c.w - 1
	if s.Partial {
		end -= 8
		c.put(end, y, amber, "PARTIAL")
	}
	cpuLabel := "  Host CPU " + number(s.HostCPU, 1, "%")
	if len(title)+len(cpuLabel)+len(page)+3 <= end {
		title += cpuLabel
	}
	c.put(1, y, white, title+"  "+page)
	width := min(32, (c.w-42)/2)
	x := 1 + width + 1
	c.put(1, y+1, l.order.headerColor(orderName), "Process")
	c.put(x, y+1, muted, "    PID    PPID Parent")
	cpu := x + 16 + width + 1
	c.put(cpu, y+1, l.order.headerColor(orderCPU), "Process CPU")
	c.put(cpu+12, y+1, l.order.headerColor(orderRAM), "       RAM")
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
	label := [...]string{orderName: "Name", orderCPU: "CPU", orderRAM: "RAM"}[l.order]
	action := "Pause"
	if l.frozen != nil {
		action = "Resume"
	}
	c.put(1, c.h-2, muted, "UP/DOWN Scroll  M Sort ("+label+")  SPACE "+action)
	c.put(1, c.h-1, muted, "LEFT/RIGHT Time  K Peak  B Back  Q Quit")
}
