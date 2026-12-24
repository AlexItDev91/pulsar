package terminal

import (
	p "github.com/AlexItDev91/pulsar/internal/protocol"
	"github.com/gdamore/tcell/v2"
	"math"
	"sort"
	"strings"
)

const (
	mib         = 1024 * 1024
	gib         = 1024 * mib
	historySize = 30
)

type row struct {
	id, name string
	running  bool
	metrics  p.Metrics
}
type Dashboard struct {
	Profile                   string
	Demo, ASCII, Mono         bool
	Server                    int
	frame                     p.Frame
	paused                    *Dashboard
	history                   map[string][]p.Metric
	selected, project, detail string
	menu, all, issues         bool
	gaps                      uint64
}

func (d *Dashboard) rows() []row {
	var rows []row
	if d.menu {
		for _, s := range servers {
			rows = append(rows, row{id: s, name: s})
		}
		return rows
	}
	index := map[string]int{}
	for _, v := range d.frame.Items {
		if d.project != "" && d.project != v.Project {
			continue
		}
		if d.project != "" || d.all {
			if !d.issues || !v.Running {
				rows = append(rows, row{v.ID, v.Name, v.Running, v.Metrics})
			}
			continue
		}
		i, ok := index[v.Project]
		if !ok {
			i = len(rows)
			index[v.Project] = i
			rows = append(rows, row{id: v.Project, name: v.Project, running: true, metrics: p.Metrics{CPU: p.Value(0), Memory: p.Value(0)}})
		}
		r := &rows[i]
		r.running = r.running && v.Running
		if !v.Running {
			continue
		}
		r.metrics.CPU = add(r.metrics.CPU, v.Metrics.CPU)
		r.metrics.Memory = add(r.metrics.Memory, v.Metrics.Memory)
	}
	if d.issues {
		filtered := rows[:0]
		for _, r := range rows {
			if !r.running {
				filtered = append(filtered, r)
			}
		}
		rows = filtered
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].name == rows[j].name {
			return rows[i].id < rows[j].id
		}
		return rows[i].name < rows[j].name
	})
	return rows
}
func add(a, b p.Metric) p.Metric {
	if a.State != p.OK || b.State != p.OK {
		return p.Metric{}
	}
	sum := a.N + b.N
	if math.IsInf(sum, 0) {
		return p.Metric{}
	}
	return p.Value(sum)
}
func (d *Dashboard) position(rows []row) int {
	for i, r := range rows {
		if r.id == d.selected {
			return i
		}
	}
	return 0
}
func (d *Dashboard) move(delta int) {
	rows := d.rows()
	if len(rows) == 0 {
		d.selected = ""
		return
	}
	i := max(0, min(len(rows)-1, d.position(rows)+delta))
	d.selected = rows[i].id
}
func (d *Dashboard) Accept(f p.Frame) {
	if d.menu {
		return
	}
	if d.history == nil {
		d.history = make(map[string][]p.Metric)
	}
	gap := uint64(0)
	if d.frame.Seq > 0 && f.Seq > d.frame.Seq+1 {
		gap = f.Seq - d.frame.Seq - 1
		d.gaps += gap
	}
	d.frame = f
	next := make(map[string][]p.Metric)
	save := func(id string, v p.Metric) {
		a := d.history[id]
		for range min(gap, historySize) {
			a = append(a, p.Metric{})
		}
		a = append(a, v)
		next[id] = a[max(0, len(a)-historySize):]
	}
	for _, v := range f.Items {
		save("c:"+v.ID, v.Metrics.CPU)
	}
	for k, v := range map[string]p.Metric{"CPU": f.Host.CPU, "RAM": f.Host.Memory, "READ": f.Host.Read, "WRITE": f.Host.Write, "RX": f.Host.RX, "TX": f.Host.TX} {
		save(k, v)
	}
	overview := Dashboard{frame: f}
	for _, r := range overview.rows() {
		save("p:"+r.id, r.metrics.CPU)
	}
	d.history = next
	d.move(0)
}
func (d *Dashboard) Key(ev *tcell.EventKey) bool {
	ch := strings.ToLower(string(ev.Rune()))
	if ch == "q" || ev.Key() == tcell.KeyCtrlC {
		return true
	}
	if d.paused != nil {
		if ch == " " {
			d.paused = nil
		}
		return false
	}
	if ev.Key() == tcell.KeyUp {
		d.move(-1)
		return false
	}
	if ev.Key() == tcell.KeyDown {
		d.move(1)
		return false
	}
	if d.menu {
		if ev.Key() == tcell.KeyEnter {
			server := d.position(d.rows())
			*d = Dashboard{Demo: true, Mono: d.Mono, ASCII: d.ASCII, Server: server}
			d.Accept(DemoFrame(server, 1))
		}
		return false
	}
	switch ch {
	case " ":
		frozen := *d
		frozen.history = make(map[string][]p.Metric)
		for k, v := range d.history {
			frozen.history[k] = append([]p.Metric(nil), v...)
		}
		d.paused = &frozen
	case "h":
		d.detail = "@host"
	case "s":
		if d.Demo {
			d.menu = true
			d.selected = servers[d.Server]
		}
	case "i":
		d.issues = !d.issues
		d.move(0)
	case "a":
		d.detail = ""
		d.project = ""
		d.all = !d.all
		d.move(0)
	case "b":
		if d.detail != "" {
			d.detail = ""
		} else {
			d.selected = d.project
			d.project = ""
			d.all = false
			d.move(0)
		}
	}
	if ev.Key() == tcell.KeyEnter && d.selected != "" && d.detail == "" {
		if d.all || d.project != "" {
			d.detail = d.selected
		} else {
			d.project = d.selected
			d.move(0)
		}
	}
	return false
}
