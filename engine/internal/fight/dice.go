package fight

import (
	core "knifedrop/content"
	"knifedrop/engine/internal/luck"
	"slices"
)

type Redraw [core.MaxHand]ID

func (c Redraw) Apply(t *Resolver) error {
	b := t.Combat
	b.Redrawn = true
	t.hide(func() { t.replaceCards(c) })
	return nil
}

// Hold the rejected copies aside until every alternative has been dealt.
// A short deck can return some of them only to fill the remaining gaps.
func (t *Resolver) replaceCards(c Redraw) {
	b := t.Combat
	kept := b.Hand[:0]
	var back []copyID
	for i, card := range b.Hand {
		if c[i] != 0 {
			back = append(back, card)
			continue
		}
		kept = append(kept, card)
	}
	b.Hand = kept
	other := min(len(back), len(b.Draw)+len(b.Discard))
	for range other {
		t.draw()
	}
	b.Draw = slices.Concat(b.Draw, back)
	luck.Shuffle(&t.Draws, b.Draw)
	for range len(back) - other {
		t.draw()
	}
	t.Emit(Event{Kind: "redraw", Amount: len(back)})
}

// A loan rerolls one owned die without replacing it. Sit that die out
// next turn, then discharge the debt. Extra combat dice are independent.
func (t *Resolver) borrow(id ID) error {
	b := t.Combat
	b.Borrowed = id
	d := t.Hero.Dice[slices.IndexFunc(t.Hero.Dice, func(d copyID) bool { return d.ID == id })]
	parent := 0
	t.hide(func() {
		t.roll(d)
		parent = t.Emit(Event{Kind: "borrow", Source: id, Target: b.Rolled[len(b.Rolled)-1].ID})
	})
	return t.rolled(d, parent)
}

// Rolled lets things answer a die that was just rolled. The number is secret
// until then. So a forecast includes what happens for any number, and only
// says that the scripts are still open. A play can't be refused after this
// either, because that would give the number away.
func (t *Resolver) rolled(d copyID, parent int) error {
	at := trigger{when: "rolled", parent: parent, dice: []result{{Die: d}}, landed: true}
	if t.over() {
		return nil
	}
	list, seen := t.listeners(at), false
	t.Disclose(func() {
		seen = true
		for _, r := range t.Combat.Rolled {
			if r.Die == d { // the last one is the newest
				at.dice[0], at.amount = r, r.Value(t.Pack)
			}
		}
	})
	if !seen {
		list = t.certain(list)
	}
	return t.dispatch(at, list)
}

func (t *Resolver) certain(list []listener) []listener {
	n := len(list)
	list = slices.DeleteFunc(list, func(l listener) bool { return t.Pack.Meaning(l.effect).Script != "" })
	if len(list) < n {
		t.Open()
	}
	return list
}

func (t *Resolver) rollTurn() {
	b := t.Combat
	if t.Pack.AbilityFor(t.Class).Refresh == "turn" {
		b.AbilityUses = 0
	}
	b.Rolled, b.Waiting = nil, nil
	for _, d := range b.Pool {
		if d.ID != b.Borrowed {
			t.roll(d)
		}
	}
	b.Resting, b.Borrowed = b.Borrowed, 0
}

// Flip the physical face even if the die has two sides with the same
// value. This is an intentional change to the roll, not a new die.
func (t *Resolver) ability(id ID) {
	b := t.Combat
	b.AbilityUses++
	at := slices.IndexFunc(b.Rolled, func(r result) bool { return r.ID == id })
	r := &b.Rolled[at]
	r.Face = t.Pack.AbilityFor(t.Class).NextFace(r.Face)
	t.Emit(Event{Kind: "ability", Source: id, Amount: r.Value(t.Pack)})
}
