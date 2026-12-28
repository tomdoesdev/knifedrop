package sim

import "errors"

var (
	ErrNoAbility   = errors.New("you don't have an ability")
	ErrAbilityUsed = errors.New("you've already used your ability this fight")
	ErrAbilityTurn = errors.New("you've already used your ability this turn")
)

type AdventurerID string

// You can use an ability and an item in the same turn. Abilities default to one use per fight.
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

	helps   bool // their passive is an aura, which has the same ID
	Charges int
	Active  CardKind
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

// AbilityLeft is per fight, whether or not you've used it this turn.
func (f *Fight) AbilityLeft() int { return f.Adventurer.Kind().Charges - f.abilitySpent }

func (f *Fight) canUseAbility(c Command) error {
	active := f.Adventurer.Kind().Active
	switch {
	case active.Play == nil:
		return ErrNoAbility
	case f.AbilityLeft() <= 0:
		return ErrAbilityUsed
	case f.UsedAbility:
		return ErrAbilityTurn
	}
	return f.checkActive(active, c.Target)
}

func (f *Fight) useAbility(c Command) {
	f.abilitySpent++
	f.UsedAbility, f.AbilityUsed, f.movedBefore = true, f.AbilityLeft() == 0, len(f.moved)
	a := f.Adventurer.Kind()
	f.emit(Event{Kind: AbilityUsed, Name: a.AbilityName})
	f.as(source{name: string(a.ID)}, func() { a.Active.Play(f, c.Target) })
	f.happens(You, onAbility, moment{quickRole: a.Active.actionRole()})
	f.settle()
}
