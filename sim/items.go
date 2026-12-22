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

// Slot is where a piece of gear is worn.
type Slot string

const (
	Weapon  Slot = "weapon"
	Offhand Slot = "offhand"
	Armour  Slot = "armour"
	Charm   Slot = "charm"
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
	f.emit(Event{Kind: ItemUsed, Card: card, Name: card.Kind().Name})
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
	if c.Index < 0 || c.Index >= len(f.Satchel) {
		return ErrNoItem
	}
	return nil
}

// take puts an item on top of the draw pile. The gap is filled next turn.
func (f *Fight) take(c Command) {
	card := f.Satchel[c.Index]
	f.Satchel = slices.Delete(f.Satchel, c.Index, c.Index+1)
	if f.Nimble() {
		f.nimbleFrom = 0
		f.Hand = append(f.Hand, card)
		f.emit(Event{Kind: ItemSnatched, Card: card, Name: card.Kind().Name})
		return
	}
	f.Draw = append(f.Draw, card)
	f.knownTop++
	f.emit(Event{Kind: ItemTaken, Card: card, Name: card.Kind().Name})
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
		if find(*pile, c.Item) >= 0 {
			return nil
		}
	}
	return ErrNoItem
}

func (f *Fight) drop(c Command) {
	f.QuickUsed = true
	for _, pile := range f.carried() {
		if i := find(*pile, c.Item); i >= 0 {
			card := (*pile)[i]
			*pile = slices.Delete(*pile, i, i+1)
			f.Dropped = append(f.Dropped, card)
			f.emit(Event{Kind: ItemDropped, Card: card, Name: card.Kind().Name})
			break
		}
	}
	f.reweigh()
}

// Weight is everything you're carrying, including items you've taken out of the
// satchel but not used up. Gear you're wearing doesn't count.
func (f *Fight) Weight() int {
	return weigh(f.everything()...)
}

func (f *Fight) everything() [][]Card {
	return [][]Card{f.Baggage, f.Satchel, f.Bag, f.Belt, f.Hand, f.Draw, f.Discard}
}

func weigh(piles ...[]Card) int {
	w := 0
	for _, card := range slices.Concat(piles...) {
		w += card.Kind().Weight
	}
	return w
}

// PipsFor is how many pips a weight blocks. Past MaxBlocked, each one becomes a
// stack of Overexertion at the start of a fight instead.
func PipsFor(weight int) int {
	return (max(0, weight-ComfortableLoad) + weightPerPip - 1) / weightPerPip
}

// loadUp blocks pips for the weight you start with. Any that don't fit on the
// bar become Overexertion instead.
func (f *Fight) loadUp() {
	pips := PipsFor(f.Weight())
	f.Blocked = min(pips, MaxBlocked)
	f.Exertion = f.Blocked
	f.SetAura(You, Overexertion, pips-f.Blocked)
	f.bringAuras()
}

// bringAuras gives you what you already had when the fight began.
func (f *Fight) bringAuras() {
	for _, l := range f.Lasting {
		f.put(You, l.Aura, source{name: l.From}, l.Stacks)
	}
	f.carryAuras(func(id AuraID, from source) { f.put(You, id, from, 1) })
}

// reweigh is for when you're carrying less. It frees pips, lowers the bar to
// match, and ends anything you only had while you carried it.
func (f *Fight) reweigh() {
	if freed := f.Blocked - min(PipsFor(f.Weight()), MaxBlocked); freed > 0 {
		f.Blocked -= freed
		f.Exertion -= freed
		f.emit(Event{Kind: PipsFreed, Amount: freed})
	}
	f.carryAuras(func(id AuraID, from source) {
		f.source = from
		f.giveAura(You, id, 1)
		f.source = source{}
	})
}

func (f *Fight) makeNoise(n int) {
	if n == 0 {
		return
	}
	f.Attention += n
	f.emit(Event{Kind: NoiseMade, Amount: n})
}

// These are helpers for cards, like the ones in fight.go.

func (f *Fight) heal(n int) {
	if n = min(n, f.MaxHealth()-f.Health); n > 0 {
		f.Health += n
		f.emit(Event{Kind: Healed, Amount: n})
	}
}

func (f *Fight) calm(n int) {
	n = min(n, f.Exertion-f.Blocked)
	f.Exertion -= n
	f.emit(Event{Kind: ExertionLowered, Amount: n})
}

// applyToGear changes how a piece of gear's cards work for the rest of the
// fight. Each piece holds one item, so a new one replaces the old one.
func (f *Fight) applyToGear() {
	f.Applied[f.onto] = f.using.ID
	f.emit(Event{Kind: ItemApplied, Card: f.using, Name: f.using.Kind().Name, Text: string(f.onto)})
}

// applied is the item on a piece of gear, or an empty one that does nothing.
func (f *Fight) applied(s Slot) CardKind { return cards[f.Applied[s]] }

// drag moves an enemy to the front of its column, swapping it with anyone there.
func (f *Fight) drag(from Square) {
	i, to := f.enemyAt(from), Square{from.Col, 0}
	if i < 0 || from.Row == 0 {
		return
	}
	f.swapInto(i, to)
	f.emit(Event{Kind: EnemyDragged, Who: f.Enemies[i].num, Name: f.Enemies[i].Name(), Target: to})
}

// Prototype equipment. All names and numbers are examples.
var (
	StartingSatchel = []CardID{Potion, Potion, "oil", "bandage", "waterskin", "knife", "hook", "bomb"}
	StartingRations = []CardID{Ration, Ration, Ration}
)
