package main

import (
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/engine"
)

// A panel is local navigation. An offer or a reward, by contrast, is a
// saved decision. Closing a panel cannot dismiss a paid choice.
type controls struct {
	page        int
	panel, tool string
	focus       engine.ID
	marked      [5]engine.ID
	peek        peekPanel
	motion      *stackMotion
	movingFace  *ebiten.Image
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

func (a *app) cancel() {
	idle := a.aim == (selection{}) && a.controls == (controls{})
	a.clear()
	if idle && !a.in.cancel {
		a.panel = "menu"
	}
}

func (a *app) key(k ebiten.Key) {
	if a.panel != "" || a.view.Decision == engine.Victory || a.view.Decision == engine.Defeat {
		return
	}
	switch {
	case k == ebiten.KeyEnter && a.run == nil:
		a.wake()
	case k >= ebiten.Key1 && k <= ebiten.Key3 && a.view.Decision == engine.Table:
		a.useRoom(a.view.Stacks[int(k-ebiten.Key1)].ID)
	case k == ebiten.KeyE && a.view.Decision == engine.Table:
		a.panel = "gear"
	case k == ebiten.KeyE:
		a.act("end", 0)
	case k == ebiten.KeyL:
		a.selectTool("peek")
	case k == ebiten.KeyH:
		a.selectTool("swap")
	case k == ebiten.KeyD && a.run != nil:
		a.panel = "deck"
	}
}

func (a *app) wake() {
	if a.slot.saved != nil {
		a.resume()
		return
	}
	a.newRun()
}

func (a *app) selectTool(kind string) {
	if slices.ContainsFunc(a.choices, func(c engine.Command) bool { return c.Action == kind }) {
		a.tool = pick(a.tool == kind, "", kind)
	}
}

func (a *app) useRoom(id engine.ID) {
	if a.tool != "" {
		a.act(a.tool, id)
		return
	}
	a.act("enter", id)
}

func (a *app) click(z zone) {
	switch z.kind {
	case "audio":
		a.muted = !a.muted
	case "forge":
		a.forge(z.id)
	case "origin":
		a.origin = (a.origin + 1) % len(a.starts())
	case "new":
		a.newRun()
	case "continue":
		a.resume()
	case "title":
		a.back()
	case "close":
		a.clear()
	case "menu", "deck", "forgetting", "redraw", "gear", "loan":
		a.clear()
		a.panel = z.kind
	case "peek", "swap":
		a.selectTool(z.kind)
	case "below":
		a.showBelow(z.id)
	case "enter":
		a.useRoom(z.id)
	case "card", "die", "foe", "ability", "mark", "mulligan":
		a.selectCombat(z)
	case "page":
		a.page = int(z.id)
	case "improve":
		a.focus = z.id
	case "branch":
		a.upgrade(int(z.id))
	case "":
		a.clear()
	default:
		a.act(z.kind, z.id)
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
		a.tool = pick(a.tool == "ability", "", "ability")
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
	case a.tool == "ability":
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
	a.tool = ""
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
	if chosen == [5]engine.ID{} {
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

func (a *app) upgrade(n int) {
	for _, c := range a.choices {
		if c.Action == "upgrade" && c.Source == a.focus && c.Branch == n {
			a.commit(c)
			return
		}
	}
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
