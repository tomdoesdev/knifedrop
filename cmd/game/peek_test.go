package main

import (
	"reflect"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// The peek is a UI decision. Even a long pause, a stack shortcut and a
// click on the underlying fight must not turn it into a room visit.
func TestLanternWaitsForClick(t *testing.T) {
	a := sandboxGame(t)
	a.newRun()
	top := a.view.Stacks[0].ID
	a.selectTool("peek")
	a.useRoom(top)
	seen := a.view
	if a.panel != "below" || seen.Belt[0].Remaining != 0 || seen.Below[0].ID == 0 || seen.Stacks[0].ID != top {
		t.Fatal("Lantern did not lift the second card in place")
	}
	a.now += 60000
	a.in = input{keys: []ebiten.Key{ebiten.Key2}}
	a.handle()
	if a.panel != "below" || a.peek.returning {
		t.Fatal("preview closed without a click")
	}
	a.area("enter", seen.Stacks[1].ID, 0, 0, wide, high)
	closePreview(t, a)
	a.click(zone{kind: "below", id: top})
	closePreview(t, a)
	if !reflect.DeepEqual(seen, a.run.View()) {
		t.Fatal("review or dismissal changed the decision")
	}
}

// A double click while the card slides back must be absorbed by the preview.
func closePreview(t *testing.T, a *app) {
	t.Helper()
	if a.panel != "below" {
		t.Fatal("no preview")
	}
	a.now += liftTime
	for range 2 {
		a.in = input{pressed: true, x: 960, y: 420}
		a.handle()
		a.in = input{released: true, x: 960, y: 420}
		a.handle()
		a.now += frame
	}
	if a.panel != "below" || !a.peek.returning {
		t.Fatal("missing return motion")
	}
	a.now += returnTime
	a.in = input{}
	a.handle()
	a.finish()
	if a.panel != "" || len(a.zones) != 0 {
		t.Fatal("stale controls after putting the card back")
	}
}

// The saved board remembers what was seen. Continue and Hook must not
// reopen the temporary preview or spend another Lantern.
func TestLanternReminderAfterContinue(t *testing.T) {
	a := sandboxGame(t)
	a.newRun()
	top := a.view.Stacks[0].ID
	a.selectTool("peek")
	a.useRoom(top)
	below := a.view.Below[0].ID
	j := reopenProfile(t, a)
	a.back()
	if err := a.slot.close(); err != nil {
		t.Fatal(err)
	}
	a.slot = j
	a.resume()
	if a.panel != "" || below == 0 || a.view.Below[0].ID != below {
		t.Fatal("Continue lost the reminder or replayed the preview")
	}
	a.click(zone{kind: "below", id: top})
	closePreview(t, a)
	a.selectTool("swap")
	a.useRoom(top)
	if a.panel != "" || a.view.Stacks[0].ID != below || a.view.Below[0].ID != top {
		t.Fatal("Hook should exchange the pair without opening a preview")
	}
}
