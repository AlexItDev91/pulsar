package terminal

import (
	"slices"

	"github.com/gdamore/tcell/v2"
)

type ServerProfile struct {
	ID, Node, Address string
}

func (s ServerProfile) label() string {
	if s.ID == "" {
		return ""
	}
	return s.Node + " / " + s.Address
}

// Keep the SSH stream running until a different profile is confirmed.
func (d *Dashboard) serverKey(key tcell.Key, ch string) bool {
	if !d.picking {
		if len(d.Profiles) == 0 || ch != "s" {
			return false
		}
		d.picking = true
		d.cursor = max(0, slices.Index(d.Profiles, d.Profile))
		return true
	}
	switch {
	case ch == "s" || ch == "b" || key == tcell.KeyEscape:
		d.picking = false
	case key == tcell.KeyDown:
		d.cursor = min(len(d.Profiles)-1, d.cursor+1)
	case key == tcell.KeyUp:
		d.cursor = max(0, d.cursor-1)
	case key == tcell.KeyEnter:
		d.picking = false
		if next := d.Profiles[d.cursor]; next.ID != d.Profile.ID {
			d.SwitchTo = next.ID
		}
	}
	return true
}

func (d *Dashboard) drawServers(c canvas, y int) {
	c.rule(y)
	c.put(2, y+2, cyan, "Select Server")
	height := c.h - y - 6
	first := max(0, d.cursor-height+1)
	for i := first; i < min(len(d.Profiles), first+height); i++ {
		row := y + 4 + i - first
		col := int32(white)
		if i == d.cursor {
			c.put(1, row, cyan, ">")
			col = cyan
		}
		c.put(4, row, col, fitProfile(d.Profiles[i].ID+" : "+d.Profiles[i].label(), c.w-16, c.ascii))
		if d.Profiles[i] == d.Profile {
			c.put(c.w-9, row, green, "Current")
		}
	}
	c.put(2, c.h-1, muted, "UP/DOWN Select  ENTER Connect  ESC Back  Q Quit")
}
