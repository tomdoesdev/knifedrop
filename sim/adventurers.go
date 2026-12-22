package sim

import (
	"errors"
	"slices"
)

var (
	ErrNoAbility   = errors.New("you don't have an ability")
	ErrAbilityUsed = errors.New("you've already used your ability this fight")
)

type AdventurerID string

// Adventurer is who you play as. Their ability takes your quick action, once a
// fight.
type Adventurer struct {
	ID          AdventurerID
	Name        string
	Passive     string
	AbilityName string
	Ability     string
	Belt        []CardID

	attackBonus func(*Fight) int // nil if they don't have one
	use         func(*Fight)
}

// Adventurers are in sim/content/adventurers.lua. The first is the default.
var Adventurers []Adventurer

// Known says whether there's an adventurer with this ID.
func (id AdventurerID) Known() bool { return id.Adventurer().ID != "" }

// Adventurer looks someone up. A fight without one gets no passive or ability.
func (id AdventurerID) Adventurer() Adventurer {
	i := slices.IndexFunc(Adventurers, func(a Adventurer) bool { return a.ID == id })
	if i < 0 {
		return Adventurer{}
	}
	return Adventurers[i]
}

func (f *Fight) canUseAbility() error {
	switch {
	case f.Adventurer.Adventurer().use == nil:
		return ErrNoAbility
	case f.AbilityUsed:
		return ErrAbilityUsed
	case f.QuickUsed:
		return ErrQuickUsed
	}
	return nil
}

func (f *Fight) useAbility() {
	f.QuickUsed, f.AbilityUsed = true, true
	a := f.Adventurer.Adventurer()
	f.emit(Event{Kind: AbilityUsed, Name: a.AbilityName})
	f.source = source{name: string(a.ID)}
	a.use(f)
	f.source = source{}
	f.settle()
}

// snatchNextItem waits a turn, because an ability takes your quick action. An
// item taken now couldn't be used before your hand is discarded.
func (f *Fight) snatchNextItem() { f.nimbleFrom = f.Round + 1 }

// Nimble says whether the next item you take is silent and goes to your hand.
func (f *Fight) Nimble() bool { return f.nimbleFrom > 0 && f.Round >= f.nimbleFrom }

// AttackBonus is the extra damage a card would do now, on top of its own.
func (f *Fight) AttackBonus(id CardID) int {
	card := id.Card()
	if !card.attack() {
		return 0
	}
	n := f.applied(card.Slot).GearBonus + f.extra(You, DamageDealt)
	if bonus := f.Adventurer.Adventurer().attackBonus; bonus != nil {
		n += bonus(f)
	}
	return n
}
