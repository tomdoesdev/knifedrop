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
