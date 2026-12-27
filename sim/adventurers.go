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
	Class       ClassID // who they start a run as
	Recovery    int     // exertion you get back each turn, whatever you play
	Passive     string
	AbilityName string
	Description Description // the active ability, with inline values
	Ability     string
	Signs       []Signs // what the ability does
	Slots       int     // how many equipment slots they start a run with, which can be none

	helps bool // their passive is an aura, which has the same ID
	use   func(*Fight)
}

// Adventurers is everyone you can play as. The first is the default.
func Adventurers() []Adventurer { return loaded.adventurers }

// Known says whether there's an adventurer with this ID.
func (id AdventurerID) Known() bool { return id.Kind().ID != "" }

// Kind looks someone up. A fight without anyone gets no recovery,
// passive, or ability.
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
	f.notify(onAbility, moment{})
	f.settle()
}
