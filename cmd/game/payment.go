package main

import (
	"slices"

	"knifedrop/engine"
)

// A loose roll is selected in the tray. Seated rolls are reservations on
// one card. Neither spends anything until a complete command is committed.
type selection struct {
	ability             bool // selecting a roll for the class ability
	card, loose, modify engine.ID
	seats               [3]engine.ID
}

func (s selection) holds(id engine.ID) bool {
	return id != 0 && slices.Contains(s.seats[:], id)
}

// Without takes one die out of it, and leaves the rest.
func (s selection) without(roll engine.ID) selection {
	for _, at := range []*engine.ID{&s.loose, &s.modify, &s.seats[0], &s.seats[1], &s.seats[2]} {
		if *at == roll {
			*at = 0
		}
	}
	return s
}

// Engine commands list dice in tray order. Compare identities as a set so
// either placement order works and two equal numbers stay distinguishable.
func (s selection) partOf(c engine.Command) bool {
	if !matches(c, s.card, 0) {
		return false
	}
	for _, id := range s.seats {
		if id != 0 && !c.Pays(id) {
			return false
		}
	}
	return true
}

func (s selection) paid(c engine.Command) bool {
	if !s.partOf(c) {
		return false
	}
	for _, id := range c.Payment() {
		if id != 0 && !s.holds(id) {
			return false
		}
	}
	return true
}

func (a combatInput) cardInHand(id engine.ID) engine.Card {
	for _, c := range a.fight.Hand {
		if c.ID == id {
			return c
		}
	}
	return engine.Card{}
}

func (a combatInput) rollByID(id engine.ID) engine.Roll {
	for _, d := range a.fight.Rolls {
		if d.ID == id {
			return d
		}
	}
	return engine.Roll{}
}

// Preserve every manual pick, including an expensive or marked one.
// Even the last contribution to a charge card must be chosen by hand.
func (a combatInput) quick(id engine.ID) selection {
	s := a.aim
	if s.loose != 0 {
		// Dragging a card straight to a target must respect a tray pick.
		placed, ok := a.place(id, s.loose, -1)
		if !ok {
			return s
		}
		s = placed
	} else if s.card != id {
		s = selection{card: id}
	}
	best := a.cheapest(s)
	if best.Source == 0 {
		return selection{}
	}
	slots := engine.Sockets(a.cardInHand(id))
	if len(slots) == 1 && slots[0].Charge {
		return s
	}
	return a.fill(s, slots, best)
}

// Cheapest only looks at payments that keep the dice already chosen.
func (a combatInput) cheapest(s selection) engine.Command {
	left := slices.DeleteFunc(slices.Clone(a.choices), func(c engine.Command) bool { return !s.partOf(c) })
	return engine.Cheapest(a.fight.Rolls, left)
}

// The order in which a player drops dice is independent of their order
// in a recorded command. Preserve positions that already make sense.
func (a combatInput) fill(s selection, slots []engine.Socket, c engine.Command) selection {
	next := s
	for _, id := range c.Payment() {
		if id != 0 && !next.holds(id) {
			next.seats[slices.Index(next.seats[:], 0)] = id
		}
	}
	placed, ok := a.arrange(next, slots, -1)
	if !ok {
		return s
	}
	return placed
}

// Try the existing layout first. At most three sockets need arranging.
// A five placed first on "any and 5" can shift right to allow a two.
var layouts = [...][3]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {2, 1, 0}, {1, 2, 0}, {2, 0, 1}}

func (a combatInput) arrange(s selection, slots []engine.Socket, locked int) (selection, bool) {
	for _, order := range layouts {
		if locked >= 0 && order[locked] != locked {
			continue
		}
		candidate := s
		candidate.seats = [3]engine.ID{s.seats[order[0]], s.seats[order[1]], s.seats[order[2]]}
		if a.fits(slots, candidate.seats) {
			return candidate, true
		}
	}
	return s, false
}

func (a combatInput) fits(slots []engine.Socket, ids [3]engine.ID) bool {
	var dice [3]engine.Roll
	for i, id := range ids {
		if id != 0 {
			dice[i] = a.rollByID(id)
		}
	}
	return engine.Seated(slots, dice)
}

// Dropping onto a filled socket replaces only that roll. A drop on
// the illustration adds a roll to the next available socket.
func (a combatInput) place(card, roll engine.ID, slot int) (selection, bool) {
	s := a.aim
	if s.card != card {
		s = selection{card: card}
	}
	if s.holds(roll) {
		return s, false
	}
	slots := engine.Sockets(a.cardInHand(card))
	if next, ok := a.seat(s, slots, roll, slot); ok {
		return next, true
	}
	if next, ok := a.seat(selection{card: card}, slots, roll, slot); ok && repairs(slots, slot) {
		return next, true
	}
	return s, false
}

// One die can't change the number of a pair, so it starts a new one. It has
// to be clear that the die is for the pair, and not for another socket.
func repairs(slots []engine.Socket, slot int) bool {
	other := func(x engine.Socket) bool { return !x.Same }
	return slot >= 0 && slot < len(slots) && slots[slot].Same || !slices.ContainsFunc(slots, other)
}

func (a combatInput) seat(s selection, slots []engine.Socket, roll engine.ID, slot int) (selection, bool) {
	at := slot
	if at < 0 {
		at = slices.Index(s.seats[:], 0)
	}
	if len(slots) == 1 {
		at = 0
	}
	if at < 0 || at >= len(s.seats) {
		return s, false
	}
	s.seats[at], s.modify = roll, 0
	if !slices.ContainsFunc(a.choices, s.partOf) {
		return s, false
	}
	return a.arrange(s, slots, slot)
}

func (a *screens) canAim() bool {
	return slices.ContainsFunc(a.choices, func(c engine.Command) bool {
		return c.Target != 0 && c.Modify == a.aim.modify && a.aim.paid(c)
	})
}

// The tray shows the same prompt that a click will act on.
func (a *screens) covering() bool { return a.combat().covering() }

// The die that a card covers is a separate unspent roll. Never infer it
// from a payment, or ask the player to choose from a list of combinations.
func (a combatInput) covering() bool {
	return a.aim.modify == 0 && slices.ContainsFunc(a.choices, func(c engine.Command) bool {
		return c.Modify != 0 && a.aim.paid(c)
	})
}

// Payment finds the command for these dice and this enemy. A card that attacks
// everyone asks for nobody, but you can still drop it on any of them.
func (a combatInput) payment(s selection, target engine.ID) (engine.Command, bool) {
	if a.cardInHand(s.card).Everyone {
		target = 0
	}
	for _, c := range a.choices {
		if c.Target == target && c.Modify == s.modify && s.paid(c) {
			return c, true
		}
	}
	return engine.Command{}, false
}
