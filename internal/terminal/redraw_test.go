package terminal

import (
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

// Track the cells tcell would send to the terminal on Show.
type measuredScreen struct {
	tcell.Screen
	cells       tcell.CellBuffer
	w, h, dirty int
}

func (s *measuredScreen) Size() (int, int)               { return s.w, s.h }
func (s *measuredScreen) Fill(r rune, style tcell.Style) { s.cells.Fill(r, style) }
func (s *measuredScreen) SetContent(x, y int, r rune, comb []rune, style tcell.Style) {
	s.cells.Put(x, y, string(append([]rune{r}, comb...)), style)
}
func (s *measuredScreen) Show() {
	s.dirty = 0
	for y := range s.h {
		for x := range s.w {
			if s.cells.Dirty(x, y) {
				s.dirty++
				s.cells.SetDirty(x, y, false)
			}
		}
	}
}
func TestPausedScreenUpdatesOnlyOnResizeOrResume(t *testing.T) {
	s := &measuredScreen{w: 100, h: 24}
	s.cells.Resize(s.w, s.h)
	d := Dashboard{Demo: true}
	d.Accept(DemoFrame(0, 1))
	pause := tcell.NewEventKey(tcell.KeyRune, ' ', tcell.ModNone)
	d.Key(pause)
	d.Draw(s, time.Now())
	d.Accept(DemoFrame(0, 2))
	d.Draw(s, time.Now())
	if s.dirty != 0 {
		t.Errorf("%d cells redrawn while paused", s.dirty)
	}
	s.w = 70
	s.cells.Resize(s.w, s.h)
	d.Draw(s, time.Now())
	if s.dirty == 0 {
		t.Error("resize did not update layout")
	}
	d.Key(pause)
	d.Draw(s, time.Now())
	if s.dirty == 0 {
		t.Error("resume did not show latest snapshot")
	}
}
