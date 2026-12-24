package terminal

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestDemoSequenceAfterReselectingServer(t *testing.T) {
	d := Dashboard{Demo: true}
	for range historySize {
		d.AdvanceDemo()
	}
	d.Key(tcell.NewEventKey(tcell.KeyRune, 's', tcell.ModNone))
	d.AdvanceDemo()
	d.Key(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone))
	d.AdvanceDemo()
	if d.frame.Seq != 2 || d.gaps != 0 {
		t.Fatalf("reopened demo sequence = %d, missed = %d", d.frame.Seq, d.gaps)
	}
}
