package main

import "knifedrop/engine"

// Combat input sees the same decision as the player. It can propose a new
// selection and choose an offered command, but cannot change the screen or run.
type combatInput struct {
	fight   *engine.Combat
	choices []engine.Command
	aim     selection
}

func (a *screens) combat() combatInput {
	return combatInput{fight: a.view.Combat, choices: a.choices, aim: a.aim}
}

// An incomplete payment only changes the selection. An invalid drop leaves
// the previous selection in place and gives feedback on release.
type proposal struct {
	next    selection
	command engine.Command
	invalid bool
}

// A press owns both endpoints through release, even if Tab moves
// keyboard focus. Starting on empty space must stay an empty origin.
func (a *screens) pointerPress() bool {
	return a.down || a.held.kind != "" || a.in.released
}

// Preview and release read the same pair. At rest the proposal is a
// click on whichever control the player is pointing at or has focused.
func (a *screens) gesture() (zone, zone) {
	if a.pointerPress() {
		return a.held, a.under()
	}
	z := a.focused()
	return z, z
}

func (a *screens) considered() (engine.Command, bool) {
	c := a.interaction(a.gesture()).command
	return c, c.Action != ""
}

// Only the pointer can select a particular socket. Keep layout out of the
// decision so keyboard activation and a click on the card body agree.
func (a *screens) interaction(from, to zone) proposal {
	slot := -1
	if to.kind == "card" && (a.nav.kind == "" || a.pointerPress()) {
		slot = a.socketAt(to.id)
	}
	return a.combat().resolve(from, to, slot)
}

// Only activation reaches this point. A hover cannot spend or reserve dice.
func (a *app) applyCombat(p proposal) {
	a.aim = p.next
	if p.invalid {
		a.hear("bad_card")
	}
	if p.command.Action != "" {
		a.commit(p.command)
	}
}

// A dragged pair takes priority over an earlier selection. Only a click
// on a die can complete a pending request to cover it.
func (a combatInput) resolve(from, to zone, slot int) proposal {
	switch {
	case from.same(to):
		return a.click(to, slot)
	case from.kind == "die" && to.kind == "ability":
		return a.ability(from.id)
	case from.kind == "card" && to.kind == "foe":
		return a.play(a.quick(from.id), to.id)
	case from.kind == "die" && to.kind == "card":
		return a.pay(to.id, from.id, slot)
	case from.kind == "card" && to.kind == "die":
		return a.pay(from.id, to.id, -1)
	}
	return proposal{next: a.aim}
}

// A click can either start a selection or complete the previous one.
func (a combatInput) click(z zone, slot int) proposal {
	switch z.kind {
	case "card":
		return a.card(z.id, slot)
	case "die":
		return a.die(z.id)
	case "ability":
		return a.ability(a.aim.loose)
	case "foe":
		return a.play(a.aim, z.id)
	}
	return proposal{next: a.aim}
}

// Clicking a seated die takes it back. Clicking the body fills the
// remaining sockets unless the player picked a die to place by hand.
func (a combatInput) card(id engine.ID, slot int) proposal {
	s := a.aim
	switch {
	case s.card == id && slot >= 0 && s.seats[slot] != 0:
		s.seats[slot], s.modify = 0, 0
		return proposal{next: s}
	case s.loose != 0:
		return a.pay(id, s.loose, slot)
	}
	return a.play(a.quick(id), 0)
}

// A die chosen first stays loose until its destination is known.
func (a combatInput) die(id engine.ID) proposal {
	s := a.aim
	switch {
	case s.ability:
		return a.ability(id)
	case s.card == 0:
		return proposal{next: selection{loose: pick(s.loose == id, engine.ID(0), id)}}
	case a.covering():
		s.modify = id
		return a.play(s, 0)
	}
	return a.pay(s.card, id, -1)
}

// Asking for the ability first toggles its selection mode.
func (a combatInput) ability(id engine.ID) proposal {
	if id == 0 {
		return proposal{next: selection{ability: !a.aim.ability}}
	}
	// A roll that cannot use the ability leaves the player free to try another.
	c, ok := a.about(id, "ability")
	if !ok {
		return proposal{next: a.aim}
	}
	return proposal{next: selection{loose: id}, command: c}
}

// A manual payment must fit the chosen socket and a legal command.
func (a combatInput) pay(card, roll engine.ID, slot int) proposal {
	next, ok := a.place(card, roll, slot)
	if !ok {
		return proposal{next: a.aim, invalid: true}
	}
	return a.play(next, 0)
}

// Partial selections survive until all required dice and targets are known.
func (a combatInput) play(s selection, target engine.ID) proposal {
	c, _ := a.payment(s, target)
	return proposal{next: s, command: c}
}
