package sim

import (
	"errors"
)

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
	AbilityID   string // empty for an inline ability
	AbilityName string
	Description Description // the active ability, with inline values
	Ability     string
	Signs       []Signs // what the ability does
	Slots       int     // how many equipment slots they start a run with, which can be none

	helps   bool // their passive is an aura, which has the same ID
	Charges int
	Active  CardKind
}

// AbilityInfo exposes the library to authors without giving them the
// catalog's mutable action lists. Charges spent still belong to a fight.
type AbilityInfo struct {
	ID, Name, Text, Where string
	Charges               int
	Targeted              bool
}

type ability struct {
	AbilityInfo
	active CardKind
	debug  bool
}

// DefinedAbilities includes unassigned definitions so replacing a slot
// never makes the previous ability inaccessible to the author.
func (cat *Catalog) DefinedAbilities(debug bool) []AbilityInfo {
	return collect(cat.abilities, func(a ability) (AbilityInfo, bool) { return a.AbilityInfo, a.debug == debug })
}

// Adventurers is everyone you can play as. The first is the default.
func (cat *Catalog) Adventurers() []Adventurer { return project(cat.adventurers, Adventurer.copy) }

// Known says whether there's an adventurer with this ID.
func (id AdventurerID) Known(cat *Catalog) bool { return id.kind(cat).ID != "" }

// Kind looks someone up. A fight without anyone gets no recovery,
// passive, or ability.
func (id AdventurerID) kind(cat *Catalog) Adventurer {
	who, _ := find(cat.adventurers, func(a Adventurer) bool { return a.ID == id })
	return who
}

// AbilityLeft is per fight, whether or not you've used it this turn.
func (f *Fight) AbilityLeft() int { return f.Adventurer.kind(f.Catalog).Charges - f.abilitySpent }

func (f *Fight) canUseAbility(target Rank) error {
	active := f.Adventurer.kind(f.Catalog).Active
	switch {
	case active.Play == nil:
		return ErrNoAbility
	case f.AbilityLeft() <= 0:
		return ErrAbilityUsed
	case f.UsedAbility:
		return ErrAbilityTurn
	}
	return f.checkActive(active, target)
}

func (f *Fight) useAbility(target Rank) {
	f.abilitySpent++
	f.UsedAbility, f.AbilityUsed, f.movedBefore = true, f.AbilityLeft() == 0, len(f.moved)
	a := f.Adventurer.kind(f.Catalog)
	f.emit(Event{Kind: AbilityUsed, Name: a.AbilityName})
	f.as(source{name: string(a.ID)}, func() { a.Active.playAt(f, target) })
	f.happens(You, onAbility, moment{quickRole: a.Active.actionRole()})
	f.settle()
}
