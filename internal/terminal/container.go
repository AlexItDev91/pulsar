package terminal

import (
	"fmt"
	"math"

	p "github.com/AlexItDev91/pulsar/internal/protocol"
)

func (d *Dashboard) drawContainer(c canvas, y int) {
	for _, item := range d.frame.Items {
		if item.ID != d.detail {
			continue
		}
		const prefix = "DOCKER CONTAINER  "
		const separator = " / "
		id := fmt.Sprintf("  %.12s", item.ID)
		width := c.w - 4 - len(prefix) - len(id)
		name := fitLabel(item.Name, width, c.ascii)
		if remaining := width - len(item.Name) - len(separator); remaining > 0 {
			project := workloadLabel(item.Project, item.Environment)
			name += separator + fitLabel(project, remaining, c.ascii)
		}
		c.put(2, y, cyan, prefix+name+id)
		d.drawContainerMetrics(c, y+1, item)
		return
	}
	c.put(2, y, muted, "Instance no longer present")
}

func (d *Dashboard) drawContainerMetrics(c canvas, y int, item p.Item) {
	m := item.Metrics
	key := "c:" + item.ID
	prefix := key + ":"
	x := max(46, c.w-historySize-2)

	cpu := d.history[key]
	c.gauge(y, hostGauge{"CPU", m.CPU, p.Value(100), cyan, healthy})
	c.trend(x, y, cyan, cpu, c.w)
	y++
	ram := d.history[prefix+"RAM"]
	ram.highlightPercent = true
	usage := utilization(m.Memory, m.Capacity)
	color := level(usage, loadWarning)
	col := color.color(violet)
	c.put(2, y, color.color(white), "RAM")
	if usage.State == p.OK {
		ratio := math.Min(1, m.Memory.N/m.Capacity.N)
		c.bar(y, col, ratio)
		c.percent(y, col, ratio)
	}
	limit := number(m.Capacity, mib, " MiB")
	if m.Capacity.State == p.OK && m.Capacity.N == 0 {
		limit = "--"
	}
	text := number(m.Memory, mib, " MiB")
	compact := 32+len(text)+len(" / ")+len(limit) >= x
	if !compact {
		text += " / " + limit
	}
	c.put(32, y, col, text)
	c.trend(x, y, violet, ram, c.w)
	if compact {
		c.put(2, y+1, muted, "CAPACITY")
		c.put(32, y+1, muted, limit)
	}
	y += 2
	for _, r := range []struct {
		label, key string
		value      p.Metric
		scale      float64
		unit       string
		color      int32
	}{
		{"READ", "READ", m.Read, mib, " MiB/s", cyan},
		{"WRITE", "WRITE", m.Write, mib, " MiB/s", violet},
		{"NET RX", "RX", m.RX, bytesPerMegabit, " Mb/s", cyan},
		{"NET TX", "TX", m.TX, bytesPerMegabit, " Mb/s", violet},
	} {
		if r.label == "NET RX" {
			y++
		}
		data := d.history[prefix+r.key].tail(c.w - x - 1)
		c.put(2, y, white, r.label)
		if r.value.State == p.OK {
			c.bar(y, r.color, r.value.N/data.ceiling)
		}
		reading := number(r.value, r.scale, r.unit)
		if r.value.State == p.OK {
			withScale := fmt.Sprintf("%.1f / %.1f%s", r.value.N/r.scale, data.ceiling/r.scale, r.unit)
			if 32+len(withScale) < x {
				reading = withScale
			}
		}
		c.put(32, y, r.color, reading)
		c.graph(x, y, r.color, data)
		y++
	}
	if y+2 < c.h-1 {
		c.rule(y + 1)
		y += 2
	}
	if y < c.h-1 {
		c.put(2, y, muted, fmt.Sprintf("CPU 100%% = 1 core   I/O + NET: auto   %d samples", min(historySize, c.w-x-1)))
	}
}
