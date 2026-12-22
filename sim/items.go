package sim

import (
	"errors"
	"fmt"
	"slices"
)

const (
	satchelSize     = 5  // items on show
	ComfortableLoad = 16 // weight you can carry before pips get blocked
	weightPerPip    = 2
	rummageNoise    = 2 // and that much more each time you repeat it in a turn
	oilDamage       = 2
	bandageHealing  = 1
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
func (f *Fight) ApplyTo(id CardID) []Slot {
	var slots []Slot
	for _, s := range id.Card().AppliesTo {
		// A bandage needs something that blocks, so it's no use on a torch.
		useful := func(id CardID) bool { c := id.Card(); return c.Slot == s && (s == Weapon || c.Blocks) }
		if slices.ContainsFunc(slices.Concat(f.Hand, f.Draw, f.Discard), useful) {
			slots = append(slots, s)
		}
	}
	return slots
}

func (f *Fight) canUseItem(id CardID, c Command) error {
	card := id.Card()
	switch {
	case f.QuickUsed:
		return ErrQuickUsed
	case card.Play == nil:
		return ErrUnplayable
	case card.Targeted && f.enemyAt(c.Target) < 0:
		return ErrNoTarget
	case card.AppliesTo != nil && !slices.Contains(f.ApplyTo(id), c.On):
		return ErrNoGear
	}
	return nil
}

func (f *Fight) useItem(id CardID, c Command) {
	f.QuickUsed = true
	f.emit(Event{Kind: ItemUsed, Name: id.Card().Name})
	f.using = c.On
	id.Card().Play(f, c.Target)
	f.using = ""
	if id.Card().Reusable {
		f.Discard = append(f.Discard, id)
	} else {
		f.Graveyard = append(f.Graveyard, id)
	}
	f.reweigh()
	if len(f.Enemies) == 0 {
		f.finish(Won)
	}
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
	id := f.Satchel[c.Index]
	f.Satchel = slices.Delete(f.Satchel, c.Index, c.Index+1)
	if f.Nimble() {
		f.nimbleFrom = 0
		f.Hand = append(f.Hand, id)
		f.emit(Event{Kind: ItemSnatched, Name: id.Card().Name})
		return
	}
	f.Draw = append(f.Draw, id)
	f.knownTop++
	f.emit(Event{Kind: ItemTaken, Name: id.Card().Name})
	f.makeNoise(id.Card().Noise)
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
func (f *Fight) carried() []*[]CardID {
	return []*[]CardID{&f.Baggage, &f.Satchel, &f.Bag, &f.Belt}
}

func (f *Fight) canDrop(c Command) error {
	if f.QuickUsed {
		return ErrQuickUsed
	}
	for _, pile := range f.carried() {
		if slices.Contains(*pile, c.Item) {
			return nil
		}
	}
	return ErrNoItem
}

func (f *Fight) drop(c Command) {
	f.QuickUsed = true
	for _, pile := range f.carried() {
		if i := slices.Index(*pile, c.Item); i >= 0 {
			*pile = slices.Delete(*pile, i, i+1)
			if pile == &f.Belt {
				f.beltDrops = append(f.beltDrops, c.Item)
			}
			break
		}
	}
	f.Dropped = append(f.Dropped, c.Item)
	f.emit(Event{Kind: ItemDropped, Name: c.Item.Card().Name})
	f.reweigh()
}

// Weight is everything you're carrying, including items you've taken out of the
// satchel but not used up. Gear you're wearing doesn't count.
func (f *Fight) Weight() int {
	return weigh(f.Baggage, f.Satchel, f.Bag, f.Belt, f.Hand, f.Draw, f.Discard)
}

func weigh(piles ...[]CardID) int {
	w := 0
	for _, id := range slices.Concat(piles...) {
		w += id.Card().Weight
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
	f.Overexertion += pips - f.Blocked
}

// reweigh frees pips when you're carrying less, and lowers the bar to match.
func (f *Fight) reweigh() {
	if freed := f.Blocked - min(PipsFor(f.Weight()), MaxBlocked); freed > 0 {
		f.Blocked -= freed
		f.Exertion -= freed
		f.emit(Event{Kind: PipsFreed, Amount: freed})
	}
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
	if n = min(n, f.MaxHealth-f.Health); n > 0 {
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
func (f *Fight) applyToGear(id CardID) {
	f.Applied[f.using] = id
	f.emit(Event{Kind: ItemApplied, Name: id.Card().Name, Text: string(f.using)})
}

// drag moves an enemy to the front of its column, swapping it with anyone there.
func (f *Fight) drag(from Square) {
	i, to := f.enemyAt(from), Square{from.Col, 0}
	if i < 0 || from.Row == 0 {
		return
	}
	f.swapInto(i, to)
	f.emit(Event{Kind: EnemyDragged, Name: f.Enemies[i].Name(), Target: to})
}

// blind makes an enemy lose its next action for good, unlike pushing it away.
func (f *Fight) blind(target Square) {
	if i := f.enemyAt(target); i >= 0 {
		f.Enemies[i].blinded = true
		f.emit(Event{Kind: EnemyBlinded, Name: f.Enemies[i].Name(), Target: target})
	}
}

// Prototype equipment. All names and numbers are examples.
var (
	StartingSatchel = []CardID{Potion, Potion, Oil, Bandage, Waterskin, Knife, Hook, Bomb}
	StartingBelt    = []CardID{Potion, Fireball, FlashPowder}
	StartingRations = []CardID{Ration, Ration, Ration}
)

const (
	Potion      CardID = "potion"
	Oil         CardID = "oil"
	Bandage     CardID = "bandage"
	Waterskin   CardID = "waterskin"
	Knife       CardID = "knife"
	Hook        CardID = "hook"
	Bomb        CardID = "bomb"
	Fireball    CardID = "fireball"
	FlashPowder CardID = "flash_powder"
	Ration      CardID = "ration"
	Idol        CardID = "idol"
)

var items = map[CardID]Card{
	Potion: {Name: "Potion", Text: "heal 12", Noise: 1, Weight: 1,
		Play: func(f *Fight, _ Square) { f.heal(12) }},
	Oil: {Name: "Oil", Text: fmt.Sprintf("apply to your weapon: its attacks do %d more damage", oilDamage), Noise: 1, Weight: 1,
		AppliesTo: []Slot{Weapon},
		Play:      func(f *Fight, _ Square) { f.applyToGear(Oil) }},
	Bandage: {Name: "Bandage", Text: fmt.Sprintf("apply to your shield or armour: its block cards also heal %d", bandageHealing), Noise: 1, Weight: 1,
		AppliesTo: []Slot{Offhand, Armour},
		Play:      func(f *Fight, _ Square) { f.applyToGear(Bandage) }},
	Waterskin: {Name: "Waterskin", Text: "lower your exertion by 4", Noise: 1, Weight: 1,
		Play: func(f *Fight, _ Square) { f.calm(4) }},
	Knife: {Name: "Throwing Knife", Text: "6 damage to any enemy", Weight: 1, Targeted: true,
		Play: func(f *Fight, t Square) { f.damage(t, 6) }},
	Hook: {Name: "Grappling Hook", Text: "drag an enemy to the front, reusable", Weight: 1, Targeted: true, Reusable: true,
		Play: func(f *Fight, t Square) { f.drag(t) }},
	Bomb: {Name: "Bomb", Text: "9 damage to a row", Noise: 3, Weight: 1, Targeted: true,
		Play: func(f *Fight, t Square) { f.damageRow(t.Row, 9) }},
	Fireball: {Name: "Scroll of Fireball", Text: "9 damage to a row", Weight: 1, Targeted: true,
		Play: func(f *Fight, t Square) { f.damageRow(t.Row, 9) }},
	FlashPowder: {Name: "Flash Powder", Text: "an enemy loses its next action", Weight: 1, Targeted: true,
		Play: func(f *Fight, t Square) { f.blind(t) }},
	Ration: {Name: "Ration", Text: "eat it when you rest", Weight: 1},
	Idol:   {Name: "Golden idol", Text: "heavy, and worth a fortune", Weight: 10},
}
