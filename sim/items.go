package sim

import (
	"errors"
	"slices"
)

var (
	ErrQuickUsed = errors.New("you've already used your quick action this turn")
	ErrNoItem    = errors.New("you don't have that item there")
)

// StartingRations is what you have to eat. The number is an example.
var StartingRations = []CardID{Ration, Ration, Ration}

func (f *Fight) canUseItem(c Command) error {
	if !within(f.Belt, c.Index) {
		return ErrNoItem
	}
	card := f.Belt[c.Index].Kind()
	switch {
	case f.QuickUsed && !f.Nimble:
		return ErrQuickUsed
	case card.Play == nil:
		return ErrUnplayable
	case card.Targeted && !f.canAim(c.Target):
		return ErrNoTarget
	}
	return nil
}

// useItem spends one of its uses. After the last one, it's gone for good.
func (f *Fight) useItem(c Command) {
	card := takeOut(&f.Belt, c.Index)
	f.QuickUsed = true
	card.Spent++
	used := cardEvent(ItemUsed, card)
	if card.Kind().Charges > 0 {
		used.Amount = card.UsesLeft()
	}
	f.emit(used)
	f.carryOut(card, c.Target)
	if card.UsesLeft() > 0 {
		f.Belt = slices.Insert(f.Belt, c.Index, card)
	}
	f.settle()
}
