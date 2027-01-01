package main

import (
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/cmd/game/internal/binding"
	"knifedrop/engine"
)

// A panel is local navigation. An offer or a reward, by contrast, is a
// saved decision. Closing a panel cannot dismiss a paid choice.
type controls struct {
	browse
	parent     browse // preserve underlying focus when a modal opens
	panel      string
	aimAbility bool
	tools      toolSelection
	marked     [engine.MaxHand]engine.ID
	peek       peekPanel
	motion     *stackMotion
	movingFace *ebiten.Image
	carry      bagHand
}

func (a *app) clear() {
	if a.movingFace != nil {
		a.movingFace.Deallocate()
	}
	a.controls = controls{}
	a.held = zone{}
	a.arrival = dieApproach{}
	a.aim = selection{}
	a.fan = handFan{}
	a.zones = nil
}

// Cancel steps back once. It reports whether there was nothing to step back
// from, since only then can a key open the menu.
func (a *app) cancel() bool {
	switch {
	case a.carry.id != 0:
		a.carry = bagHand{}
		return false
	case a.inspect.kind != "":
		a.backToList()
		return false
	case a.panel != "":
		a.dismiss()
		return false
	}
	a.nav = zone{} // focus alone is not a pending action to cancel
	idle := a.aim == (selection{}) && a.controls == (controls{})
	a.clear()
	return idle
}

func (a *screens) runEnded() bool {
	return a.view.Decision == engine.Victory || a.view.Decision == engine.Defeat
}

// Where decides what the keys mean now.
func (a *screens) where() binding.Place {
	switch {
	case a.panel == "gear" && a.carry.id != 0:
		return pick(a.carry.keys, binding.Moving, binding.Dragging)
	case a.panel != "" || a.view.Decision == "" || a.runEnded():
		return binding.Menu
	case a.view.Combat != nil:
		return binding.Fight
	}
	return binding.Table
}

// Wanted is the first thing asked for in this frame. Backing out wins, so
// two keys at once can never choose something the player meant to leave.
func (a *screens) wanted(p binding.Place) binding.Action {
	for _, act := range []binding.Action{binding.Back, binding.Cancel} {
		if a.asked(p, act) {
			return act
		}
	}
	for _, k := range a.in.keys {
		if act := a.binds.At(p, k); act != "" {
			return act
		}
	}
	return ""
}

// Asked looks for any of these actions among the keys in this frame.
func (a *screens) asked(p binding.Place, any ...binding.Action) bool {
	return slices.ContainsFunc(a.in.keys, func(k ebiten.Key) bool { return slices.Contains(any, a.binds.At(p, k)) })
}

func (a *app) do(act binding.Action) {
	switch {
	case act == binding.Back:
		if a.cancel() {
			a.panel = "menu"
		}
	case act == binding.Cancel:
		a.cancel()
	case !a.bagDo(act) && !a.dialogueDo(act):
		a.shortcut(act)
	}
}

// A shortcut does the same as a click somewhere on the screen.
func (a *app) shortcut(act binding.Action) {
	switch act {
	case binding.Confirm:
		if a.run == nil && a.panel == "" {
			a.wake()
		}
	case binding.Room1, binding.Room2, binding.Room3:
		a.enterStack(slices.Index(rooms, act))
	case binding.Inventory:
		a.openPanel("gear")
	case binding.Deck:
		if a.run != nil {
			a.openPanel("deck")
		}
	case binding.EndTurn:
		a.act("end", 0)
	case binding.Peek, binding.Swap:
		a.selectTool(string(act))
	}
}

var rooms = []binding.Action{binding.Room1, binding.Room2, binding.Room3}

func (a *app) enterStack(i int) {
	if a.view.Decision == engine.Table {
		a.useRoom(a.view.Stacks[i].ID)
	}
}

// Discard old targets immediately for both keyboard and pointer entry.
// Multiple input updates can arrive before the panel's first drawing.
func (a *app) openPanel(kind string) {
	parent := a.browse
	a.clear()
	a.parent = parent
	a.panel = kind
}

// Leaving a local panel never dismisses a pending game decision.
func (a *app) dismiss() {
	parent := a.parent
	a.clear()
	a.browse = parent
}

func (a *app) wake() {
	if a.slot.saved != nil {
		a.resume()
		return
	}
	a.newRun()
}

func (a *app) click(z zone) {
	if a.browseClick(z) {
		return
	}
	if a.studio != nil {
		a.studio.describe(z)
		return
	}
	a.gameClick(z)
}

// Only a live game dispatches engine commands.
func (a *app) gameClick(z zone) {
	switch z.kind {
	case "inspectOffer", "disabled":
		return // the portrait is read-only
	case "audio":
		a.muted = !a.muted
	case "origin":
		a.origin = (a.origin + 1) % len(a.starts())
	case "new":
		a.newRun()
	case "continue":
		a.resume()
	case "title":
		a.back()
	case "turn":
		a.turnHeld(1)
	case "close":
		a.dismiss()
	case "menu", "deck", "forgetting", "redraw", "gear", "loan":
		a.openPanel(z.kind)
	case "item", "useItem":
		a.chooseItem(z)
	case "below":
		a.showBelow(z.id)
	case "enter":
		a.useRoom(z.id)
	case "card", "die", "foe", "ability", "mark", "mulligan":
		a.selectCombat(z)
	case "", "hero", "used":
		a.dismiss()
	default:
		if cmd, ok := a.commandFor(z); ok {
			a.commit(cmd)
		}
	}
}

func (a *app) selectCombat(z zone) {
	switch z.kind {
	case "die":
		a.selectRoll(z.id)
	case "ability":
		a.useAbility()
	case "card":
		a.selectCard(z.id)
	case "foe":
		a.try(z.id)
	case "mark":
		a.mark(z.id)
	case "mulligan":
		a.mulligan()
	}
}

func (a *app) useAbility() {
	id := a.aim.loose
	if id == 0 {
		a.aim = selection{}
		a.aimAbility = !a.aimAbility
		return
	}
	for _, c := range a.choices {
		if c.Action == "ability" && c.Roll == id {
			a.commit(c)
			return
		}
	}
}

// Dice selected first remain manual, even on a card that normally picks
// for itself. A paid enchantment waits for its separate recipient.
func (a *app) selectRoll(id engine.ID) {
	switch {
	case a.aimAbility:
		a.aim = selection{loose: id}
		a.useAbility()
	case a.aim.card == 0:
		a.aim = selection{loose: pick(a.aim.loose == id, engine.ID(0), id)}
	case a.enchanting():
		a.aim.modify = id
		a.try(0)
	default:
		a.pay(a.aim.card, id)
	}
}

// A click on a seated die takes it back. Clicking the body instead fills
// the remaining ordinary sockets without changing a manual payment.
func (a *app) selectCard(id engine.ID) {
	a.aimAbility = false
	slot := a.socketAt(id)
	switch {
	case a.aim.card == id && slot >= 0 && a.aim.seats[slot] != 0:
		a.aim.seats[slot] = 0
		a.aim.modify = 0
	case a.aim.loose != 0:
		a.pay(id, a.aim.loose)
	default:
		a.aim = a.quick(id)
		a.try(0)
	}
}

func (a *app) mark(id engine.ID) {
	for i, c := range a.view.Combat.Hand {
		if c.ID == id {
			a.marked[i] = pick(a.marked[i] == id, engine.ID(0), id)
		}
	}
}

func (a *app) mulligan() {
	chosen := a.marked
	if chosen == [engine.MaxHand]engine.ID{} {
		for i, c := range a.view.Combat.Hand {
			chosen[i] = c.ID
		}
	}
	for _, c := range a.choices {
		if c.Action == "redraw" && c.Redraw == chosen {
			a.commit(c)
			return
		}
	}
}

// Navigation is shared with the profile-free preview. It cannot commit.
func (a *app) browseClick(z zone) bool {
	switch z.kind {
	case "":
		if a.inspect.kind == "" {
			return false
		}
		a.backToList()
	case "page":
		a.page = int(z.id)
		a.moveFocus(zone{})
	case "improve", "forge":
		a.compare(z)
	case "back":
		a.backToList()
	default:
		return false
	}
	return true
}

func (a *app) back() {
	a.clear()
	a.run = nil
	a.view = engine.View{}
	a.choices = nil
	a.people = nil
	a.since = a.now
}

func (a *app) resume() {
	a.clear()
	a.run = a.slot.saved
	a.refresh()
	if a.view.Combat != nil {
		a.actors()
	}
}

// Skip discards only transient presentation. Simulation and saving have
// already completed. Recreate poses from the committed frame if needed.
func (a *app) skip() {
	a.clear()
	a.leaveSounds()
	a.steps = nil
	a.advance()
	if a.view.Combat != nil {
		a.actors()
	}
}
