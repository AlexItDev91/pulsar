package terminal

import (
	p "github.com/AlexItDev91/pulsar/internal/protocol"
	"github.com/gdamore/tcell/v2"
	"math"
	"sort"
	"strings"
)

const (
	mib              = 1024 * 1024
	gib              = 1024 * mib
	historySize      = 30
	bytesPerMegabit  = 1_000_000 / 8
	percentScale     = 0
	diskRateFloor    = 10 * mib
	networkRateFloor = 10 * bytesPerMegabit
)

type series struct {
	samples          []p.Metric
	ceiling          float64 // Bytes per second, or percentScale for fixed percentage graphs.
	highlightPercent bool
}

func utilization(used, capacity p.Metric) p.Metric {
	if used.State != p.OK || capacity.State != p.OK || capacity.N <= 0 {
		return p.Metric{}
	}
	return p.Value(100 * min(1, used.N/capacity.N))
}

type row struct {
	id, name string
	running  bool
	metrics  p.Metrics
}
type Dashboard struct {
	Reconnecting              bool
	Profiles                  []ServerProfile
	SwitchTo                  string
	picking                   bool
	cursor                    int
	topPage                   int
	Profile                   ServerProfile
	Demo, ASCII, Mono         bool
	Server                    int
	frame                     p.Frame
	status                    hostStatus
	processes                 processView
	paused                    *Dashboard
	history                   map[string]series
	selected, project, detail string
	menu, grouped, issues     bool
	gaps                      uint64
}

func workloadLabel(name, environment string) string {
	if environment == "" {
		return name
	}
	return name + " / " + environment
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
		project := workloadLabel(v.Project, v.Environment)
		if d.project != "" && d.project != project {
			continue
		}
		if !d.grouped || d.project != "" {
			if !d.issues || !v.Running {
				rows = append(rows, row{v.ID, workloadLabel(v.Name, v.Environment), v.Running, v.Metrics})
			}
			continue
		}
		i, ok := index[project]
		if !ok {
			i = len(rows)
			index[project] = i
			rows = append(rows, row{id: project, name: project, running: true, metrics: p.Metrics{CPU: p.Value(0), Memory: p.Value(0)}})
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
	// A new subscription can replay the collector's latest snapshot.
	sameSource := d.frame.Name == f.Name && d.frame.Generation == f.Generation
	if sameSource && d.frame.Seq != 0 && d.frame.Seq == f.Seq {
		return
	}
	if d.frame.Seq != 0 && !sameSource {
		d.history = nil
		d.frame = p.Frame{}
		d.processes = processView{}
		d.gaps = 0
	}
	if d.history == nil {
		d.history = make(map[string]series)
	}
	gap := uint64(0)
	if d.frame.Seq > 0 && f.Seq > d.frame.Seq+1 {
		gap = f.Seq - d.frame.Seq - 1
		d.gaps += gap
	}
	d.status.accept(d.frame, f)
	d.processes.accept(f)
	f.Recent = nil
	d.frame = f
	next := make(map[string]series)
	save := func(id string, v p.Metric, floor float64) {
		data := d.history[id]
		if floor != percentScale {
			data.ceiling = max(data.ceiling, floor)
			if v.State == p.OK {
				data.ceiling = max(data.ceiling, v.N)
			}
		}
		a := data.samples
		for range min(gap, historySize) {
			a = append(a, p.Metric{})
		}
		a = append(a, v)
		data.samples = a[max(0, len(a)-historySize):]
		data.highlightPercent = id == "CPU" || id == "RAM"
		next[id] = data
	}
	saveResources := func(prefix string, m p.Metrics) {
		save(prefix+"RAM", utilization(m.Memory, m.Capacity), percentScale)
		save(prefix+"READ", m.Read, diskRateFloor)
		save(prefix+"WRITE", m.Write, diskRateFloor)
		save(prefix+"RX", m.RX, networkRateFloor)
		save(prefix+"TX", m.TX, networkRateFloor)
	}
	for _, v := range f.Items {
		key := "c:" + v.ID
		save(key, v.Metrics.CPU, percentScale)
		saveResources(key+":", v.Metrics)
	}
	save("CPU", f.Host.CPU, percentScale)
	saveResources("", f.Host)
	overview := Dashboard{frame: f, grouped: true}
	for _, r := range overview.rows() {
		save("p:"+r.id, r.metrics.CPU, percentScale)
	}
	d.history = next
	d.move(0)
}
func (d *Dashboard) Key(ev *tcell.EventKey) bool {
	ch := strings.ToLower(string(ev.Rune()))
	if ch == "q" || ev.Key() == tcell.KeyCtrlC {
		return true
	}
	if d.serverKey(ev.Key(), ch) {
		return false
	}
	if d.paused != nil {
		if ch == " " {
			d.paused = nil
		}
		return false
	}
	if !d.menu && d.processes.open {
		d.processes.key(ev.Key(), ch)
		return false
	}
	if !d.menu && ch == "p" {
		d.processes.list.order = orderName
		d.processes.open = true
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
		frozen.history = make(map[string]series)
		for k, v := range d.history {
			v.samples = append([]p.Metric(nil), v.samples...)
			frozen.history[k] = v
		}
		d.paused = &frozen
	case "t":
		d.topPage++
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
	case "a", "g":
		d.detail = ""
		d.project = ""
		d.grouped = ch == "g"
		if !d.grouped {
			d.issues = false
		}
		d.move(0)
	case "b":
		if d.detail != "" {
			d.detail = ""
		} else if d.project != "" {
			d.selected = d.project
			d.project = ""
			d.move(0)
		} else if d.issues {
			d.issues = false
			d.move(0)
		} else if d.grouped {
			d.grouped = false
			d.move(0)
		}
	}
	if ev.Key() == tcell.KeyEnter && d.selected != "" && d.detail == "" {
		if !d.grouped || d.project != "" {
			d.detail = d.selected
		} else {
			d.project = d.selected
			d.move(0)
		}
	}
	return false
}
