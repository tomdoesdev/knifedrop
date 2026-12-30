package fight

import (
	"slices"
)

type Redraw [5]ID

func (c Redraw) Apply(t *Resolver) error {
	b := t.Combat
	b.Redrawn = true
	t.Disclose(func() { t.replaceCards(c) })
	return nil
}

func (t *Resolver) replaceCards(c Redraw) {
	b := t.Combat
	kept := b.Hand[:0]
	n := 0
	for i, card := range b.Hand {
		if c[i] != 0 {
			b.Discard = append(b.Discard, card)
			n++
			continue
		}
		kept = append(kept, card)
	}
	b.Hand = kept
	for range n {
		t.draw()
	}
	t.Emit(Event{Kind: "redraw"})
}

// A loan rerolls one owned die without replacing it. Sit that die out
// next turn, then discharge the debt. Extra combat dice are independent.
func (t *Resolver) borrow() {
	b := t.Combat
	b.Borrowed = true
	t.Disclose(func() {
		t.roll(t.Hero.Dice[0])
		t.Emit(Event{Kind: "borrow", Target: b.Rolled[len(b.Rolled)-1].ID})
	})
}

func (t *Resolver) rollTurn() {
	b := t.Combat
	b.UsedAbility = false
	b.Rolled = nil
	for _, d := range b.Pool {
		if !b.Borrowed || d.ID != t.Hero.Dice[0].ID {
			t.roll(d)
		}
	}
	b.Borrowed = false
}

// Flip the physical face even if the die has two sides with the same
// value. This is an intentional change to the roll, not a new die.
func (t *Resolver) ability(id ID) {
	b := t.Combat
	b.UsedAbility = true
	at := slices.IndexFunc(b.Rolled, func(r result) bool { return r.ID == id })
	r := &b.Rolled[at]
	switch t.Pack.Abilities[t.Pack.Classes[t.Class].Ability].Action {
	case "flip":
		r.Face = 7 - r.Face
	case "rotate":
		r.Face = r.Face%6 + 1
	}
	t.Emit(Event{Kind: "ability", Source: id, Amount: r.Value(t.Pack)})
}
