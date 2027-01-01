package fight

import (
	"cmp"
	"slices"

	core "knifedrop/content"
)

// Finish deterministic effects first. A lethal play ends immediately and
// cannot open another decision or smuggle a temporary die into the run.
func (t *Resolver) follow(card copyID, c core.Card) error {
	if t.over() {
		return nil
	}
	if err := t.addDice(extra{source: card.ID, n: c.ExtraDice}); err != nil || t.over() {
		return err
	}
	t.putAway(card, c)
	if len(c.Reveal) == 0 {
		return nil
	}
	t.Wait(true)
	t.Disclose(func() { t.offer(card.ID, c) })
	return nil
}

func (t *Resolver) offer(source ID, c core.Card) {
	pick := &pending{Source: source, Block: c.ThenBlock}
	for range t.Pack.Rules.Reveal {
		key := c.Reveal[t.Offers.Index(len(c.Reveal))]
		pick.Cards = append(pick.Cards, t.Copy(key))
	}
	t.Combat.Pending = pick
	t.Emit(Event{Kind: "reveal", Source: source})
}

// Extra dice are like your first one unless the effect names a kind. Without
// a number of turns, they stay for the fight.
type extra struct {
	source   ID
	n, turns int
	kind     string
	parent   int
}

// Their identities belong to this combat only. A fresh face is hidden until
// the roll actually happens. There's only so much room for dice.
func (t *Resolver) addDice(x extra) error {
	b := t.Combat
	for n := x.n; n > 0 && len(b.Pool) < t.Pack.Rules.MaxDice; n-- {
		d := t.Copy(cmp.Or(x.kind, t.Hero.Dice[0].Key))
		b.Lend(d, x.turns) // a forecast knows if it's there for next turn
		if err := t.rollNow(d, x); err != nil || t.over() {
			return err
		}
	}
	return nil
}

// Once your turn is over, the die waits and rolls with the others.
func (t *Resolver) rollNow(d copyID, x extra) error {
	if t.Combat.Ended {
		t.Emit(Event{Kind: "later", Source: x.source, Target: d.ID, Amount: 1, Parent: x.parent})
		return nil
	}
	parent := x.parent
	t.hide(func() {
		t.roll(d)
		parent = t.Emit(Event{Kind: "roll", Source: x.source, Target: t.Combat.Rolled[len(t.Combat.Rolled)-1].ID, Parent: x.parent})
	})
	return t.rolled(d, parent)
}

// What you draw once your turn is over waits for the next one. Otherwise
// you'd discard it again before you could play it.
func (t *Resolver) drawCards(source ID, n, parent int) {
	if t.Combat.Ended {
		t.owed += n
		t.Emit(Event{Kind: "later", Source: source, Amount: n, Parent: parent})
		return
	}
	t.hide(func() {
		if drew := t.drawUpTo(n); drew > 0 {
			t.Emit(Event{Kind: "draw", Source: source, Amount: drew, Parent: parent})
		}
	})
}

func (t *Resolver) Keep(id ID) {
	b := t.Combat
	p := b.Pending
	at := slices.IndexFunc(p.Cards, func(c copyID) bool { return c.ID == id })
	pile := &b.Hand
	if len(b.Hand) >= t.Pack.Rules.MaxHand {
		pile = &b.Discard // the same play has filled your hand
	}
	*pile = append(*pile, p.Cards[at])
	b.Pending = nil
	t.Wait(false)
	kept := t.Emit(Event{Kind: "kept", Source: p.Source, Target: id})
	if p.Block > 0 {
		t.block(p.Source, you, p.Block, kept)
	}
}
