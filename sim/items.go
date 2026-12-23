package sim

import (
	"errors"
	"slices"
)

var (
	ErrQuickUsed = errors.New("you've already used your quick action this turn")
	ErrNoItem    = errors.New("you don't have that item there")
	ErrNoGear    = errors.New("that item can't be applied there")
)

// StartingRations is what you have to eat. The number is an example.
var StartingRations = []CardID{Ration, Ration, Ration}

// ApplyTo lists the gear an item can be applied to now. It's empty for items
// that aren't applied to gear.
func (f *Fight) ApplyTo(card Card) []Slot {
	var slots []Slot
	item := card.Kind()
	for _, s := range item.AppliesTo {
		// A bandage needs something that blocks, so it's no use on a torch without any block cards.
		useful := func(c Card) bool {
			return c.Slot == s && (item.GearBonus > 0 && c.Kind().attack() || item.onBlock != nil && c.Kind().Blocks)
		}
		if slices.ContainsFunc(slices.Concat(f.Hand, f.Draw, f.Discard), useful) {
			slots = append(slots, s)
		}
	}
	return slots
}

func (f *Fight) canUseItem(c Command) error {
	if !within(f.Belt, c.Index) {
		return ErrNoItem
	}
	item := f.Belt[c.Index]
	card := item.Kind()
	switch {
	case f.QuickUsed && !f.Nimble:
		return ErrQuickUsed
	case card.Play == nil:
		return ErrUnplayable
	case card.Targeted && !f.canAim(c.Target):
		return ErrNoTarget
	case card.AppliesTo != nil && !slices.Contains(f.ApplyTo(item), c.On):
		return ErrNoGear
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
	f.onto = c.On
	f.carryOut(card, c.Target)
	f.onto = ""
	if card.UsesLeft() > 0 {
		f.Belt = slices.Insert(f.Belt, c.Index, card)
	}
	f.settle()
}

// applyToGear changes how a piece of gear's cards work for the rest of the
// fight. Each piece holds one item, so a new one replaces the old one.
func (f *Fight) applyToGear() {
	f.Applied[f.onto] = f.using.ID
	f.emit(Event{Kind: ItemApplied, Card: f.using, Name: f.using.Kind().Name, Text: string(f.onto)})
}

// applied is the item on a piece of gear, or an empty one that does nothing.
func (f *Fight) applied(s Slot) CardKind { return loaded.cards[f.Applied[s]] }
