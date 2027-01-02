package main

import (
	"os"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/engine"
	"knifedrop/internal/check"
)

// HoldingGame has a 5 that grows, and a 2 that grows by 6, so it splits.
func holdingGame(t *testing.T) *app {
	t.Helper()
	lua, err := os.ReadFile("../../testdata/kdh/holding.lua")
	check.NoError(t, err)
	return sceneGame(t, 1, string(lua))
}

func (a *app) reach(t *testing.T, kind string) {
	t.Helper()
	for range 200 {
		if a.current.Kind == kind {
			return
		}
		a.now = max(a.now, a.until)
		a.advance()
	}
	t.Fatalf("no %s in this turn", kind)
}

// A die that you held stays where it was while the others tumble. Then it
// grows, and what goes past 6 lands as a die of its own.
func TestHeldDiceStayInTheTray(t *testing.T) {
	a := holdingGame(t)
	for i := range 2 {
		c, ok := a.combat().about(a.view.Combat.Rolls[i].ID, "hold")
		check.FatalIf(t, !ok, "can’t hold die %d", i)
		a.moved(t, c)
		check.ErrorIf(t, a.until != 0 || !a.view.Combat.Rolls[i].Held, "holding die %d isn’t instant", i)
	}
	held := a.view.Combat.Rolls[1].ID
	wasX, _ := a.dieSlot(1)
	a.moved(t, a.picked(t, "end"))
	a.reach(t, "turn")
	for i, d := range a.view.Combat.Rolls {
		x, y, _, rot := a.diePose(i, d)
		still := y == a.diceY() && rot == atRest(d.Face)
		check.ErrorIf(t, still != (d.ID == held || a.kept(d.ID) >= 0), "die %d: still %t", i, still)
		check.ErrorIf(t, d.ID == held && x != wasX, "it jumped from %g to %g", wasX, x)
	}
	a.reach(t, "grow")
	check.ErrorIf(t, a.view.Combat.Rolls[0].Value != 6, "%+v", a.view.Combat.Rolls[0])
	a.reach(t, "split")
	rolls := a.view.Combat.Rolls
	check.ErrorIf(t, !a.landing(rolls[len(rolls)-1].ID), "the new die doesn’t land")
}

// The side that's up shows what the die is worth, not what's cut into it.
func TestGrownDieShowsItsNumber(t *testing.T) {
	d := engine.Roll{Faces: [6]int{1, 2, 3, 4, 5, 6}, Face: 5, Value: 6, Binding: "Lucky"}
	body := (&kit{}).material(d)
	check.ErrorIf(t, body.numbers != [6]int{1, 2, 3, 4, 6, 6} || !body.bound, "%+v", body)
}

func holdingHands(t *testing.T) playerHands {
	t.Helper()
	lua, err := os.ReadFile("../../testdata/kdh/holding.lua")
	check.NoError(t, err)
	return handsOn(t, string(lua))
}

func (h playerHands) roll(i int) engine.Roll { return h.view.Combat.Rolls[i] }

func TestHoldWithTheMouse(t *testing.T) {
	h := holdingHands(t)
	die := h.roll(0).ID
	h.press("hold", die)
	check.ErrorIf(t, !h.roll(0).Held || h.nextValue(die) != 6, "%+v, next %d", h.roll(0), h.nextValue(die))
	h.press("hold", die)
	check.ErrorIf(t, h.roll(0).Held, "it’s still held")
	for _, z := range h.zones {
		check.ErrorIf(t, z.kind == "hold" && z.id == h.roll(3).ID, "an ordinary die has a tab")
	}
}

// Enter goes back and forth on the same die, and the arrows go to the next.
func TestHoldWithTheKeyboard(t *testing.T) {
	h := holdingHands(t)
	h.keys(ebiten.KeyTab, ebiten.KeyEnter)
	check.ErrorIf(t, !h.roll(0).Held, "not held")
	h.isOn("hold", h.roll(0).ID)
	h.keys(ebiten.KeyEnter, ebiten.KeyArrowRight, ebiten.KeyEnter)
	check.ErrorIf(t, h.roll(0).Held || !h.roll(1).Held, "the wrong die: %+v", h.view.Combat.Rolls)
}

// A drag starts with the pointer. Changing keyboard focus halfway through
// must leave the same card and roll for the mouse release.
func TestDragAcrossKeyboardFocus(t *testing.T) {
	h := holdingHands(t)
	guard, die := h.view.Combat.Hand[1].ID, h.roll(2).ID
	h.receive(input{x: h.cardX(guard), y: 910, pressed: true})
	h.handle()
	h.Draw(h.screen)
	x, y := h.find("die", die)
	h.receive(input{x: x, y: y})
	h.Draw(h.screen)
	want, ok := h.considered()
	check.FatalIf(t, !ok || want.Source != guard || want.Roll != die, "wrong initial preview %+v", want)
	h.receive(input{x: x, y: y, keys: []ebiten.Key{ebiten.KeyTab}})
	h.handle()
	h.Draw(h.screen)
	h.isOn("hold", h.roll(0).ID)
	after, ok := h.considered()
	check.ErrorIf(t, !ok || after != want, "Tab changed the preview to %+v, want %+v", after, want)
	h.receive(input{x: x, y: y, released: true})
	h.handle()
	got := h.run.Recording().Commands
	check.ErrorIf(t, len(got) != 1 || got[0] != want, "release played %v, want %v", got, want)
}

// Releasing an empty drag over Guard must leave the card unplayed.
// The stationary pointer can then preview it as an ordinary hover.
func TestHoverAfterEmptyDrag(t *testing.T) {
	h := holdingHands(t)
	guard := h.view.Combat.Hand[1].ID
	x, y := h.cardX(guard), 910.
	step := func(in input) {
		t.Helper()
		check.NoError(t, h.tick(in))
		h.Draw(h.screen)
	}
	step(input{x: 4, y: 410, pressed: true})
	check.FatalIf(t, h.held.kind != "" || !h.down, "expected an empty press")
	step(input{x: x, y: y})
	step(input{x: x, y: y, released: true})
	check.FatalIf(t, h.holding() || h.under().id != guard || h.run.MoveCount() != 0, "unexpected release over %v", h.under())
	first, valid := h.considered()
	before := h.projection().after
	step(input{x: x, y: y})
	next, ok := h.considered()
	after := h.projection().after
	check.ErrorIf(t, !valid || !ok || first != next || next.Source != guard, "Guard preview changed from %+v to %+v", first, next)
	check.ErrorIf(t, before.Incoming != 0 || before.Incoming != after.Incoming, "damage on release %d, next frame %d", before.Incoming, after.Incoming)
}

// Holding another die leaves a card that you've half paid for. The die you hold
// leaves your selection, so that the next click can't spend it.
func TestHoldKeepsYourPlace(t *testing.T) {
	h := holdingHands(t)
	card := h.view.Combat.Hand[0].ID
	h.press("die", h.roll(3).ID)
	h.press("hold", h.roll(0).ID)
	check.ErrorIf(t, h.aim.loose != h.roll(3).ID, "you lost the die you picked: %+v", h.aim)
	h.press("die", h.roll(1).ID)
	h.press("hold", h.roll(1).ID)
	check.ErrorIf(t, h.aim.loose != 0, "the die is both picked and held")

	h.aim = selection{card: card, seats: [3]engine.ID{h.roll(2).ID}}
	h.Draw(h.screen)
	h.press("hold", h.roll(0).ID)
	check.ErrorIf(t, h.aim.card != card || h.aim.seats[0] != h.roll(2).ID, "%+v", h.aim)
	h.aim = selection{card: card, seats: [3]engine.ID{h.roll(0).ID}}
	h.Draw(h.screen)
	for _, z := range h.zones {
		check.ErrorIf(t, z.kind == "hold" && z.id == h.roll(0).ID, "there’s a tab under an empty place")
	}
}

// What you hold stays on the screen while a card plays, and while nobody knows
// if there's a next turn.
func TestHeldDiceDoNotBlink(t *testing.T) {
	h := holdingHands(t)
	h.press("hold", h.roll(0).ID)
	check.ErrorIf(t, len(h.keptDice()) != 1, "%+v", h.keptDice())
	cards := h.view.Combat.Hand
	h.moved(t, h.playing(cards[0].ID, h.roll(3).ID))
	for h.until != 0 {
		check.ErrorIf(t, len(h.keptDice()) != 1 || h.nextValue(h.roll(0).ID) != 6, "gone during %s", h.current.Kind)
		h.now = h.until
		h.advance()
	}

	h.view.HP = 1
	h.preview = func(engine.Command) (engine.Forecast, error) { return engine.Forecast{Lethal: true}, nil }
	h.forecasts = map[engine.Command]engine.Forecast{}
	h.Draw(h.screen)
	check.ErrorIf(t, h.nextValue(h.roll(0).ID) != 0 || h.keptDice() != nil, "a turn that kills you shows %+v", h.keptDice())
}

func (h playerHands) playing(card, roll engine.ID) engine.Command {
	h.t.Helper()
	for _, c := range h.choices {
		if c.Source == card && c.Pays(roll) {
			return c
		}
	}
	h.t.Fatal("that die can’t pay for that card")
	return engine.Command{}
}

// A slip off the tab mustn't spend the ability, however many dice there are.
func TestHoldTabsKeepTheirDistance(t *testing.T) {
	a := holdingGame(t)
	one := a.view.Combat.Rolls[0]
	a.view.Combat.Rolls = nil
	for n := engine.ID(1); n <= 9; n++ {
		one.ID = 1000 + n
		a.view.Combat.Rolls = append(a.view.Combat.Rolls, one)
		a.tabsKeepTheirDistance(t, 1280, 720)
		a.tabsKeepTheirDistance(t, 1024, 768)
	}
}

func (a *app) tabsKeepTheirDistance(t *testing.T, w, h int) {
	t.Helper()
	a.Draw(ebiten.NewImage(a.resolution(w, h, 1)))
	n := len(a.view.Combat.Rolls)
	for _, z := range a.zones {
		check.ErrorIf(t, z.kind == "hold" && z.y+z.h > a.abilityY()-29-8, "%d dice: a tab ends at %g", n, z.y+z.h)
		check.ErrorIf(t, z.kind == "die" && z.y+z.h > a.diceY()+tabTop, "%d dice: a die covers its tab", n)
	}
}

// Pointing at a tab explains its die too, so the keyboard can read it.
func TestHoldTabExplainsTheDie(t *testing.T) {
	h := holdingHands(t)
	h.keys(ebiten.KeyTab)
	check.ErrorIf(t, h.pointedDie().ID != h.roll(0).Die, "%+v", h.pointedDie())
	h.pointAt("hold", h.roll(1).ID)
	check.ErrorIf(t, h.pointedDie().ID != h.roll(1).Die, "%+v", h.pointedDie())
}

// You can't borrow a die that you hold. It's still there, to read why.
func TestHeldDieInTheBorrowWindow(t *testing.T) {
	h := holdingHands(t)
	h.press("hold", h.roll(0).ID)
	h.press("loan", 0)
	held, before := h.roll(0).Die, len(h.view.Combat.Rolls)
	h.press("inspectDie", held)
	check.ErrorIf(t, h.panel != "loan" || len(h.view.Combat.Rolls) != before, "a click did something")
	d, _ := h.focusedDie()
	check.ErrorIf(t, d.ID != held || h.dieStatus(d) != "Held", "%+v, %q", d, h.dieStatus(d))
	h.press("borrow", h.roll(1).Die)
	check.ErrorIf(t, len(h.view.Combat.Rolls) != before+1, "no die borrowed")
}

// While a move plays, the forecast is from before it. A die that you've just spent,
// or held in the last fight, isn't there next turn.
func TestHeaderLeavesOutDiceYouLost(t *testing.T) {
	h := holdingHands(t)
	h.press("hold", h.roll(0).ID)
	kept := h.keptDice()
	h.moved(t, h.playing(h.view.Combat.Hand[0].ID, h.roll(0).ID))
	for h.until != 0 {
		check.ErrorIf(t, h.keptDice() != nil, "the die is still there during %s", h.current.Kind)
		h.now = h.until
		h.advance()
	}
	h.until, h.next = h.now+1, engine.Forecast{}
	copy(h.next.Next[:], kept)
	check.ErrorIf(t, h.keptDice() != nil, "a die from somewhere else counts: %+v", h.keptDice())
}

// A number that something hidden could change has a question mark.
func TestUnsureNextValue(t *testing.T) {
	h := holdingHands(t)
	h.press("hold", h.roll(0).ID)
	id := h.roll(0).ID
	check.ErrorIf(t, h.nextText(id) != "6", "%q", h.nextText(id))
	sure := h.ahead()
	for _, c := range []struct {
		open, uncertain bool
		text, hint      string
	}{
		{true, false, "6?", "You keep this die. Next turn it shows 6, unless hidden cards, dice or moves change it."},
		{false, true, "", "You keep this die for your next turn."},
	} {
		h.until, h.next = h.now+1, sure
		h.next.Open, h.next.Uncertain = c.open, c.uncertain
		check.ErrorIf(t, h.nextText(id) != c.text || h.holdHint(id) != c.hint, "%q, %q", h.nextText(id), h.holdHint(id))
	}
}

// A tab would give away the roll while the dice are in the air.
func TestNoTabsInTheAir(t *testing.T) {
	h := holdingHands(t)
	h.current.Kind, h.since, h.until = "turn", h.now, h.now+1000
	h.Draw(h.screen)
	for _, z := range h.zones {
		check.ErrorIf(t, z.kind == "hold", "a tab at %g", z.x)
	}
}

// The window opens under the pointer, so half of a double-click is on a die.
func TestDoubleClickBorrowsNothing(t *testing.T) {
	h := holdingHands(t)
	h.now += 1000
	x, y := h.find("loan", 0)
	h.clickAt(x, y)
	h.zones = []zone{{kind: "borrow", id: h.roll(0).Die, x: x - 50, y: y - 50, w: 100, h: 100}}
	before := len(h.view.Combat.Rolls)
	h.receive(input{x: x, y: y, pressed: true})
	h.handle()
	h.receive(input{x: x, y: y, released: true})
	h.handle()
	check.ErrorIf(t, h.panel != "loan" || len(h.view.Combat.Rolls) != before, "%q with %d dice", h.panel, len(h.view.Combat.Rolls))
}
