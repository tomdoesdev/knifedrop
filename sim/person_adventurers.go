package sim

import (
	"cmp"
	"errors"
)

var (
	ErrNoAbility   = errors.New("you don't have an ability")
	ErrAbilityUsed = errors.New("you've already used your ability this fight")
)

type AdventurerID string

// Adventurer is someone you can play as. Their ability comes from their class. Abilities default to one use per fight.
type Adventurer struct {
	ID          AdventurerID
	Name        string
	Class       ClassID // who they start a run as
	Passive     string
	AbilityID   string
	AbilityName string
	Description Description // the active ability, with inline values
	Ability     string
	Signs       []Signs     // what the ability does
	Slots       int         // how many equipment slots they start a run with, which can be none
	Dice        int         // how many they roll each turn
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

// kind looks someone up. A fight without anyone gets no dice, passive or ability, and their cards cost nothing.
func (id AdventurerID) kind(cat *Catalog) Adventurer {
	who, _ := find(cat.adventurers, func(a Adventurer) bool { return a.ID == id })
	return who
}

func (a *Adventurer) learn(active ability) {
	a.AbilityID, a.AbilityName, a.Ability = active.ID, active.Name, active.Text
	a.Charges, a.Active = active.Charges, active.active
	a.Description, a.Signs = a.Active.Description, a.Active.Signs
}

// who is your adventurer, with the ability that comes from your class. That's the one they start as, unless you're another.
func (p *Person) who() Adventurer { return p.Catalog.as(p.Adventurer, p.Class) }

func (cat *Catalog) as(id AdventurerID, class ClassID) Adventurer {
	a := id.kind(cat)
	c, _ := cat.class(cmp.Or(class, a.Class))
	a.learn(c.ability)
	return a
}

// As is someone with the ability they'd have as this class. Without one, it's the class they start as.
func (cat *Catalog) As(id AdventurerID, class ClassID) Adventurer { return cat.as(id, class).copy() }

// Who is your adventurer, with the ability you have now.
func (p *Person) Who() Adventurer { return p.who().copy() }

// AbilityLeft is per fight.
func (f *Fight) AbilityLeft() int { return f.who().Charges - f.abilitySpent }

func (f *Fight) canUseAbility(c abilityInput) error {
	active := f.who().Active
	switch {
	case active.Play == nil:
		return ErrNoAbility
	case f.AbilityLeft() <= 0:
		return ErrAbilityUsed
	case f.Shifted:
		return ErrShifted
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

// useAbility takes the place of nothing, so you can use it until it runs out.
func (f *Fight) useAbility(c abilityInput) {
	f.abilitySpent++
	f.AbilityUsed, f.movedBefore = f.AbilityLeft() == 0, len(f.moved)
	a := f.who()
	f.bent, f.picked = c, c.pickedDie
	f.emit(Event{Kind: AbilityUsed, Name: a.AbilityName})
	f.as(source{name: a.AbilityName}, func() { a.Active.playAt(f, c.Target) })
	f.happens(You, onAbility, moment{quickRole: a.Active.actionRole()})
	f.settle()
}
