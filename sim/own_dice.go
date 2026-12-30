package sim

import (
	"cmp"
	"fmt"
	"slices"

	lua "github.com/yuin/gopher-lua"
)

// You have dice of your own for the whole run, and roll them each turn. Each has a kind, and can have enchantments.
// docs/dice-effects-plan.md says why.

// DieKindID names a kind of die.
type DieKindID string

// PlainDie is what you get if nothing says which kind, so the rules can't do without it.
const PlainDie DieKindID = "plain_die"

// DieKind is what a die is, whatever you've done to it since.
type DieKind struct {
	ID      DieKindID
	Name    string
	Numbers [dieSides]int   // on its sides. The first is opposite the last, the second is opposite the second last, and so on
	Always  []EnchantmentID // on every one of them, and nothing can take them away
	Holds   int             // how many more you can add, or 0 for as many as a plain one

	debug bool
}

func (id DieKindID) kind(cat *Catalog) DieKind { return lookup(cat.dieKinds, id, "die") }

// Known says whether there's a kind of die with this ID.
func (id DieKindID) Known(cat *Catalog) bool { _, ok := cat.dieKinds[id]; return ok }

// OwnDie is one of your dice.
type OwnDie struct {
	Kind         DieKindID   `json:"kind"`
	Enchantments []Enchanted `json:"enchantments,omitempty"` // that you've added, from the oldest
}

// Enchanted is an enchantment on a die.
type Enchanted struct {
	ID   EnchantmentID `json:"id"`
	Side int           `json:"side,omitempty"` // which side it's on, from 1. It's 0 for the whole die
}

func (o OwnDie) clone() OwnDie {
	o.Enchantments = slices.Clone(o.Enchantments)
	return o
}

func (o OwnDie) same(other OwnDie) bool {
	return o.Kind == other.Kind && slices.Equal(o.Enchantments, other.Enchantments)
}

// die is one you could roll. It isn't showing anything yet.
func (o OwnDie) die(cat *Catalog) Die {
	k := o.Kind.kind(cat)
	d := Die{Kind: k.ID, numbers: k.Numbers}
	for _, id := range k.Always {
		d.enchant(cat, Enchanted{ID: id})
	}
	for _, e := range o.Enchantments {
		d.enchant(cat, e)
	}
	return d
}

// Check makes sure a die could be yours.
func (o OwnDie) Check(cat *Catalog) error {
	if !o.Kind.Known(cat) {
		return fmt.Errorf("there's no die called %q", o.Kind)
	}
	return checkEach(o.Enchantments, func(e Enchanted) error { return e.check(cat) })
}

func ownDice(cat *Catalog, kinds []DieKindID) []OwnDie {
	return project(kinds, func(id DieKindID) OwnDie { return OwnDie{Kind: id} })
}

func cloneDice(own []OwnDie) []OwnDie { return project(own, OwnDie.clone) }

// readDieKind reads a kind of die. What's always on it goes on the whole of it.
func (in *interpreter) readDieKind(d *definition) DieKind {
	d.need("numbers")
	k := DieKind{ID: DieKindID(d.id), Name: d.text("name"), Always: ids[EnchantmentID](d.list("enchantments")), Holds: d.number("holds", 1), debug: d.debug}
	d.reject(k.ID == PlainDie && k.Holds == 0, "holds should be how many enchantments you can add to a die")
	numbers := d.sides("numbers")
	d.reject(len(numbers) != dieSides, "numbers should be a list of %d, with one for each side", dieSides)
	for i, v := range numbers {
		n, ok := whole(v)
		d.reject(!ok || n < 1 || n > dieSides, "numbers should be from 1 to %d", dieSides)
		k.Numbers[i] = n
	}
	for _, id := range k.Always {
		e, known := in.enchantments[id]
		d.reject(!known, "there's no enchantment called %q", id)
		d.reject(!e.onDie(), "enchantments: %s only goes on one side", id)
	}
	return k
}

// sides is a list with something for each side of a die.
func (d *definition) sides(field string) []lua.LValue {
	var all []lua.LValue
	if t, ok := d.get(field, lua.LTTable).(*lua.LTable); ok {
		d.checkList(t, field)
		t.ForEach(func(_, v lua.LValue) { all = append(all, v) })
	}
	return all
}

// diceOf is who someone's dice are: a number of plain ones, or a list of kinds.
func (in *interpreter) diceOf(d *definition) []DieKindID {
	if d.fields.RawGetString("dice").Type() != lua.LTTable {
		return slices.Repeat([]DieKindID{PlainDie}, min(d.number("dice", 1), mostDice+1))
	}
	kinds := ids[DieKindID](d.list("dice"))
	id, missing := lacking(kinds, func(id DieKindID) bool { _, ok := in.dieKinds[id]; return ok })
	d.reject(missing, "there's no die called %q", id)
	d.reject(len(kinds) == 0, "dice needs at least 1 die")
	return kinds
}

// upcomingDie is one you'll roll next turn. Own is which of yours it is, from 1, or 0 if it isn't one.
type upcomingDie struct {
	OwnDie
	own int
}

// upcoming is which dice you'll roll, if there'll be this many. You don't roll one you've borrowed, and a plain
// one takes the place of any you've kept.
func (f *Fight) upcoming(own []OwnDie, n int, kept []Die) []upcomingDie {
	var all []upcomingDie
	for i, o := range own {
		switch {
		case f.lent == i+1:
		case slices.ContainsFunc(kept, func(d Die) bool { return d.own == i+1 }):
			all = append(all, upcomingDie{OwnDie: OwnDie{Kind: PlainDie}})
		default:
			all = append(all, upcomingDie{o, i + 1})
		}
	}
	for len(all) > n {
		at := plainest(f.Catalog, all)
		all = slices.Delete(all, at, at+1)
	}
	for len(all) < n {
		all = append(all, upcomingDie{OwnDie: OwnDie{Kind: PlainDie}})
	}
	return all
}

// plainest is where the one with the fewest enchantments is. If there are a few, it's the last.
func plainest(cat *Catalog, dice []upcomingDie) int {
	best := 0
	for i := range dice {
		if len(dice[i].die(cat).On) <= len(dice[best].die(cat).On) {
			best = i
		}
	}
	return best
}

type borrowInput struct{ Own int }

func (f *Fight) canBorrow(c borrowInput) error {
	switch {
	case !f.RollsDice():
		return ErrNoDice
	case f.Borrowed:
		return ErrBorrowed
	case f.repaying:
		return ErrRepaying
	}
	return errorIf(c.Own < 0 || c.Own > len(f.OwnDice), ErrNoDie)
}

// CanBorrow is whether you could take a die from your next turn now.
func (f *Fight) CanBorrow() bool { return f.Outcome == Ongoing && f.canBorrow(borrowInput{}) == nil }

// borrow rolls one of your own dice again now, and you won't have it next turn. It's the plainest if you don't choose.
func (f *Fight) borrow(c borrowInput) {
	f.Borrowed, f.lent = true, c.Own
	if f.lent == 0 {
		all := project(f.yours(), func(o OwnDie) upcomingDie { return upcomingDie{OwnDie: o} })
		f.lent = plainest(f.Catalog, all) + 1
	}
	f.emit(Event{Kind: DieBorrowed})
	f.rolled(f.roll([]upcomingDie{{f.yours()[f.lent-1], f.lent}}))
	f.settle()
}

// waysToBorrow is every different die you could.
func (f *Fight) waysToBorrow() []Command {
	own := f.yours()
	ways := collect(own, func(o OwnDie) (Command, bool) {
		at := slices.IndexFunc(own, o.same)
		return Command{Kind: Borrow, To: at + 1}, true
	})
	slices.SortFunc(ways, func(a, b Command) int { return cmp.Compare(a.To, b.To) })
	ways = slices.CompactFunc(ways, func(a, b Command) bool { return a.To == b.To })
	if len(ways) == 1 {
		ways[0].To = 0 // they're all the same, so there's nothing to choose
	}
	return ways
}
