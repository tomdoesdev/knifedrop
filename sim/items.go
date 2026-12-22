package sim

import (
	"errors"
	"slices"
)

const (
	satchelSize     = 5  // items on show
	ComfortableLoad = 16 // weight you can carry before pips get blocked
	weightPerPip    = 2
	rummageNoise    = 2 // and that much more each time you repeat it in a turn
	longFight       = 5 // every round after this one is noisy
)

var (
	ErrQuickUsed = errors.New("you've already used your quick action this turn")
	ErrNoItem    = errors.New("you don't have that item there")
	ErrNoGear    = errors.New("that item can't be applied there")
)

// ApplyTo lists the gear an item can be applied to now. It's empty for items
// that aren't applied to gear.
func (f *Fight) ApplyTo(card Card) []Slot {
	var slots []Slot
	item := card.Kind()
	for _, s := range item.AppliesTo {
		// A bandage needs something that blocks, so it's no use on a torch.
		useful := func(c Card) bool {
			return c.Slot == s && (item.GearBonus > 0 && c.Kind().attack() || item.onBlock != nil && c.Kind().Blocks)
		}
		if slices.ContainsFunc(slices.Concat(f.Hand, f.Draw, f.Discard), useful) {
			slots = append(slots, s)
		}
	}
	return slots
}

func (f *Fight) canUseItem(item Card, c Command) error {
	card := item.Kind()
	switch {
	case f.QuickUsed:
		return ErrQuickUsed
	case card.Play == nil:
		return ErrUnplayable
	case card.Targeted && f.enemyAt(c.Target) < 0:
		return ErrNoTarget
	case card.AppliesTo != nil && !slices.Contains(f.ApplyTo(item), c.On):
		return ErrNoGear
	}
	return nil
}

func (f *Fight) useItem(card Card, c Command) {
	f.QuickUsed = true
	f.emit(cardEvent(ItemUsed, card))
	f.onto = c.On
	f.carryOut(card, c.Target)
	f.onto = ""
	if card.Kind().Reusable {
		f.Discard = append(f.Discard, card)
	} else {
		f.Graveyard = append(f.Graveyard, card)
	}
	f.reweigh()
	f.settle()
}

func (f *Fight) canTake(c Command) error {
	if f.Winded {
		return ErrWinded
	}
	if !within(f.Satchel, c.Index) {
		return ErrNoItem
	}
	return nil
}

// take puts an item on top of the draw pile. The gap is filled next turn.
func (f *Fight) take(c Command) {
	card := takeOut(&f.Satchel, c.Index)
	if f.Nimble() {
		f.nimbleFrom = 0
		f.Hand = append(f.Hand, card)
		f.emit(cardEvent(ItemSnatched, card))
		return
	}
	f.Draw = append(f.Draw, card)
	f.knownTop++
	f.emit(cardEvent(ItemTaken, card))
	f.makeNoise(card.Kind().Noise)
}

func (f *Fight) fillSatchel() {
	n := min(satchelSize-len(f.Satchel), len(f.Bag))
	f.Satchel = append(f.Satchel, f.Bag[:n]...)
	f.Bag = f.Bag[n:]
}

func (f *Fight) canRummage() error {
	// Rummaging again is the one thing you can do after your quick action.
	if f.QuickUsed && f.Rummages == 0 {
		return ErrQuickUsed
	}
	return nil
}

// RummageNoise is how much attention the next Rummage would add.
func (f *Fight) RummageNoise() int { return rummageNoise * (f.Rummages + 1) }

func (f *Fight) rummage() {
	noise := f.RummageNoise()
	f.QuickUsed = true
	f.Rummages++
	f.shuffle(f.Satchel)
	f.Bag = append(slices.Clone(f.Bag), f.Satchel...)
	f.Satchel = nil
	f.fillSatchel()
	f.emit(Event{Kind: Rummaged})
	f.makeNoise(noise)
}

// carried is everywhere something you could drop might be, in the order it's
// looked for.
func (f *Fight) carried() []*[]Card {
	return []*[]Card{&f.Baggage, &f.Satchel, &f.Bag, &f.Belt}
}

func (f *Fight) canDrop(c Command) error {
	if f.QuickUsed {
		return ErrQuickUsed
	}
	for _, pile := range f.carried() {
		if indexOf(*pile, c.Item) >= 0 {
			return nil
		}
	}
	return ErrNoItem
}

func (f *Fight) drop(c Command) {
	f.QuickUsed = true
	for _, pile := range f.carried() {
		if i := indexOf(*pile, c.Item); i >= 0 {
			card := takeOut(pile, i)
			f.Dropped = append(f.Dropped, card)
			f.emit(cardEvent(ItemDropped, card))
			break
		}
	}
	f.reweigh()
}

// applyToGear changes how a piece of gear's cards work for the rest of the
// fight. Each piece holds one item, so a new one replaces the old one.
func (f *Fight) applyToGear() {
	f.Applied[f.onto] = f.using.ID
	f.emit(Event{Kind: ItemApplied, Card: f.using, Name: f.using.Kind().Name, Text: string(f.onto)})
}

// applied is the item on a piece of gear, or an empty one that does nothing.
func (f *Fight) applied(s Slot) CardKind { return loaded.cards[f.Applied[s]] }

// Prototype equipment. All names and numbers are examples.
var (
	StartingSatchel = []CardID{Potion, Potion, "oil", "bandage", "waterskin", "knife", "hook", "bomb"}
	StartingRations = []CardID{Ration, Ration, Ration}
)
