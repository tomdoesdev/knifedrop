package sim

import (
	"errors"
)

var (
	ErrQuickUsed = errors.New("you've already used your quick action this turn")
	ErrEmpty     = errors.New("this equipment has no charges left for this fight")
	ErrNoQuick   = errors.New("that equipment has no quick action")
)

// Equipment separates the card's equip cost from its quick action, if it has one. Everything it
// does while you wear it is an aura, so the rules never look for a piece of equipment.
type Equipment struct {
	Active CardKind    // Play is nil if it has no quick action
	Grants CardID      // the card its quick action puts in your hand, if it does that
	auras  []AuraStack // what you have for as long as you wear it
}

func (f *Fight) canUseItem(c Command) error {
	if !within(f.Equipped, c.Index) {
		return ErrNoItem
	}
	item := f.Equipped[c.Index]
	active := item.Kind().Gear.Active
	switch {
	case active.Play == nil:
		return ErrNoQuick
	case f.QuickUsed:
		return ErrQuickUsed
	case item.UsesLeft() <= 0:
		return ErrEmpty
	case active.Targeted && !f.canAim(c.Target):
		return ErrNoTarget
	case active.step != 0:
		return f.checkStep(c.Target, active.step)
	}
	return nil
}

// checkStep avoids consuming a charge for an impossible move.
func (f *Fight) checkStep(at, step Rank) error {
	if at+step < 0 || (at + step).Waiting() || f.wouldStop(f.whoIsAt(at), beforeMoved) {
		return errors.New("that enemy can't move there")
	}
	return nil
}

// useItem consumes the shared quick action even if the effect ends combat.
func (f *Fight) useItem(c Command) {
	f.QuickUsed = true
	f.Equipped[c.Index].Spent++
	card := f.Equipped[c.Index]
	used := cardEvent(ItemUsed, card)
	used.Amount = card.UsesLeft()
	f.emit(used)
	f.activate(card, c.Target)
	f.settle()
}

// activate bypasses attack and overexertion effects. Previews use this same path, even for
// equipment with no quick action.
func (f *Fight) activate(card Card, target Rank) {
	if play := card.Kind().Gear.Active.Play; play != nil {
		f.as(source{name: string(card.ID)}, func() { play(f, target) })
		f.notify(onItem, moment{candidate: card})
	}
}
