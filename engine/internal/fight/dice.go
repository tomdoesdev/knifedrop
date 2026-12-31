package fight

import (
	"knifedrop/engine/internal/luck"
	"slices"
)

type Redraw [5]ID

func (c Redraw) Apply(t *Resolver) error {
	b := t.Combat
	b.Redrawn = true
	t.Disclose(func() { t.replaceCards(c) })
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
	luck.Shuffle(t.source(&t.Draws, "redraw"), b.Draw)
	for range len(back) - other {
		t.draw()
	}
	t.Emit(Event{Kind: "redraw", Amount: len(back)})
}

// A loan rerolls one owned die without replacing it. Sit that die out
// next turn, then discharge the debt. Extra combat dice are independent.
func (t *Resolver) borrow(id ID) {
	b := t.Combat
	b.Borrowed = id
	t.Disclose(func() {
		i := slices.IndexFunc(t.Hero.Dice, func(d copyID) bool { return d.ID == id })
		t.roll(t.Hero.Dice[i])
		t.Emit(Event{Kind: "borrow", Source: id, Target: b.Rolled[len(b.Rolled)-1].ID})
	})
}

func (t *Resolver) rollTurn() {
	b := t.Combat
	if t.Pack.AbilityFor(t.Class).Refresh == "turn" {
		b.AbilityUses = 0
	}
	b.Rolled = nil
	for _, d := range b.Pool {
		if d.ID != b.Borrowed {
			t.roll(d)
		}
	}
	b.Repaying = b.Borrowed != 0
	b.Borrowed = 0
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
