package main

import (
	"reflect"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/engine"
)

// A blind pull must move the real pair once, even if the player clicks
// over the incoming room or closes the game before the motion finishes.
func TestHookSettlesWithoutEntering(t *testing.T) {
	a := sandboxGame(t)
	a.newRun()
	old := a.view.Stacks[1]
	a.selectTool("swap")
	a.useRoom(old.ID)
	assertMotion(t, a, pullForward, old)
	landed := a.view
	if landed.Belt[1].Remaining != 0 || landed.Below[1].ID != old.ID || landed.Stacks[1].ID == old.ID {
		t.Fatal("Hook did not put the old face under the new one")
	}
	saved := reopenProfile(t, a)
	a.area("enter", landed.Stacks[1].ID, 0, 0, wide, high)
	a.in = input{keys: []ebiten.Key{ebiten.Key2}}
	a.handle()
	a.in = input{pressed: true, x: 960, y: 520}
	a.handle()
	a.in = input{released: true, x: 960, y: 520}
	a.handle()
	if a.motion != nil || len(a.zones) != 0 || !reflect.DeepEqual(a.run.View(), landed) {
		t.Fatal("a shortcut or click on the moving face reached the room")
	}
	a.back()
	if err := a.slot.close(); err != nil {
		t.Fatal(err)
	}
	a.slot = saved
	a.resume()
	if a.motion != nil || !reflect.DeepEqual(a.view, landed) {
		t.Fatal("Continue should open directly on the saved pair")
	}
}

// A chest and a fight both pay via Collect. Their outgoing faces need
// different exits, even when the newly exposed card is a fight too.
func TestChestLiftsAndPassCanSkip(t *testing.T) {
	a := sandboxGame(t)
	a.newRun()
	chest := a.view.Stacks[2]
	if chest.Kind != "chest" {
		t.Fatal("expected the opening chest")
	}
	a.useRoom(chest.ID)
	if a.motion != nil || a.view.Decision != engine.Reward {
		t.Fatal("chest left before Collect")
	}
	a.act("claim", chest.ID)
	assertMotion(t, a, liftAway, chest)
	a.now = a.motion.start + a.motion.duration + frame
	a.finish()
	if a.motion != nil || len(a.view.Gear) != 1 {
		t.Fatal("chest did not finish once")
	}

	a.act("pass", a.view.Stacks[0].ID)
	a.in = input{keys: []ebiten.Key{ebiten.KeySpace}}
	a.handle()
	if a.motion != nil || a.view.Decision != engine.Table {
		t.Fatal("Space should finish the discard")
	}
}

// A saved reward retains the defeated face. Burn it only after collection,
// never on entering or leaving a chapter phase.
func TestVictoryBurnAfterContinue(t *testing.T) {
	a := sandboxGame(t)
	a.newRun()
	old := a.view.Stacks[1]
	a.useRoom(old.ID)
	a.skip()
	b := a.view.Combat
	a.release(zone{kind: "die", id: b.Rolls[3].ID}, zone{kind: "card", id: b.Hand[0].ID})
	a.click(zone{kind: "foe", id: b.Foes[0].ID})
	a.skip()
	a.click(zone{kind: "die", id: a.view.Combat.Rolls[0].ID})
	a.click(zone{kind: "ability"})
	a.skip()
	b = a.view.Combat
	a.release(zone{kind: "die", id: b.Rolls[0].ID}, zone{kind: "card", id: b.Hand[1].ID})
	a.click(zone{kind: "foe", id: b.Foes[1].ID})
	a.skip()
	if a.view.Decision != engine.Reward {
		t.Fatal("expected fight reward")
	}
	saved := reopenProfile(t, a)
	a.back()
	if err := a.slot.close(); err != nil {
		t.Fatal(err)
	}
	a.slot = saved
	a.resume()
	a.act("claim", old.ID)
	assertMotion(t, a, burnAway, old)
	// The portal must not light up or accept a click through the burning card.
	under := a.view.Stacks[1]
	a.area("enter", under.ID, 0, 0, wide, high)
	a.in = input{x: 960, y: 500}
	if a.under().kind != "" {
		t.Fatal("portal became active before the defeated card cleared")
	}
	a.in = input{keys: []ebiten.Key{ebiten.KeySpace}}
	a.handle()
	a.useRoom(a.view.Stacks[1].ID)
	if a.motion != nil || a.view.Phase != 2 {
		t.Fatal("a new deal is not a single-card reveal")
	}
	camp := a.view.Stacks[0]
	a.useRoom(camp.ID)
	a.act("leave", 0)
	if a.motion != nil || a.view.Stacks[0].ID != camp.ID {
		t.Fatal("browsing consumed Camp")
	}
}

// Identical names can conceal a real change. An empty pile is also a
// legitimate destination for the last spent card.
func TestSameNameAndLastCard(t *testing.T) {
	v := engine.View{Decision: engine.Table, Phase: 1}
	v.Stacks[2] = engine.Room{ID: 8, Name: "Iron chest", Kind: "chest"}
	for _, id := range []engine.ID{9, 0} {
		next := v
		next.Stacks[2].ID = id
		m := changedStack(v, next, 0)
		if m == nil || m.stack != 2 || m.kind != liftAway {
			t.Fatal("missing discard", id)
		}
	}
}

func assertMotion(t *testing.T, a *app, kind motionKind, old engine.Room) {
	t.Helper()
	if a.motion == nil || a.motion.kind != kind || a.motion.previous.ID != old.ID {
		t.Fatalf("wrong transition for %s: %+v", old.Name, a.motion)
	}
}
