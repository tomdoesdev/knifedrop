package sim

import (
	"errors"
	"slices"
	"strings"
)

const (
	rummageFinds    = 3  // items to choose one of
	ComfortableLoad = 16 // weight you can carry before pips get blocked
	weightPerPip    = 2
	longFight       = 5 // every round after this one is noisy
)

var (
	ErrQuickUsed = errors.New("you've already used your quick action this turn")
	ErrNoItem    = errors.New("you don't have that item there")
	ErrNoGear    = errors.New("that item can't be applied there")
	ErrChoosing  = errors.New("choose what to take first, or take nothing")
	ErrEmptyPack = errors.New("there's nothing left in your pack to find")
)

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
	reusable := card.Kind().Reusable
	if !reusable {
		card.Spent++
	}
	used := cardEvent(ItemUsed, card)
	if card.Kind().Charges > 0 {
		used.Amount = card.UsesLeft()
	}
	f.emit(used)
	f.onto = c.On
	f.carryOut(card, c.Target)
	f.onto = ""
	switch {
	case card.UsesLeft() == 0:
		f.Graveyard = append(f.Graveyard, card)
	case c.Kind == UseBelt && !reusable:
		f.Belt = slices.Insert(f.Belt, c.Index, card)
	default:
		f.Discard = append(f.Discard, card)
	}
	f.reweigh()
	f.settle()
}

func (f *Fight) canRummage() error {
	switch {
	case f.QuickUsed:
		return ErrQuickUsed
	case len(f.Bag) == 0:
		return ErrEmptyPack
	}
	return nil
}

// RummageNoise is how much attention taking something from a Rummage would add. It
// climbs by one more each time you do: 2, 4, 7, 11.
func (f *Fight) RummageNoise() int {
	if f.Nimble {
		return 0
	}
	n := f.Taken + 1
	return 1 + n*(n+1)/2
}

// rummage finds a few items. You have to take one, or none of them, before
// anything else happens.
func (f *Fight) rummage() {
	f.QuickUsed = true
	f.OnShow = min(rummageFinds, len(f.Bag))
	var names []string
	for _, card := range f.Found() {
		names = append(names, card.Kind().Name)
	}
	f.emit(Event{Kind: Rummaged, Text: strings.Join(names, ", ")})
}

// Found is what you're choosing from, if you've just rummaged.
func (f *Fight) Found() []Card { return f.Bag[:f.OnShow] }

func (f *Fight) canTake(c Command) error {
	if !within(f.Found(), c.Index) {
		return ErrNoItem
	}
	return nil
}

// take sets an item aside for next turn, and shuffles the rest. That's what makes
// the noise, so looking only costs you your quick action.
func (f *Fight) take(c Command) {
	noise, card := f.RummageNoise(), takeOut(&f.Bag, c.Index)
	f.Taken++
	f.Nimble = false
	f.Aside = append(f.Aside, card)
	f.emit(cardEvent(ItemTaken, card))
	if noise > 0 {
		f.makeNoise(noise)
	}
	f.OnShow, f.Passed = 0, 0
	f.shuffle(f.Bag)
}

// takeNothing moves on to the next few items, so if you keep looking, you'll see
// everything. After the last one, it's back to the first.
func (f *Fight) takeNothing() {
	f.Bag = slices.Concat(f.Bag[f.OnShow:], f.Bag[:f.OnShow])
	f.Passed = min(f.Passed+f.OnShow, len(f.Bag))
	f.OnShow = 0
}

func (f *Fight) pickUpAside() {
	f.Hand = append(f.Hand, f.Aside...)
	f.Aside = nil
}

// carried is everywhere something you could drop might be, in the order it's
// looked for.
func (f *Fight) carried() []*[]Card {
	return []*[]Card{&f.Baggage, &f.Bag, &f.Belt}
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
			if pile == &f.Bag && i >= len(f.Bag)-f.Passed {
				f.Passed--
			}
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
	StartingPack    = []CardID{Potion, Potion, "oil", "bandage", "waterskin", "knife", "hook", "bomb"}
	StartingRations = []CardID{Ration, Ration, Ration}
)
