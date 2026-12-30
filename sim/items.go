package sim

import (
	"cmp"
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

func (f *Fight) canUseItem(c itemInput) error {
	i := cardIndex(f.Equipped, c.Num)
	if i < 0 {
		return ErrNoItem
	}
	item := f.Equipped[i]
	active := item.kind(f.Catalog).Gear.Active
	switch {
	case active.Play == nil:
		return ErrNoQuick
	case f.UsedItem:
		return ErrItemUsed
	case item.UsesLeft(f.Catalog) <= 0:
		return ErrEmpty
	}
	return cmp.Or(f.canEnchant(active, c.pickedDie, nil), f.checkActive(active, c.Target))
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
	to := at + step
	stop, _ := f.forcedMoveStop(at, to, false)
	return invalidIf(to < 0 || to.Waiting() || stop.part != nil, "that enemy can't move there")
}

// useItem is once a turn, whichever item it is. It counts even if the effect ends combat.
func (f *Fight) useItem(c itemInput) {
	f.UsedItem, f.picked = true, c.pickedDie
	i := cardIndex(f.Equipped, c.Num)
	f.Equipped[i].Spent++
	card := f.Equipped[i]
	used := cardEvent(f.Catalog, ItemUsed, card)
	used.Amount = card.UsesLeft(f.Catalog)

	// Activations bypass attack and overexertion. Validation already
	// established that this piece of equipment has an active effect.
	active := card.kind(f.Catalog).Gear.Active
	target := Subject(You)
	if active.Targeted {
		target = f.whoIsAt(c.Target)
	}
	f.beginPlay(used, c.Target, target)
	f.movedBefore = len(f.moved)
	f.as(source{name: string(card.ID)}, func() { active.playAt(f, c.Target) })
	f.happens(You, onItem, moment{candidate: card, quickRole: active.actionRole()})
	f.settle()
}
