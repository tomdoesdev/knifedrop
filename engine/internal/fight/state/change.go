package state

import "reflect"

// Change records one typed replacement. Values come from immutable versions,
// never slices still owned by the resolver's scratch copy.
type Change[T any] struct{ Before, After T }

// Difference omits untouched fields. A nil slice is distinct from an empty
// one because the checkpoint format preserves that distinction.
func Difference[T any](before, after T) *Change[T] {
	if reflect.DeepEqual(before, after) {
		return nil
	}
	return &Change[T]{before, after}
}

func (c *Change[T]) Apply(dst *T) {
	if c != nil {
		*dst = c.After
	}
}

// Changes is the closed set of combat writes. Only entry and exit replace
// a battle. A hit inside a fight needn't copy unrelated piles into the log.
type Changes struct {
	Charges                   *Change[map[ID][]Result]
	Auras                     *Change[[]Aura]
	Encounter                 *Change[*Battle]
	Borrow                    *Change[ID]
	Ability                   *Change[int]
	Repay, Redraw             *Change[bool]
	Pending                   *Change[*Pending]
	Turn, Block               *Change[int]
	Hand, Draw, Discard, Pool *Change[[]copyID]
	Rolls                     *Change[[]Result]
	Enemies                   *Change[[]Foe]
}

func Between(a, b *Battle) Changes {
	if a == nil || b == nil {
		return Changes{Encounter: Difference(a, b)}
	}
	return Changes{
		Charges: Difference(a.Charges, b.Charges),
		Auras:   Difference(a.Auras, b.Auras),
		Ability: Difference(a.AbilityUses, b.AbilityUses), Borrow: Difference(a.Borrowed, b.Borrowed), Repay: Difference(a.Repaying, b.Repaying), Redraw: Difference(a.Redrawn, b.Redrawn),
		Pending: Difference(a.Pending, b.Pending), Turn: Difference(a.Turn, b.Turn), Block: Difference(a.Block, b.Block),
		Hand: Difference(a.Hand, b.Hand), Draw: Difference(a.Draw, b.Draw), Discard: Difference(a.Discard, b.Discard), Pool: Difference(a.Pool, b.Pool),
		Rolls: Difference(a.Rolled, b.Rolled), Enemies: Difference(a.Foes, b.Foes),
	}
}

// Apply rebuilds this part of the decision without running a rule or drawing
// a random number. Isolate the new battle from any earlier recorded fact.
func (c Changes) Apply(dst **Battle) {
	c.Encounter.Apply(dst)
	if *dst == nil {
		return
	}
	b := (*dst).Clone()
	c.Charges.Apply(&b.Charges)
	c.Auras.Apply(&b.Auras)
	c.Ability.Apply(&b.AbilityUses)
	c.Borrow.Apply(&b.Borrowed)
	c.Repay.Apply(&b.Repaying)
	c.Redraw.Apply(&b.Redrawn)
	c.Pending.Apply(&b.Pending)
	c.Turn.Apply(&b.Turn)
	c.Block.Apply(&b.Block)
	c.Hand.Apply(&b.Hand)
	c.Draw.Apply(&b.Draw)
	c.Discard.Apply(&b.Discard)
	c.Pool.Apply(&b.Pool)
	c.Rolls.Apply(&b.Rolled)
	c.Enemies.Apply(&b.Foes)
	*dst = b
}
