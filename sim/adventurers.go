package sim

import "errors"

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

// Adventurers is everyone you can play as. The first is the default.
func Adventurers() []Adventurer { return loaded.adventurers }

// Known says whether there's an adventurer with this ID.
func (id AdventurerID) Known() bool { return id.Kind().ID != "" }

// Kind looks someone up. A fight without anyone gets no passive or ability.
func (id AdventurerID) Kind() Adventurer {
	who, _ := find(loaded.adventurers, func(a Adventurer) bool { return a.ID == id })
	return who
}

func (f *Fight) canUseAbility() error {
	switch {
	case f.Adventurer.Kind().use == nil:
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
	a := f.Adventurer.Kind()
	f.emit(Event{Kind: AbilityUsed, Name: a.AbilityName})
	f.as(source{name: string(a.ID)}, func() { a.use(f) })
	f.settle()
}

// snatchNextItem waits a turn, because an ability takes your quick action. An
// item taken now couldn't be used before your hand is discarded.
func (f *Fight) snatchNextItem() { f.nimbleFrom = f.Round + 1 }

// Nimble says whether the next item you take is silent and goes to your hand.
func (f *Fight) Nimble() bool { return f.nimbleFrom > 0 && f.Round >= f.nimbleFrom }
