package engine

import "slices"

// One class action per turn, a loan against the next roll, and one redraw
// per fight solve distinct problems. The selected roll has its own ID.
func (o *options) luck(b *battle) {
	if !b.UsedAbility {
		for _, r := range b.Rolled {
			o.add(Command{Action: "ability", Roll: r.ID})
		}
	}
	if !b.Borrowed {
		o.add(Command{Action: "borrow"})
	}
	if !b.Redrawn {
		o.redraws(b.Hand)
	}
}

// With a five-card hand all subsets fit comfortably. Store IDs in hand
// order so selecting the same copies in another order is still one move.
func (o *options) redraws(hand []copyID) {
	for mask := 1; mask < 1<<len(hand); mask++ {
		c := Command{Action: "redraw"}
		for i, x := range hand {
			if mask&(1<<i) != 0 {
				c.Redraw[i] = x.ID
			}
		}
		o.add(c)
	}
}
func (t *transaction) redraw(c Command) {
	b := t.Combat
	b.Redrawn = true
	if t.preview {
		return
	}
	kept := b.Hand[:0]
	n := 0
	for i, card := range b.Hand {
		if c.Redraw[i] != 0 {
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
	t.emit(Event{Kind: "redraw"})
}

// A loan rerolls one owned die without replacing it. Sit that die out
// next turn, then discharge the debt. Extra combat dice are independent.
func (t *transaction) borrow() {
	b := t.Combat
	b.Borrowed = true
	if t.preview {
		return
	}
	t.roll(t.Hero.Dice[0])
	t.emit(Event{Kind: "borrow", Target: b.Rolled[len(b.Rolled)-1].ID})
}
func (t *transaction) rollTurn() {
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
func (t *transaction) ability(id ID) {
	b := t.Combat
	b.UsedAbility = true
	at := slices.IndexFunc(b.Rolled, func(r Roll) bool { return r.ID == id })
	r := &b.Rolled[at]
	i := slices.IndexFunc(b.Pool, func(d copyID) bool { return d.ID == r.Die })
	d := t.pack.Dice[b.Pool[i].Key]
	switch t.pack.Abilities[t.pack.Classes[t.start.Class].Ability].Action {
	case "flip":
		r.Face = 7 - r.Face
	}
	r.Value = d.Faces[r.Face-1]
	t.emit(Event{Kind: "ability", Source: id, Amount: r.Value})
}
