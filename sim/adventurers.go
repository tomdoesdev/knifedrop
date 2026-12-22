package sim

import (
	"errors"
	"slices"
)

const pipsPerWearyDamage = 3

var (
	ErrNoAbility   = errors.New("you don't have an ability")
	ErrAbilityUsed = errors.New("you've already used your ability this fight")
)

type AdventurerID string

const (
	Marta AdventurerID = "marta"
	Pip   AdventurerID = "pip"
)

// Adventurer is who you play as. Their ability takes your quick action, once a
// fight.
type Adventurer struct {
	ID          AdventurerID
	Name        string
	Passive     string
	AbilityName string
	Ability     string
	Belt        []CardID

	weary bool // attacks get stronger as the bar fills
	use   func(f *Fight)
}

// Adventurers are examples, like everything else in the prototype.
var Adventurers = []Adventurer{
	{ID: Marta, Name: "Marta",
		Passive:     "Attacks do 1 more damage for every 3 full pips",
		AbilityName: "Deep breath",
		Ability:     "Lower your exertion by 4",
		Belt:        StartingBelt,
		weary:       true,
		use:         func(f *Fight) { f.calm(4) }},
	{ID: Pip, Name: "Pip",
		Passive:     "Five belt slots instead of three",
		AbilityName: "Light fingers",
		Ability:     "From next turn, the next item you take is silent and goes straight to your hand",
		Belt:        slices.Concat(StartingBelt, []CardID{Potion, Knife}),
		// It waits a turn because this takes your quick action. An item taken now
		// couldn't be used before your hand is discarded.
		use: func(f *Fight) { f.nimbleFrom = f.Round + 1 }},
}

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
	a.use(f)
}

// Nimble says whether the next item you take is silent and goes to your hand.
func (f *Fight) Nimble() bool { return f.nimbleFrom > 0 && f.Round >= f.nimbleFrom }

// AttackBonus is the extra damage a card would do now, on top of its own.
func (f *Fight) AttackBonus(id CardID) int {
	card := id.Card()
	if !card.Targeted || card.Item() { // every gear card you aim is an attack
		return 0
	}
	n := 0
	if f.Adventurer.Adventurer().weary {
		n += f.Exertion / pipsPerWearyDamage // blocked pips count as full
	}
	if f.Applied[card.Slot] == Oil {
		n += oilDamage
	}
	return n
}
