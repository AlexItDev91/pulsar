package terminal

import (
	"fmt"

	p "github.com/AlexItDev91/pulsar/internal/protocol"
)

// Share the available rows between the two rankings. On a short terminal
// T walks the CPU pages first, followed by the RAM pages.
func (c canvas) rankings(x, y, height int, d *Dashboard) int {
	live := d.frame.Live
	n := min(p.OverviewLimit, len(live))
	if height < 2 || n == 0 {
		return 0
	}
	if height >= 2*(n+1) {
		c.rankTable(x, y, ranking{title: "TOP CPU", rows: sortedProcesses(live, false)[:n]})
		c.rankTable(x, y+n+1, ranking{title: "TOP RAM", rows: sortedProcesses(live, true)[:n]})
		return 2 * (n + 1)
	}
	size := min(n, height-1)
	pages := (n + size - 1) / size
	page := d.topPage % (2 * pages)
	memory := page >= pages
	first := page % pages * size
	title := "TOP CPU"
	if memory {
		title = "TOP RAM"
	}
	rows := sortedProcesses(live, memory)[:n]
	c.rankTable(x, y, ranking{title: title, rows: rows[first:min(n, first+size)], page: page + 1, pages: 2 * pages})
	return size + 1
}

type ranking struct {
	title       string
	rows        []p.Process
	page, pages int
}

func (c canvas) rankTable(x, y int, table ranking) {
	pid := c.w - 29
	col := int32(cyan)
	order := orderCPU
	if table.title == "TOP RAM" {
		col = violet
		order = orderRAM
	}
	title := table.title
	if table.pages > 0 {
		title += fmt.Sprintf(" T %d/%d", table.page, table.pages)
	}
	c.put(x, y, col, title)
	c.put(pid, y, muted, "    PID")
	c.put(pid+9, y, order.headerColor(orderCPU), "   CPU")
	c.put(pid+17, y, order.headerColor(orderRAM), "       RAM")
	for i, r := range table.rows {
		line := y + 1 + i
		c.put(x, line, white, fmt.Sprintf("%.*s", pid-x-1, r.Name))
		c.put(pid, line, muted, fmt.Sprintf("%7d", r.PID))
		c.put(pid+9, line, cyan, fmt.Sprintf("%6s", number(r.CPU, 1, "%")))
		c.put(pid+17, line, violet, fmt.Sprintf("%10s", memorySize(r.RSS)))
	}
}

func sortedProcesses(source []p.Process, byMemory bool) []p.Process {
	rows := append([]p.Process(nil), source...)
	p.SortLiveProcesses(rows, byMemory)
	return rows
}
