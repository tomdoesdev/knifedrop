package main

import (
	"reflect"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"knifedrop/cmd/game/internal/binding"
	"knifedrop/internal/check"
)

// Reading a description, arming and cancelling never reach the journal.
// The charge is spent on the exposed target, not on the Use click.
func TestInspectAndUseItem(t *testing.T) {
	a := sandboxGame(t)
	a.newRun()
	before := a.view
	first, second := before.Belt[0].ID, before.Belt[1].ID
	a.click(zone{kind: "item", id: first})
	check.ErrorIf(t, a.tools.id != first || a.tools.aiming, "inspection armed a tool")
	a.click(zone{kind: "useItem", id: first})
	check.ErrorIf(t, !a.tools.aiming, "Use did not arm the tool")
	a.click(zone{kind: "item", id: second})
	check.ErrorIf(t, a.tools.id != second || a.tools.aiming, "new selection retained previous target mode")
	a.click(zone{kind: "useItem", id: second})
	a.do(binding.Room1) // swap with the second tool, never the first
	after := a.run.View()
	check.ErrorIf(t, before.Stacks[0].ID != after.Below[0].ID || after.Number != before.Number+1, "wrong target")
	check.ErrorIf(t, after.Belt[0].Remaining != 1 || after.Belt[1].Remaining != 0, "charged the wrong slot")
}

// Leave one card on the first stack and keep a valid pair elsewhere.
// Clicking the lone card while aiming must not enter the room or spend.
func TestItemTargetAndCancel(t *testing.T) {
	a := sandboxGame(t)
	a.newRun()
	a.act("pass", a.view.Stacks[0].ID)
	a.in = input{keys: []ebiten.Key{ebiten.KeySpace}}
	a.handle()
	before := a.view
	id := before.Belt[0].ID
	a.click(zone{kind: "item", id: id})
	a.click(zone{kind: "useItem", id: id})
	a.useRoom(0)
	a.useRoom(before.Stacks[0].ID)
	check.ErrorIf(t, !a.tools.aiming, "invalid target changed selection")
	a.click(zone{kind: "useItem", id: id})
	check.ErrorIf(t, a.tools.aiming, "cancel did not stop targeting")
	a.cancel()
	check.ErrorIf(t, a.tools.id != 0 || !reflect.DeepEqual(before, a.run.View()), "spent without a valid target")
}
