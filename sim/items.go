package sim

import (
	"errors"
)

var (
	ErrItemUsed = errors.New("you've already used an item this turn")
	ErrEmpty    = errors.New("this equipment has no charges left for this fight")
	ErrNoQuick  = errors.New("you can't use that equipment. It works by itself")
)

// Equipment separates the card's equip cost from using it, if you can. Everything it
// does while you wear it is an aura, so the rules never look for a piece of equipment.
type Equipment struct {
	Active CardKind    // Play is nil if you can't use it
	Grants CardID      // the card that using it puts in your hand, if it does that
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
	case f.UsedItem:
		return ErrItemUsed
	case item.UsesLeft() <= 0:
		return ErrEmpty
	}
	return f.checkActive(active, c.Target)
}

// Items and abilities both validate before consuming a charge.
func (f *Fight) checkActive(active CardKind, at Rank) error {
	if err := f.checkTarget(active, at); err != nil {
		return err
	}
	if active.step != 0 {
		return f.checkStep(at, active.step)
	}
	return nil
}

// checkStep avoids consuming a charge for an impossible move.
func (f *Fight) checkStep(at, step Rank) error {
	if who, _ := f.forcedMoveStop(at, at+step, false); at+step < 0 || (at + step).Waiting() || who != You {
		return errors.New("that enemy can't move there")
	}
	return nil
}

// useItem is once a turn, whichever item it is. It counts even if the effect ends combat.
func (f *Fight) useItem(c Command) {
	f.UsedItem = true
	f.Equipped[c.Index].Spent++
	card := f.Equipped[c.Index]
	used := cardEvent(ItemUsed, card)
	used.Amount = card.UsesLeft()
	f.emit(used)
	f.activate(card, c.Target)
	f.settle()
}

// activate bypasses attack and overexertion effects. Previews use this same path, even for
// equipment you can't use.
func (f *Fight) activate(card Card, target Rank) {
	if play := card.Kind().Gear.Active.Play; play != nil {
		f.movedBefore = len(f.moved)
		f.as(source{name: string(card.ID)}, func() { play(f, target) })
		f.notify(onItem, moment{candidate: card, quickRole: card.Kind().Gear.Active.actionRole()})
	}
}
