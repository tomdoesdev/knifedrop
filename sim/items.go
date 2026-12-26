package sim

import (
	"errors"
	"slices"
)

var (
	ErrQuickUsed = errors.New("you've already used your quick action this turn")
	ErrEmpty     = errors.New("no charges left this fight")
)

// Equipment separates the card's equip cost from its quick action. The
// numerical effects are read from the equipped copies at the moment they fire.
type Equipment struct {
	Hands                                      int
	Active                                     CardKind
	Grants                                     CardID
	perBlow, moved, miss, behind, push, broken int
}

func (f *Fight) canUseItem(c Command) error {
	if !within(f.Equipped, c.Index) {
		return ErrNoItem
	}
	item := f.Equipped[c.Index]
	active := item.Kind().Gear.Active
	switch {
	case f.QuickUsed:
		return ErrQuickUsed
	case item.UsesLeft() <= 0:
		return ErrEmpty
	case active.Targeted && !f.canAim(c.Target):
		return ErrNoTarget
	case active.step != 0:
		return f.checkStep(c.Target, active.step)
	}
	return nil
}

// checkStep avoids consuming a charge for an impossible move.
func (f *Fight) checkStep(at, step Rank) error {
	if at+step < 0 || (at + step).Waiting() || f.Has(f.whoIsAt(at), unshaken) {
		return errors.New("that enemy can't move there")
	}
	return nil
}

// useItem consumes the shared quick action even if the effect ends combat.
func (f *Fight) useItem(c Command) {
	f.QuickUsed = true
	f.Equipped[c.Index].Spent++
	card := f.Equipped[c.Index]
	used := cardEvent(ItemUsed, card)
	used.Amount = card.UsesLeft()
	f.emit(used)
	f.activate(card, c.Target)
	f.settle()
}

// activate bypasses attack and overexertion effects. Previews use this same path.
func (f *Fight) activate(card Card, target Rank) {
	f.as(source{name: string(card.ID)}, func() { card.Kind().Gear.Active.Play(f, target) })
}

// equipmentTurn tracks identities across swaps and rank changes. Each copy
// has one conditional passive and a separate counter for its quick action.
type equipmentTurn struct {
	moved     []Subject
	triggered []int
}

func (f *Fight) blowBonus() int {
	n := 0
	for _, c := range f.Equipped {
		n += c.Kind().Gear.perBlow
	}
	return n
}

// trigger collects all eligible copies before resolving a reaction that
// might itself cause another break or death.
func (f *Fight) trigger(effect func(*Equipment) int) (total int, from source) {
	for _, c := range f.Equipped {
		n := effect(c.Kind().Gear)
		if n > 0 && !slices.Contains(f.gearTurn.triggered, c.Num) {
			f.gearTurn.triggered = append(f.gearTurn.triggered, c.Num)
			total += n
			from = source{name: string(c.ID)}
		}
	}
	return total, from
}

func (f *Fight) gearBlock(effect func(*Equipment) int) {
	if n, from := f.trigger(effect); n > 0 {
		f.as(from, func() { f.gainBlock(n) })
	}
}

// movedBonus follows an enemy rather than the rank it used to stand in.
func (f *Fight) movedBonus(who Subject) int {
	if !f.swinging || !slices.Contains(f.gearTurn.moved, who) {
		return 0
	}
	n, _ := f.trigger(func(g *Equipment) int { return g.moved })
	return n
}

// cleave uses the original rank, even if the direct hit killed the target.
func (f *Fight) cleave(at Rank) {
	if !at.Front() {
		return
	}
	f.gearDamage(at+1, func(g *Equipment) int { return g.behind })
}

// pushedDamage happens after the swap and before any later movement.
func (f *Fight) pushedDamage(at Rank) {
	f.gearDamage(at, func(g *Equipment) int { return g.push })
}

// gearDamage attributes the separate hit to the equipment in the combat log.
// The original attack still owns its own damage, including direct bonuses.
func (f *Fight) gearDamage(at Rank, effect func(*Equipment) int) {
	if n, from := f.trigger(effect); n > 0 {
		f.as(from, func() { f.withBonus(0, func() { f.damage(at, n, Physical) }) })
	}
}
