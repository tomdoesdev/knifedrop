package run

import (
	"errors"
	"slices"

	core "knifedrop/content"
	"knifedrop/engine/internal/dungeon"
	combat "knifedrop/engine/internal/fight/state"
)

// Each owned object has exactly one identity across domains. Combat piles
// can reference a deck card and the pool borrows owned dice, so check those
// references against the owner before accepting a checkpoint.
type identities struct {
	last ID
	used map[ID]bool
}

func (ids identities) add(id ID) bool {
	if id <= 0 || id > ids.last || ids.used[id] {
		return false
	}
	ids.used[id] = true
	return true
}

func (ids identities) copies(xs []copyID) bool {
	return !slices.ContainsFunc(xs, func(x copyID) bool { return !ids.add(x.ID) })
}

func (ids identities) dice(xs []die) bool {
	return !slices.ContainsFunc(xs, func(x die) bool { return !ids.add(x.ID) })
}

func (r *Run) validateIdentities() error {
	s := &r.live
	ids := identities{s.Next, map[ID]bool{}}
	h := s.Hero
	if !ids.copies(h.Deck) || !ids.copies(h.Gear) || !ids.dice(h.Dice) {
		return errors.New("invalid build identity")
	}
	if err := ids.table(&s.Board, r.content.p); err != nil {
		return err
	}
	if s.Combat == nil {
		return nil
	}
	return ids.battle(s.Combat, h)
}

// Each phase owns a fresh set of item copies, distinct from the rooms
// they target and from the hero's equipment.
func (ids identities) table(b *board, p *core.Pack) error {
	for _, pile := range b.Stacks {
		if !ids.copies(pile) {
			return errors.New("invalid room identity")
		}
	}
	for i, tool := range b.Belt {
		if !ids.validSlot(i, tool, p) {
			return errors.New("invalid exploration item or charges")
		}
	}
	return nil
}

// Check the slot against the authored list without replaying past uses.
func (ids identities) validSlot(i int, tool dungeon.Tool, p *core.Pack) bool {
	if i >= len(p.Belt) {
		return tool == (dungeon.Tool{})
	}
	return ids.add(tool.ID) && tool.Key == p.Belt[i] && tool.Remaining >= 0 && tool.Remaining <= p.Tools[tool.Key].Charges
}

func (ids identities) battle(b *battle, h hero) error {
	if !ids.validPool(b, h) {
		return errors.New("inconsistent combat dice pool")
	}
	for _, list := range [][]copyID{b.Hand, b.Draw, b.Discard, b.Gone} {
		if !ids.pile(list, h.Deck) {
			return errors.New("card identity changed")
		}
	}
	if b.Pending != nil && !ids.copies(b.Pending.Cards) {
		return errors.New("invalid offer identity")
	}
	if !validLoan(b, h) {
		return errors.New("invalid loan")
	}
	return ids.combatants(b)
}

func (ids identities) validPool(b *battle, h hero) bool {
	yours := slices.ContainsFunc(h.Dice, func(d die) bool { return b.Lent[d.ID] != 0 })
	return !yours && len(b.Pool) >= len(h.Dice) && slices.Equal(b.Pool[:len(h.Dice)], h.Dice) && ids.dice(b.Pool[len(h.Dice):])
}

// Only your own dice can be borrowed. One that sits out has no result.
func validLoan(b *battle, h hero) bool {
	if b.Borrowed == 0 && b.Resting == 0 {
		return true
	}
	if b.Borrowed != 0 && b.Resting != 0 || slices.ContainsFunc(b.Rolled, func(r combat.Result) bool { return r.Die.ID == b.Resting }) {
		return false
	}
	return slices.ContainsFunc(h.Dice, func(d die) bool { return d.ID == b.Borrowed+b.Resting })
}

func (ids identities) pile(xs, deck []copyID) bool {
	for _, x := range xs {
		if !slices.Contains(deck, x) && !ids.add(x.ID) {
			return false
		}
	}
	return true
}

func (ids identities) combatants(b *battle) error {
	for _, e := range b.Foes {
		if !ids.add(e.ID) {
			return errors.New("invalid enemy identity")
		}
	}
	if !ids.auras(b) {
		return errors.New("invalid aura identity")
	}
	return ids.payments(b)
}

func (ids identities) auras(b *battle) bool {
	all := slices.Clone(b.Auras)
	for _, e := range b.Foes {
		all = append(all, e.Auras...)
	}
	for _, a := range all {
		if !ids.add(a.ID) {
			return false
		}
	}
	return true
}

func (ids identities) payments(b *battle) error {
	if !ids.results(b.Rolled) {
		return errors.New("invalid roll identity")
	}
	for id, paid := range b.Charges {
		if !hasCard(b, id) || !ids.results(paid) {
			return errors.New("invalid payment identity")
		}
	}
	return nil
}
func hasCard(b *battle, id ID) bool {
	matches := func(x copyID) bool { return x.ID == id }
	return slices.ContainsFunc(b.Draw, matches) || slices.ContainsFunc(b.Hand, matches) || slices.ContainsFunc(b.Discard, matches)
}
func (ids identities) results(list []combat.Result) bool {
	for _, x := range list {
		if !ids.add(x.ID) {
			return false
		}
	}
	return true
}
