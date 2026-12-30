package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"knifedrop/engine"
)

// A loose roll is selected in the tray. Seated rolls are reservations on
// one card. Neither spends anything until a complete command is committed.
type selection struct {
	card, loose, modify engine.ID
	seats               [3]engine.ID
}

func (s selection) holds(id engine.ID) bool {
	return id != 0 && slices.Contains(s.seats[:], id)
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

func (a *screens) cardInHand(id engine.ID) engine.Card {
	for _, c := range a.view.Combat.Hand {
		if c.ID == id {
			return c
		}
	}
	return engine.Card{}
}

func (a *screens) rollByID(id engine.ID) engine.Roll {
	for _, d := range a.view.Combat.Rolls {
		if d.ID == id {
			return d
		}
	}
	return engine.Roll{}
}

// Rank only payments already offered by the engine. Spend the lowest
// total first, then the fewest dice, then the fewest enchantments.
// Keep tray order as the final tie-break.
type price struct{ sum, count, marked int }

func (a *screens) price(c engine.Command) price {
	var p price
	for _, d := range a.view.Combat.Rolls {
		if c.Pays(d.ID) {
			p.sum += d.Value
			p.count++
			if d.MarkID != "" {
				p.marked++
			}
		}
	}
	return p
}
func (p price) less(q price) bool {
	return cmp.Or(cmp.Compare(p.sum, q.sum), cmp.Compare(p.count, q.count), cmp.Compare(p.marked, q.marked)) < 0
}

// Preserve every manual pick, including an expensive or enchanted one.
// Even the last contribution to a charge card must be chosen by hand.
func (a *screens) quick(id engine.ID) selection {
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
	card := a.cardInHand(id)
	if strings.HasPrefix(card.Cost, "charge:") {
		return s
	}
	return a.fill(s, card, best)
}

func (a *screens) cheapest(s selection) engine.Command {
	var best engine.Command
	var cost price
	for _, c := range a.choices {
		if !s.partOf(c) {
			continue
		}
		p := a.price(c)
		if best.Source == 0 || p.less(cost) {
			best, cost = c, p
		}
	}
	return best
}

// The order in which a player drops dice is independent of their order
// in a recorded command. Preserve positions that already make sense.
func (a *screens) fill(s selection, card engine.Card, c engine.Command) selection {
	next := s
	for _, id := range c.Payment() {
		if id != 0 && !next.holds(id) {
			next.seats[slices.Index(next.seats[:], 0)] = id
		}
	}
	placed, ok := a.arrange(next, card, -1)
	if !ok {
		return s
	}
	return placed
}

// Try the existing layout first. At most three sockets need arranging.
// A five placed first on "any and 5" can shift right to allow a two.
var layouts = [...][3]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {2, 1, 0}, {1, 2, 0}, {2, 0, 1}}

func (a *screens) arrange(s selection, card engine.Card, locked int) (selection, bool) {
	slots := engine.Sockets(card)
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

func (a *screens) fits(slots []engine.Socket, ids [3]engine.ID) bool {
	for i, id := range ids {
		if id != 0 && (i >= len(slots) || !slots[i].Fits(a.rollByID(id))) {
			return false
		}
	}
	return true
}

// Dropping onto a filled socket replaces only that roll. A drop on
// the illustration adds a roll to the next available socket.
func (a *screens) place(card, roll engine.ID, slot int) (selection, bool) {
	s := a.aim
	if s.card != card {
		s = selection{card: card}
	}
	if s.holds(roll) {
		return s, false
	}
	def := a.cardInHand(card)
	at := slot
	if at < 0 {
		at = slices.Index(s.seats[:], 0)
	}
	if len(engine.Sockets(def)) == 1 {
		at = 0
	}
	if at < 0 || at >= len(s.seats) {
		return s, false
	}
	s.seats[at], s.modify = roll, 0
	if !slices.ContainsFunc(a.choices, s.partOf) {
		return s, false
	}
	return a.arrange(s, def, slot)
}

func (a *screens) canAim() bool {
	return slices.ContainsFunc(a.choices, func(c engine.Command) bool {
		return c.Target != 0 && c.Modify == a.aim.modify && a.aim.paid(c)
	})
}

// An enchantment's recipient is a separate unspent roll. Never infer it
// from a payment, or ask the player to choose from a list of combinations.
func (a *screens) enchanting() bool {
	return a.aim.modify == 0 && slices.ContainsFunc(a.choices, func(c engine.Command) bool {
		return c.Modify != 0 && a.aim.paid(c)
	})
}

func (a *screens) proposed(target engine.ID) (engine.Command, bool) {
	return a.payment(a.aim, target)
}
func (a *screens) payment(s selection, target engine.ID) (engine.Command, bool) {
	for _, c := range a.choices {
		if c.Target == target && c.Modify == s.modify && s.paid(c) {
			return c, true
		}
	}
	return engine.Command{}, false
}

func stakes(f engine.Forecast) string {
	if f.Uncertain {
		return "Incoming unknown"
	}
	return fmt.Sprintf("%d incoming%s", f.Incoming, pick(f.Lethal, " · Lethal", ""))
}
