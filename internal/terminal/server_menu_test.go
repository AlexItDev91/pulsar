package terminal

import (
	"github.com/gdamore/tcell/v2"
	"testing"
)

func TestRemoteServerMenu(t *testing.T) {
	for _, profiles := range [][]ServerProfile{{{ID: "one", Node: "web", Address: "192.0.2.1"}}, {{ID: "one", Node: "web", Address: "192.0.2.1"}, {ID: "two", Node: "web", Address: "192.0.2.1"}}} {
		d := Dashboard{Profile: profiles[0], Profiles: profiles}
		d.Accept(DemoFrame(0, 1))
		press := func(key tcell.Key, ch rune) {
			if d.Key(tcell.NewEventKey(key, ch, tcell.ModNone)) {
				t.Fatal("unexpected exit")
			}
		}
		for _, closeKey := range []tcell.Key{tcell.KeyEnter, tcell.KeyEscape, tcell.KeyRune} {
			press(tcell.KeyRune, 's')
			if !d.picking {
				t.Fatal("missing menu")
			}
			d.Accept(DemoFrame(0, d.frame.Seq+1))
			press(closeKey, 's')
			if d.picking || d.Profile != profiles[0] || d.SwitchTo != "" {
				t.Fatal("lost session")
			}
		}
		if d.frame.Seq != 4 {
			t.Fatal("stream stopped")
		}
		if len(profiles) > 1 {
			press(tcell.KeyRune, 's')
			press(tcell.KeyDown, 0)
			press(tcell.KeyEnter, 0)
			if d.SwitchTo != "two" {
				t.Fatal(d.SwitchTo)
			}
		}
	}
}
