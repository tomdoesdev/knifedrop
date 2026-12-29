package main

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/internal/check"
	"knifedrop/look"
	"knifedrop/player"
	"knifedrop/sim"
)

// It has a colour for each stack, and after the last it stays the same.
func TestWhatHoversHasAColourForEachStack(t *testing.T) {
	for stacks, want := range map[int]string{1: "#ffffff", 2: "#ffff00", 3: "#ff0000", 4: "#ff0000"} {
		o := ailment{Effect: look.Effect{Colours: []string{"#ffffff", "#ffff00", "#ff0000"}}, stacks: stacks}
		check.ErrorIf(t, o.hue() != hex(want), "%d: it's %v, want %s", stacks, o.hue(), want)
	}
	plain := ailment{stacks: 2}
	check.ErrorIf(t, plain.hue() != white, "it should keep its own colours")
}

// It arrives in the right colour, moves to the next one gradually, and keeps its last while it fades.
func TestWhatHoversChangesColourGradually(t *testing.T) {
	a := fighting(t, `"hand":[],"enemies":[{"id":"debug_ogre","at":"r1"}]`)
	a.w, a.h = wide, high
	you := a.people[sim.You]
	has := func(stacks int) { a.suffer(you, []player.Aura{{ID: "debug_hovers", Stacks: stacks}}) }
	has(1)
	check.FatalIf(t, len(you.ails) != 1 || you.ails[0].tint != hex("#ffffff"), "it shows %+v", you.ails)
	you.ail(1000)
	has(3)
	you.ail(40)
	now := you.ails[0].tint
	check.ErrorIf(t, now == hex("#ffffff") || now == hex("#ff0000"), "it should be on its way, and it's %v", now)
	you.ail(1000)
	check.ErrorIf(t, you.ails[0].tint != hex("#ff0000"), "it should have got there, and it's %v", you.ails[0].tint)
	a.Draw(ebiten.NewImage(wide, high))
	a.suffer(you, nil)
	you.ail(40)
	check.ErrorIf(t, len(you.ails) != 1 || you.ails[0].tint != hex("#ff0000"), "it should fade in its last colour: %+v", you.ails)
}

// Two in the same spot don't cover each other. When the first goes, the other takes its place gradually.
func TestWhatHoversMakesRoom(t *testing.T) {
	a := fighting(t, `"hand":[],"enemies":[{"id":"debug_ogre","at":"r1"}]`)
	you := a.people[sim.You]
	first, second := player.Aura{ID: "debug_hovers", Stacks: 1}, player.Aura{ID: "debug_hovers_too", Stacks: 1}
	a.suffer(you, []player.Aura{first, second})
	settle(you)
	check.FatalIf(t, len(you.ails) != 2 || you.ails[0].spot() == you.ails[1].spot(), "they're in the same place: %+v", you.ails)
	alone := you.ails[0].spot()
	a.suffer(you, []player.Aura{second})
	you.ail(1000) // the first fades
	you.ail(40)
	check.FatalIf(t, len(you.ails) != 1, "the first should have gone: %+v", you.ails)
	check.ErrorIf(t, you.ails[0].spot() == alone, "it should still be on its way")
	settle(you)
	check.ErrorIf(t, you.ails[0].spot() != alone, "it should be where the first was, and it's at %v", you.ails[0].spot())
}

// settle is long enough for everything to get where it's going.
func settle(who *actor) {
	who.ail(1000)
	who.ail(1000)
}

// sent has you lose something that hovers, as an enemy gets the same thing.
func sent(t *testing.T, still bool) (a *app, you, foe *actor) {
	t.Helper()
	a = fighting(t, `"hand":[],"enemies":[{"id":"debug_ogre","at":"r1"}]`)
	a.w, a.h, a.prefs.Still = wide, high, still
	a.next = &a.view
	num := a.view.Enemies[0].Num
	you, foe = a.people[sim.You], a.people[num]
	a.suffer(you, []player.Aura{{ID: "debug_hovers", Stacks: 1}})
	settle(you)
	a.catches(num, player.Aura{ID: "debug_crosses", Stacks: 1})
	check.FatalIf(t, len(foe.ails) != 1, "it shows %+v", foe.ails)
	return a, you, foe
}

// It leaves one person as it gets to the other, so it goes across, and there's never two of it.
func TestWhatHoversCrosses(t *testing.T) {
	a, you, foe := sent(t, false)
	check.FatalIf(t, len(foe.ails[0].crossings) == 0 || you.ails[0].is != 0, "it should have left you: %+v", you.ails)
	foe.ail(300)
	check.FatalIf(t, len(foe.ails[0].crossings) == 0 || foe.ails[0].is != 0, "it's there too soon: %+v", foe.ails)
	a.Draw(ebiten.NewImage(wide, high))
	foe.ail(300)
	at := foe.ails[0]
	check.ErrorIf(t, len(at.crossings) > 0 || at.is != at.goal || at.tint != hex("#0000ff"), "it should be there: %+v", at)
}

func TestLessMovementDoesNotCross(t *testing.T) {
	_, _, foe := sent(t, true)
	check.ErrorIf(t, len(foe.ails[0].crossings) > 0, "it should appear where it's going")
}

// If nobody's just lost it, such as when a card makes it stronger, it doesn't come from anywhere.
func TestWhatHoversOnlyCrossesIfItsSent(t *testing.T) {
	a := fighting(t, `"hand":[],"enemies":[{"id":"debug_ogre","at":"r1"}]`)
	a.next = &a.view
	you, foe := a.people[sim.You], a.view.Enemies[0].Num
	a.view.Auras = []player.Aura{{ID: "debug_hovers", Stacks: 1}}
	a.suffer(you, a.view.Auras)
	settle(you)
	a.catches(foe, player.Aura{ID: "debug_crosses", Stacks: 1})
	check.ErrorIf(t, len(a.people[foe].ails[0].crossings) > 0 || you.ails[0].is == 0, "you still have it, and it went")
}

// If they already have one, it stays where it is until the next one joins it.
func TestWhatHoversJoinsAnother(t *testing.T) {
	a, you, foe := sent(t, false)
	foe.ail(1000)
	a.suffer(you, []player.Aura{{ID: "debug_hovers", Stacks: 1}})
	settle(you)
	a.catches(a.view.Enemies[0].Num, player.Aura{ID: "debug_crosses", Stacks: 2})
	at := foe.ails[0]
	check.ErrorIf(t, len(foe.ails) != 1 || len(at.crossings) == 0 || at.is == 0, "the first should still be there, with one on its way: %+v", foe.ails)
}

// home is an enemy with something of yours that you're about to get back.
func home(t *testing.T, back player.Aura) (a *app, you, foe *actor) {
	t.Helper()
	a = fighting(t, `"hand":[],"enemies":[{"id":"debug_ogre","at":"r1"}]`)
	next := a.view
	next.Auras = []player.Aura{back}
	a.next = &next
	you, foe = a.people[sim.You], a.people[a.view.Enemies[0].Num]
	a.suffer(foe, []player.Aura{{ID: "debug_crosses", Stacks: 1}})
	settle(foe)
	return a, you, foe
}

// It waits where it is until you get it, however long that takes, and then it flies to you.
func TestWhatHoversWaitsToComeHome(t *testing.T) {
	back := player.Aura{ID: "debug_hovers", Stacks: 1}
	a, you, foe := home(t, back)
	a.loses(sim.Event{Who: a.view.Enemies[0].Num, Aura: "debug_crosses"})
	settle(foe)
	check.FatalIf(t, len(foe.ails) != 1 || foe.ails[0].is < .9, "it should still be there: %+v", foe.ails)
	a.catches(sim.You, back)
	check.ErrorIf(t, len(you.ails) != 1 || len(you.ails[0].crossings) != 1 || foe.ails[0].is != 0, "it should be on its way: %+v", you.ails)
}

// The dead don't keep it, and it's there even though they aren't.
func TestWhatHoversComesHomeFromTheDead(t *testing.T) {
	back := player.Aura{ID: "debug_rests", Stacks: 1}
	a, you, foe := home(t, back)
	a.next.Enemies = nil
	a.die(a.view.Enemies[0].Num)
	settle(foe)
	a.catches(sim.You, back)
	check.FatalIf(t, len(you.ails) != 1 || len(you.ails[0].crossings) != 1, "it should be on its way: %+v", you.ails)
	you.ail(500)
	settle(you)
	check.ErrorIf(t, you.ails[0].is > .6, "it should look faint until it's ready: %+v", you.ails)
}

// If you aren't getting it back, it fades.
func TestWhatHoversFadesIfItIsNotComingHome(t *testing.T) {
	a, _, foe := home(t, player.Aura{ID: "debug_hovers_too", Stacks: 1})
	a.loses(sim.Event{Who: a.view.Enemies[0].Num, Aura: "debug_crosses"})
	settle(foe)
	check.ErrorIf(t, len(foe.ails) != 0, "it should have gone: %+v", foe.ails)
}

// Something that's already beside you only changes how it looks.
func TestWhatHoversBecomesAnother(t *testing.T) {
	ready := player.Aura{ID: "debug_hovers", Stacks: 1}
	a, you, _ := home(t, ready)
	a.suffer(a.people[a.view.Enemies[0].Num], nil)
	a.people[a.view.Enemies[0].Num].ails = nil
	a.suffer(you, []player.Aura{{ID: "debug_rests", Stacks: 1}})
	settle(you)
	was := you.ails[0].spot()
	a.catches(sim.You, ready)
	now := you.ails[1]
	check.ErrorIf(t, len(now.crossings) > 0 || now.is == 0 || now.spot() != was || you.ails[0].is != 0, "it should have taken over: %+v", you.ails)
}
