package observe

import (
	"strconv"
	"strings"

	p "github.com/AlexItDev91/pulsar/internal/protocol"
)

type processStat struct {
	pid, ppid         int
	self              bool
	name              string
	start, ticks, rss uint64
}
type Processes struct {
	last          map[int]processStat
	total, uptime uint64
}

// The comm field can contain spaces, parentheses and terminal control bytes.
func parseProcess(raw string, pageSize uint64) (processStat, bool) {
	var v processStat
	prefix, tail, ok := strings.Cut(raw, " (")
	end := strings.LastIndexByte(tail, ')')
	if !ok || end < 0 {
		return v, false
	}
	pid, e := strconv.Atoi(prefix)
	if e != nil || pid <= 0 {
		return v, false
	}
	// Stop at RSS. Linux exposes many more counters that we never use.
	var fields [22]string
	n := 0
	for field := range strings.FieldsSeq(tail[end+1:]) {
		fields[n] = field
		n++
		if n == len(fields) {
			break
		}
	}
	if n < len(fields) || fields[0] == "Z" || fields[0] == "X" {
		return v, false
	}
	ppid, err := strconv.Atoi(fields[1])
	if err != nil || ppid < 0 {
		return v, false
	}
	user, e1 := strconv.ParseUint(fields[11], 10, 64)
	sys, e2 := strconv.ParseUint(fields[12], 10, 64)
	start, e3 := strconv.ParseUint(fields[19], 10, 64)
	rss, e4 := strconv.ParseUint(fields[21], 10, 64)
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil {
		return v, false
	}
	name := strings.Clone(tail[:min(end, 32)])
	if name == "" {
		name = "unnamed"
	} else if !p.ValidLabel(name) {
		name = strings.Map(func(r rune) rune {
			if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '-' {
				return r
			}
			return '_'
		}, name)
	}
	return processStat{pid: pid, ppid: ppid, start: start, name: name, ticks: user + sys, rss: rss * pageSize}, true
}

func insertTop(rows []p.Process, r p.Process, higher func(p.Process, p.Process) bool) []p.Process {
	i := len(rows)
	for i > 0 && higher(r, rows[i-1]) {
		i--
	}
	if i >= p.TopProcesses {
		return rows
	}
	if len(rows) < p.TopProcesses {
		rows = append(rows, p.Process{})
	}
	copy(rows[i+1:], rows[i:])
	rows[i] = r
	return rows
}

func byCPU(a, b p.Process) bool { return a.CPU.N > b.CPU.N || a.CPU.N == b.CPU.N && a.PID < b.PID }
func byRAM(a, b p.Process) bool { return a.RSS > b.RSS || a.RSS == b.RSS && a.PID < b.PID }

func (t *Processes) rank(list []processStat, total, uptime uint64) (p.ProcessSample, []p.Process) {
	live := make([]p.Process, 0, len(list))
	var s p.ProcessSample
	next := make(map[int]processStat, len(list))
	for _, v := range list {
		next[v.pid] = v
		r := p.Process{PID: v.pid, PPID: v.ppid, Start: v.start, Name: v.name, RSS: v.rss}
		old, found := t.last[v.pid]
		same := found && v.start == old.start
		if !same {
			old.ticks = 0
		}
		born := !same && t.uptime > 0 && v.start >= t.uptime && v.start <= uptime
		if t.total > 0 && total > t.total && (same || born) && v.ticks >= old.ticks {
			r.CPU = p.Value(min(100, 100*float64(v.ticks-old.ticks)/float64(total-t.total)))
		}
		if v.self {
			r.Name = p.CollectorName
		}
		if r.CPU.N > 0 {
			s.CPU = insertTop(s.CPU, r, byCPU)
		}
		live = append(live, r)
		if r.RSS > 0 {
			s.RAM = insertTop(s.RAM, r, byRAM)
		}
	}
	t.last, t.total, t.uptime = next, total, uptime
	if len(live) > p.MaxLiveProcesses {
		// Reserve the memory leaders, then fill every remaining slot by CPU.
		p.SortLiveProcesses(live, true)
		p.SortLiveProcesses(live[p.OverviewLimit:], false)
		live = live[:p.MaxLiveProcesses]
		p.SortLiveProcesses(live, false)
		s.Partial = true
	}
	return s, live
}
