package main

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/cmd/game/internal/binding"
	"knifedrop/engine"
	"knifedrop/internal/check"
)

// Draw each screen for real. Every button on it has to be one you can get to
// with the keyboard, whether or not its layout comes from Lua.
func TestKeyboardReachesEveryButton(t *testing.T) {
	for name, open := range map[string]func(*app){
		"title":       func(a *app) { a.back() },
		"title menu":  func(a *app) { a.back(); a.openPanel("menu") },
		"menu":        func(a *app) { a.openPanel("menu") },
		"redraw":      func(a *app) { a.openPanel("redraw") },
		"borrow":      func(a *app) { a.openPanel("loan") },
		"deck":        func(a *app) { a.openPanel("deck") },
		"dice":        func(a *app) { a.openPanel("dice") },
		"defeat":      func(a *app) { a.view.Decision, a.view.LastEnemy = engine.Defeat, "archer"; a.run = nil },
		"the way out": func(a *app) { a.view.Decision = engine.Victory; a.run = nil },
	} {
		t.Run(name, func(t *testing.T) {
			a := busy(t, `damage=12, bonus=5`, `damage=11, bonus=5`)
			open(a)
			screen := ebiten.NewImage(a.resolution(1280, 720, 1))
			a.Draw(screen)
			check.ErrorIf(t, len(a.zones) == 0, "no controls")
			reached := map[zone]bool{}
			for range a.zones {
				a.do(binding.Next)
				a.Draw(screen)
				reached[zone{kind: a.nav.kind, id: a.nav.id}] = true
			}
			for _, z := range a.zones {
				check.ErrorIf(t, !reached[zone{kind: z.kind, id: z.id}], "the keyboard can't reach %s %d", z.kind, z.id)
			}
		})
	}
}

// Enter still starts a run when nothing on the title screen is chosen.
func TestConfirmOnTitle(t *testing.T) {
	a := sandboxGame(t)
	screen := ebiten.NewImage(a.resolution(1280, 720, 1))
	a.Draw(screen)
	a.do(binding.Confirm)
	check.ErrorIf(t, a.run == nil, "the key did nothing")

	a = sandboxGame(t)
	a.Draw(screen)
	a.do(binding.Next)
	a.do(binding.Confirm)
	check.ErrorIf(t, a.run != nil || a.origin != 1, "chose the run and not the button")
}

// Someone new fades in. Everyone else carries on as they were.
func TestSummonLeavesOthersAlone(t *testing.T) {
	a := busy(t, `hp=15, moves={"cut","cleave"}`, `hp=99, moves={"call"}`, `moves = {`, `moves = {call={name="Call",turns=1,summon="bow"},`)
	before := map[engine.ID]*actor{}
	for id, person := range a.people {
		before[id] = person
	}
	end, _ := a.action("end", 0)
	a.commit(end)
	for a.until != 0 && a.current.Kind != "summon" {
		a.now = a.until
		a.advance()
	}
	check.ErrorIf(t, len(a.people) != len(before)+1, "%d people", len(a.people))
	for id, person := range before {
		check.ErrorIf(t, a.people[id] != person, "%d started again", id)
	}
}
