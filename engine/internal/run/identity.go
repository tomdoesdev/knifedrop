package run

import (
	"errors"
	"slices"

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
	for _, x := range xs {
		if !ids.add(x.ID) {
			return false
		}
	}
	return true
}
func (r *Run) validateIdentities() error {
	s := &r.live
	ids := identities{s.Next, map[ID]bool{}}
	h := s.Hero
	if !ids.copies(h.Deck) || !ids.copies(h.Gear) || !ids.copies(h.Dice) {
		return errors.New("invalid build identity")
	}
	for _, pile := range s.Board.Stacks {
		if !ids.copies(pile) {
			return errors.New("invalid room identity")
		}
	}
	if s.Combat == nil {
		return nil
	}
	return ids.battle(s.Combat, h)
}

func (ids identities) battle(b *battle, h hero) error {
	if !ids.validPool(b, h) {
		return errors.New("inconsistent combat dice pool")
	}
	for _, list := range [][]copyID{b.Hand, b.Draw, b.Discard} {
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
	return len(b.Pool) >= len(h.Dice) && slices.Equal(b.Pool[:len(h.Dice)], h.Dice) && ids.copies(b.Pool[len(h.Dice):])
}
func validLoan(b *battle, h hero) bool {
	return b.Borrowed == 0 || !b.Repaying && slices.ContainsFunc(h.Dice, func(d copyID) bool { return d.ID == b.Borrowed })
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
	for _, a := range b.Auras {
		if !ids.add(a.ID) {
			return errors.New("invalid aura identity")
		}
	}
	return ids.payments(b)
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
