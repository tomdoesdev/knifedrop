package sim

import (
	"cmp"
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
	Signs       []Signs     // what the ability does
	Slots       int         // how many equipment slots they start a run with, which can be none
	Dice        int         // how many they roll each turn, or 0 if they use exertion
	OwnDice     []DieKindID // which those are, as they start a run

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

func (a *Adventurer) learn(active ability) {
	a.AbilityID, a.AbilityName, a.Ability = active.ID, active.Name, active.Text
	a.Charges, a.Active = active.Charges, active.active
	a.Description, a.Signs = a.Active.Description, a.Active.Signs
}

// who is your adventurer. If they roll dice, their ability comes from your class.
func (p *Person) who() Adventurer {
	a := p.Adventurer.kind(p.Catalog)
	if a.Dice > 0 {
		c, _ := p.Catalog.class(p.Class)
		a.learn(c.ability)
	}
	return a
}

// Who is your adventurer, with the ability you have now.
func (p *Person) Who() Adventurer { return p.who().copy() }

// AbilityLeft is per fight, whether or not you've used it this turn.
func (f *Fight) AbilityLeft() int { return f.who().Charges - f.abilitySpent }

func (f *Fight) canUseAbility(c abilityInput) error {
	active := f.who().Active
	switch {
	case active.Play == nil:
		return ErrNoAbility
	case f.AbilityLeft() <= 0:
		return ErrAbilityUsed
	case f.UsedAbility:
		return ErrAbilityTurn
	}
	return cmp.Or(f.canChooseDice(active, c), f.checkActive(active, c.Target))
}

// canChooseDice is for an ability that changes dice, or enchants one. None does both.
func (f *Fight) canChooseDice(active CardKind, c abilityInput) error {
	if active.enchants != nil {
		return cmp.Or(errorIf(len(c.Dice) > 0 || c.To != 0, errArguments), f.canEnchant(active, c.pickedDie, nil))
	}
	return cmp.Or(errorIf(c.Die != 0, errArguments), f.canBend(active, c))
}

// useAbility takes the place of nothing if you roll dice, so you can use it until it runs out.
func (f *Fight) useAbility(c abilityInput) {
	f.abilitySpent++
	f.UsedAbility, f.AbilityUsed, f.movedBefore = !f.RollsDice(), f.AbilityLeft() == 0, len(f.moved)
	a := f.who()
	f.bent, f.picked = c, c.pickedDie
	f.emit(Event{Kind: AbilityUsed, Name: a.AbilityName})
	f.as(source{name: string(a.ID)}, func() { a.Active.playAt(f, c.Target) })
	f.happens(You, onAbility, moment{quickRole: a.Active.actionRole()})
	f.settle()
}
