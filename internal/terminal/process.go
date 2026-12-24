package terminal

import (
	"fmt"
	"sort"
	"time"

	p "github.com/AlexItDev91/pulsar/internal/protocol"
	"github.com/gdamore/tcell/v2"
)

type processView struct {
	samples  p.ProcessHistory
	open     bool
	list     liveList
	selected time.Time
}

func (v *processView) accept(f p.Frame) {
	if f.Processes == nil {
		v.samples = nil
		v.list = liveList{}
		v.selected = time.Time{}
		return
	}
	v.list.rows = f.Live
	for _, sample := range f.Recent {
		v.samples.Add(sample)
	}
	v.samples.Add(*f.Processes)
	if !v.selected.IsZero() && v.selected.Before(v.samples[0].At) {
		v.selected = v.samples[0].At
	}
}

func (v *processView) index() int {
	anchor := v.selected
	if v.list.frozen != nil {
		anchor = v.list.frozen.sample.At
	}
	if !anchor.IsZero() {
		for i, s := range v.samples {
			if !s.At.Before(anchor) {
				return i
			}
		}
	}
	return len(v.samples) - 1
}

func (v processView) listing() bool {
	return v.selected.IsZero() && (len(v.list.rows) > 0 || v.list.frozen != nil)
}

func (v *processView) key(key tcell.Key, ch string) {
	switch ch {
	case "p", "b", "l":
		v.open = ch == "l"
		v.list.frozen = nil
		v.list.offset = 0
		v.selected = time.Time{}
		return
	}
	if len(v.samples) == 0 {
		return
	}
	i := v.index()
	if v.listing() && v.list.key(key, ch, v.samples[i]) {
		return
	}
	switch {
	case ch == "k":
		best := -1.0
		for n, s := range v.samples {
			if s.HostCPU.State == p.OK && s.HostCPU.N >= best {
				best = s.HostCPU.N
				i = n
			}
		}
		if best < 0 {
			return
		}
	case key == tcell.KeyLeft:
		i--
	case key == tcell.KeyRight:
		i++
	case key == tcell.KeyPgUp:
		i -= 10
	case key == tcell.KeyPgDn:
		i += 10
	case key == tcell.KeyHome:
		i = 0
	case key == tcell.KeyEnd:
		i = len(v.samples)
	case ch == " ":
		if !v.selected.IsZero() {
			v.selected = time.Time{}
			return
		}
	default:
		return
	}
	v.list.frozen = nil
	if i >= len(v.samples) {
		v.selected = time.Time{}
		return
	}
	v.selected = v.samples[max(0, i)].At
}

func (c canvas) processTables(x, y int, s p.ProcessSample) {
	w := (c.w - x) / 2
	for i, rows := range [][]p.Process{s.CPU, s.RAM} {
		left := x + i*w
		col, title := int32(cyan), "CPU"
		if i == 1 {
			col, title = violet, "RAM"
		}
		c.put(left, y, col, "TOP "+title)
		c.put(left+w-17, y, muted, "PID")
		c.put(left+w-10, y, col, title)
		if len(rows) == 0 {
			c.put(left, y+1, muted, "--")
		}
		for j, r := range rows {
			value := number(r.CPU, 1, "%")
			if i == 1 {
				value = memorySize(r.RSS)
			}
			c.put(left, y+1+j, white, fmt.Sprintf("%.*s", w-20, r.Name))
			c.put(left+w-20, y+1+j, muted, fmt.Sprintf("%7d", r.PID))
			c.put(left+w-12, y+1+j, col, fmt.Sprintf("%10s", value))
		}
	}
}

func memorySize(bytes uint64) string {
	if bytes >= gib {
		return fmt.Sprintf("%.1f GiB", float64(bytes)/gib)
	}
	return fmt.Sprintf("%.1f MiB", float64(bytes)/mib)
}

// Select at most one peak per ten-second interval, newest first on ties.
func (v processView) peaks(limit int) []p.ProcessSample {
	var peaks []p.ProcessSample
	for i := len(v.samples) - 1; i >= 0; i-- {
		s := v.samples[i]
		if s.HostCPU.State != p.OK {
			continue
		}
		n := len(peaks)
		if n == 0 || peaks[n-1].At.Unix()/10 != s.At.Unix()/10 {
			peaks = append(peaks, s)
		} else if s.HostCPU.N > peaks[n-1].HostCPU.N {
			peaks[n-1] = s
		}
	}
	sort.SliceStable(peaks, func(i, j int) bool { return peaks[i].HostCPU.N > peaks[j].HostCPU.N })
	peaks = peaks[:min(len(peaks), limit)]
	return peaks
}

func (v *processView) draw(c canvas, y int) {
	if v.listing() {
		v.list.draw(c, y, v.samples[v.index()])
		return
	}
	c.put(2, c.h-1, muted, "LEFT/RIGHT Time  K Peak  L Live  B Back  Q Quit")
	if len(v.samples) == 0 {
		c.put(2, y, amber, "Process data unavailable from this collector")
		return
	}
	i := v.index()
	s := v.samples[i]
	c.put(2, y, white, fmt.Sprintf("PROCESSES  %s UTC   Host CPU %s", s.At.UTC().Format("15:04:05"), number(s.HostCPU, 1, "%")))
	if s.Partial {
		c.put(c.w-10, y, amber, "PARTIAL")
	}
	c.processTables(2, y+1, s)
	y += 7
	c.rule(y)
	y++
	if y >= c.h-3 {
		return
	}
	c.put(2, y, violet, fmt.Sprintf("CPU PEAKS / 5 min   UTC    %d samples", len(v.samples)))
	y++
	c.put(2, y, muted, "UTC       Host CPU  Top Process          PID  Proc CPU")
	y++
	for _, peak := range v.peaks(c.h - y - 1) {
		line := fmt.Sprintf("%s   %6.1f%%", peak.At.UTC().Format("15:04:05"), peak.HostCPU.N)
		if len(peak.CPU) > 0 {
			r := peak.CPU[0]
			line += fmt.Sprintf("  %-16.16s %7d    %5.1f%%", r.Name, r.PID, r.CPU.N)
		}
		col := int32(white)
		if peak.At.Equal(s.At) {
			col = cyan
		}
		c.put(2, y, col, line)
		y++
	}
}

func (v *processView) displayedSample() *p.ProcessSample {
	if v.list.frozen != nil {
		return &v.list.frozen.sample
	}
	if len(v.samples) == 0 {
		return nil
	}
	return &v.samples[v.index()]
}

// Keep the collector visible without changing the order of either ranking.
func (c canvas) collectorStatus(y, width int, s *p.ProcessSample) {
	if s == nil || (s.Collector == nil && !s.Partial) {
		c.ruleWidth(y, width)
		return
	}
	x := 1
	if s.Partial {
		c.put(x, y, amber, " PARTIAL ")
		x += 9
	}
	if r := s.Collector; r != nil {
		cpu, ram := number(r.CPU, 1, "%"), memorySize(r.RSS)
		label := fmt.Sprintf(" %s  PID %d  CPU %s  RAM %s ", r.Name, r.PID, cpu, ram)
		if x+len(label) > width {
			label = fmt.Sprintf(" Pulsar PID %d CPU %s RAM %s ", r.PID, cpu, ram)
		}
		c.put(x, y, muted, fitLabel(label, width-x, c.ascii))
	}
}
