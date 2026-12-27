package terminal

import (
	"fmt"
	p "github.com/AlexItDev91/pulsar/internal/protocol"
	"github.com/gdamore/tcell/v2"
	"math"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	cyan   = 0x5dfaec
	violet = 0xc088ff
	white  = 0xe6edf8
	muted  = 0x87a5c8
	green  = 0x5de5a0
	amber  = 0xffbd69
	red    = 0xff606b
	base   = 0x0b101b
)

var logo = []string{
	"██████▖  ██   ██  ██       ▟█████▌   ▟███▙   ██████▖",
	"██   ██  ██   ██  ██       ██       ██   ██  ██   ██",
	"██████▘  ██   ██  ██       ▝█████▖  ███████  ██████▘",
	"██       ██   ██  ██            ██  ██   ██  ██  ▜█▙",
	"██       ▝█████▘  ███████  ▐█████▘  ██   ██  ██   ██",
}

type canvas struct {
	tcell.Screen
	w, h        int
	mono, ascii bool
	painted     []bool
}

func (c canvas) put(x, y int, color int32, s string) {
	style := tcell.StyleDefault
	if !c.mono {
		style = style.Foreground(tcell.NewHexColor(color)).Background(tcell.NewHexColor(base))
	}
	for _, r := range s {
		if x >= c.w {
			return
		}
		if x >= 0 && y >= 0 && y < c.h {
			if c.painted != nil {
				c.painted[y*c.w+x] = true
			}
			c.SetContent(x, y, r, nil, style)
		}
		x++
	}
}
func (c canvas) rule(y int) { c.ruleWidth(y, c.w) }
func (c canvas) ruleWidth(y, width int) {
	ch := "─"
	if c.ascii {
		ch = "-"
	}
	c.put(0, y, 0x35485f, strings.Repeat(ch, width))
}
func (data series) tail(width int) series {
	data.samples = data.samples[max(0, len(data.samples)-width):]
	return data
}
func (c canvas) trend(x, y int, col int32, data series, end int) {
	c.graph(x, y, col, data.tail(end-x-1))
}

func (c canvas) graph(x, y int, col int32, data series) {
	if data.ceiling == percentScale {
		for i, m := range data.samples {
			if m.State == p.OK {
				color := col
				if data.highlightPercent {
					color = level(m, loadWarning).color(col)
				}
				c.put(x+i, y, color, percentGlyph(m.N, c.ascii))
			}
		}
		return
	}
	c.rateGraph(x, y, col, data)
}

// Reserve a full block for 100% and distinguish multi-core CPU from one full core.
func percentGlyph(value float64, ascii bool) string {
	glyphs := "·▁▂▃▄▅▆▇█↑"
	if ascii {
		glyphs = ".:_-=+*#@^"
	}
	level := 0
	switch {
	case value > 100:
		level = 9
	case value == 100:
		level = 8
	case value > 0:
		level = max(1, min(7, int(math.Round(value*8/100))))
	}
	return string([]rune(glyphs)[level])
}

func (c canvas) rateGraph(x, y int, col int32, data series) {
	glyph := []rune("▁▂▃▄▅▆▇█")
	if c.ascii {
		glyph = []rune("._-=+*#@")
	}
	for i, m := range data.samples {
		if m.State == p.OK {
			level := math.Round((m.N / data.ceiling) * float64(len(glyph)-1))
			c.put(x+i, y, col, string(glyph[int(level)]))
		}
	}
}
func number(v p.Metric, scale float64, unit string) string {
	switch v.State {
	case p.Unsupported:
		return "N/A"
	case p.Disabled:
		return "off"
	case p.OK:
		return fmt.Sprintf("%.1f%s", v.N/scale, unit)
	}
	return "--"
}

type hostGauge struct {
	label       string
	used, limit p.Metric
	normal      int32
	severity    severity
}

func (c canvas) bar(y int, col int32, ratio float64) {
	full, empty := "━", "┄"
	if c.ascii {
		full, empty = "#", "."
	}
	const width = 16
	filled := int(math.Round(width * ratio))
	if ratio < 1 {
		filled = min(filled, width-1)
	}
	c.put(9+filled, y, muted, strings.Repeat(empty, width-filled))
	c.put(9, y, col, strings.Repeat(full, filled))
}

func (c canvas) percent(y int, col int32, ratio float64) {
	percent := int(100 * ratio)
	// Multiplying a ratio such as 0.29 by 100 can land just below 29.
	if float64(percent+1)/100 <= ratio {
		percent++
	}
	c.put(26, y, col, fmt.Sprintf("%3d%%", percent))
}

func (c canvas) gauge(y int, g hostGauge) {
	label, n, limit := g.label, g.used, g.limit
	col := g.severity.color(g.normal)
	c.put(2, y, g.severity.color(white), label)
	var desc string
	if label == "CPU" {
		display := n
		if n.State == p.OK && n.N < 100 {
			display.N = math.Floor(n.N*10) / 10
		}
		desc = number(display, 1, "%")
	} else {
		desc = number(n, gib, " GiB") + " / " + number(limit, gib, " GiB")
	}
	if n.State == p.OK && limit.State == p.OK && limit.N > 0 {
		ratio := min(1.0, n.N/limit.N)
		c.bar(y, col, ratio)
		if label != "CPU" {
			c.percent(y, col, ratio)
		}
	}
	c.put(32, y, col, desc)
}

// Names, labels and SSH addresses are validated single-cell ASCII labels.
func fitLabel(profile string, width int, ascii bool) string {
	if len(profile) <= width {
		return profile
	}
	marker := "…"
	if ascii {
		marker = "..."
	}
	markerWidth := utf8.RuneCountInString(marker)
	shorten := func(label string, n int) string {
		if len(label) <= n {
			return label
		}
		if n <= markerWidth {
			return strings.Repeat(".", max(n, 0))
		}
		return label[:n-markerWidth] + marker
	}
	const sep = " / "
	id, env, ok := strings.Cut(profile, sep)
	room := width - len(sep)
	if !ok || room < 2*(markerWidth+1) {
		return shorten(profile, width)
	}
	idWidth := room - len(env)
	if idWidth <= markerWidth {
		idWidth = min(len(id), room/2)
	}
	return shorten(id, idWidth) + sep + shorten(env, room-idWidth)
}

func (d *Dashboard) Draw(s tcell.Screen, now time.Time) {
	w, h := s.Size()
	c := canvas{s, w, h, d.Mono, d.ASCII, make([]bool, w*h)}
	style := tcell.StyleDefault
	if !c.mono {
		style = style.Background(tcell.NewHexColor(base))
	}
	// Blanking the screen before drawing marks unchanged text dirty in tcell.
	defer func() {
		for i, painted := range c.painted {
			if !painted {
				s.SetContent(i%w, i/w, ' ', nil, style)
			}
		}
		s.Show()
	}()
	if w < 60 || h < 16 {
		c.put(0, 0, amber, "PULSAR  60x16 minimum   Q Quit")
		return
	}
	active := d
	paused := d.paused != nil
	state := "LIVE"
	if d.processes.open && d.processes.list.frozen != nil {
		state = "PAUSED"
	} else if d.processes.open && !d.processes.selected.IsZero() {
		state = "HISTORY"
	} else if d.frame.Stale(now) {
		state = "STALE"
	}
	if d.paused != nil {
		d = d.paused
		state = "PAUSED"
	}
	if active.Reconnecting {
		state = "RECONNECTING"
	}
	const margin = 2
	const compactLogo = "PULSAR"
	y := 1
	if !c.ascii && w >= 80 && h >= 24 {
		for i, line := range logo {
			for j, r := range []rune(line) {
				c.put(j+margin, i, []int32{cyan, 0x48ddfd, 0x66aeff, 0x828aff, 0xa588ff, violet}[j/9], string(r))
			}
		}
		y = len(logo)
	} else {
		c.put(margin, 0, cyan, compactLogo)
	}
	badge := ""
	badgeColor := int32(green)
	if state == "LIVE" && d.frame.Seq != 0 {
		badge = "  " + d.status.overall.label()
		badgeColor = d.status.overall.color(green)
		if d.status.overall == unknown {
			badgeColor = muted
		}
	}
	if d.Demo {
		state = "DEMO  " + state
	}
	side := w
	if w >= 104 && !active.picking && !d.menu && !d.processes.open && d.detail == "" && len(d.frame.Live) > 0 {
		side = w - 47
		start := max(0, min(y+2, h-2-2*(1+min(len(d.frame.Live), p.OverviewLimit))))
		c.rankings(side+1, start, h-2-start, d)
	}
	drawState := func(x, row int) {
		c.put(x, row, amber, state)
		c.put(x+len(state), row, badgeColor, badge)
	}
	statusWidth := len(state) + len(badge)
	profile := d.Profile.label()
	if y > 1 && profile != "" {
		y++ // Leave one empty line below the full logo.
		end := side - margin - statusWidth
		c.put(margin, y, amber, fitLabel(profile, end-2*margin, c.ascii))
		drawState(end, y)
		y++
	} else {
		right := side - margin - statusWidth
		if profile != "" {
			label := fitLabel(profile, right-len(compactLogo)-2*margin-2, c.ascii)
			c.put(right-2-utf8.RuneCountInString(label), 0, amber, label)
		}
		statusRow := 0
		if y > 1 && right < 2*margin+utf8.RuneCountInString(logo[0]) {
			statusRow = y
			y++
		}
		drawState(right, statusRow)
	}
	if active.picking {
		active.drawServers(c, y)
		return
	}
	if d.menu {
		c.rule(y)
		c.put(2, y+2, cyan, "Select Server")
		for i, r := range d.rows() {
			c.row(y+4+i, r.name, r.id == d.selected)
		}
		c.put(2, h-1, muted, "UP/DOWN Select   ENTER Connect   Q Quit")
		return
	}
	if d.detail == "" && !d.processes.open && d.frame.Processes != nil && d.frame.Processes.Partial {
		c.put(2, y, amber, "PARTIAL")
	} else if profile != "" || y == 1 {
		c.ruleWidth(y, side)
	}
	y++
	if d.frame.Seq == 0 {
		c.put(2, y, muted, "Waiting for first snapshot...")
		return
	}
	if d.processes.open {
		d.processes.draw(c, y)
		return
	}
	stamp := fmt.Sprintf("%s UTC    #%d", d.frame.At.UTC().Format("15:04:05"), d.frame.Seq)
	if d.Profile.ID == "" {
		stamp = fmt.Sprintf("%.24s   %s", d.frame.Name, stamp)
	}
	c.put(2, y, white, stamp)
	if d.gaps > 0 {
		c.put(side-18, y, amber, fmt.Sprintf("missed %d", d.gaps))
	}
	y++
	if d.detail != "" {
		d.drawDetail(c, y)
		return
	}
	m := d.frame.Host
	inline := d.frame.Docker != p.Disabled || h-y < 15 || side == w && len(d.frame.Live) > 0
	if m.CPU.State != p.Unsupported {
		c.gauge(y, hostGauge{"CPU", m.CPU, p.Value(100), cyan, d.status.cpu})
		c.gauge(y+1, hostGauge{"RAM", m.Memory, m.Capacity, violet, d.status.ram})
		c.gauge(y+2, hostGauge{"DISK", m.Disk, m.DiskTotal, muted, d.status.disk})
		if side >= 66 && inline {
			x := max(56, side-32)
			c.trend(x, y, cyan, d.history["CPU"], side)
			c.trend(x, y+1, violet, d.history["RAM"], side)
		}
		y += 3
		c.put(2, y, cyan, "READ   "+number(m.Read, mib, " MiB/s"))
		c.put(30, y, cyan, "RX   "+number(m.RX, bytesPerMegabit, " Mb/s"))
		c.put(2, y+1, violet, "WRITE  "+number(m.Write, mib, " MiB/s"))
		c.put(30, y+1, violet, "TX   "+number(m.TX, bytesPerMegabit, " Mb/s"))
		if side >= 116 && inline {
			c.graph(side-64, y, cyan, d.history["READ"])
			c.graph(side-64, y+1, violet, d.history["WRITE"])
			c.graph(side-32, y, cyan, d.history["RX"])
			c.graph(side-32, y+1, violet, d.history["TX"])
		}
		y += 2
	} else {
		c.put(2, y, muted, "Linux host counters unavailable on this platform")
		y++
	}
	if side == w && len(d.frame.Live) > 0 {
		if d.frame.Docker == p.Disabled {
			c.rankings(2, y, h-y-1, d)
			d.hostHelp(c, paused)
			return
		}
		// Keep room for the Docker table even on a short terminal.
		const tableChrome, minRows = 4, 4
		y += c.rankings(2, y, h-y-tableChrome-minRows, d)
	}
	c.ruleWidth(y, side)
	y++
	if d.frame.Docker == p.Disabled {
		d.drawHostHistory(c, y, paused)
		return
	}
	header := "DOCKER CONTAINERS"
	key := "c:"
	if d.grouped && d.project == "" {
		header = "DOCKER PROJECTS"
		key = "p:"
		if d.issues {
			c.put(4, y-1, amber, "Projects with stopped containers")
		}
	} else if d.issues {
		header = "STOPPED CONTAINERS"
	}
	if d.project != "" {
		c.put(4, y-1, cyan, fitLabel("Project: "+d.project, side-6, c.ascii))
	}
	c.put(4, y, muted, fmt.Sprintf("%-21.21s STATE     CPU       MEMORY", header))
	if side >= 88 {
		c.put(56, y, muted, "CPU / 30 samples (100% per core)")
	} else if side >= 66 {
		c.put(56, y, muted, "CPU Trend")
	}
	y++
	rows := d.rows()
	if len(rows) == 0 {
		msg := "No Docker containers"
		if d.issues {
			msg = "No stopped containers"
		}
		if d.frame.Docker == p.Unknown {
			msg = "Docker unavailable or inventory too large"
		}
		c.put(2, y, amber, msg)
	}
	pos := d.position(rows)
	n := max(1, h-y-2)
	start := max(0, pos-n+1)
	for i := start; i < min(len(rows), start+n); i++ {
		r := rows[i]
		col := int32(green)
		status := "UP"
		if !r.running {
			status = "DOWN"
			col = amber
			if key == "p:" {
				status = "CHECK"
			}
		}
		c.row(y, r.name, r.id == d.selected)
		c.put(26, y, col, status)
		c.put(32, y, white, fmt.Sprintf("%7s %12s", number(r.metrics.CPU, 1, "%"), number(r.metrics.Memory, mib, " MiB")))
		if side >= 66 {
			c.trend(56, y, cyan, d.history[key+r.id], side)
		}
		y++
	}
	navigation := "ENTER Open"
	if d.grouped || d.issues {
		navigation += "  B Back  A All"
	} else {
		navigation += "  G Projects"
	}
	if d.issues {
		navigation += "  I Clear filter"
	} else {
		navigation += "  I Stopped"
	}
	actions := "H Host  P Processes  SPACE Pause  Q Quit"
	if d.Demo || d.Profile.ID != "" {
		actions += "  S Servers"
	}
	help := navigation + "  " + actions
	if paused {
		help = "SPACE Resume   Q Quit"
	}
	if len(help) > w-2*margin {
		c.put(margin, h-2, muted, navigation)
		help = actions
	} else {
		c.rule(h - 2)
	}
	c.put(margin, h-1, muted, help)
}
func (c canvas) row(y int, name string, selected bool) {
	col := int32(white)
	if selected {
		col = cyan
		c.put(1, y, col, ">")
	}
	c.put(4, y, col, fitLabel(name, 21, c.ascii))
}
func (d *Dashboard) drawDetail(c canvas, y int) {
	c.put(2, c.h-1, muted, "B Back   SPACE Pause   Q Quit")
	if d.detail != "@host" {
		d.drawContainer(c, y)
		return
	}
	m := d.frame.Host
	c.put(2, y, cyan, "HOST")
	y++
	for i, r := range []struct {
		name  string
		value p.Metric
		scale float64
		unit  string
	}{
		{"CPU", m.CPU, 1, "%"}, {"RAM", m.Memory, mib, " MiB"}, {"CAPACITY", m.Capacity, mib, " MiB"}, {"DISK", m.Disk, gib, " GiB"}, {"READ", m.Read, mib, " MiB/s"}, {"WRITE", m.Write, mib, " MiB/s"}, {"NET RX", m.RX, bytesPerMegabit, " Mb/s"}, {"NET TX", m.TX, bytesPerMegabit, " Mb/s"},
	} {
		col := int32(cyan)
		if i%2 == 1 {
			col = violet
		}
		valueColor := col
		switch r.name {
		case "CPU":
			valueColor = d.status.cpu.color(col)
		case "RAM":
			valueColor = d.status.ram.color(col)
		case "DISK":
			valueColor = d.status.disk.color(col)
		}
		c.put(2, y, valueColor, fmt.Sprintf("%-10s %s", r.name, number(r.value, r.scale, r.unit)))
		k := strings.TrimPrefix(r.name, "NET ")
		if w := c.w; w >= 70 {
			c.graph(w-32, y, col, d.history[k])
		}
		y++
	}
}

func (d *Dashboard) drawHostHistory(c canvas, y int, paused bool) {
	if d.frame.Host.CPU.State != p.Unsupported && c.h-y >= 9 {
		c.put(2, y, muted, "HOST HISTORY / 30 samples   0-100%   I/O + NET: auto")
		if d.frame.Processes != nil && len(d.frame.Live) == 0 && c.w >= 104 {
			c.processTables(42, y+1, *d.frame.Processes)
		}
		for i, name := range []string{"CPU", "RAM", "READ", "WRITE", "RX", "TX"} {
			col := int32(cyan)
			switch name {
			case "RAM", "WRITE", "TX":
				col = violet

			}
			c.put(2, y+i+1, col, name)
			c.graph(10, y+i+1, col, d.history[name])
		}
	}
	c.rule(c.h - 2)
	d.hostHelp(c, paused)
}

func (d *Dashboard) hostHelp(c canvas, paused bool) {
	help := "H Host  P Processes  SPACE Pause  Q Quit"
	if d.Profile.ID != "" {
		help += "   S Servers"
	}
	if paused {
		help = "SPACE Resume   Q Quit"
	}
	c.put(2, c.h-1, muted, help)
}
