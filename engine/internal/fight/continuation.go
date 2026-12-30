package fight

import (
	"slices"

	core "knifedrop/content"
)

// Finish deterministic effects first. A lethal play ends immediately and
// cannot open another decision or smuggle a temporary die into the run.
func (t *Resolver) follow(source ID, c core.Card) {
	if t.Combat == nil {
		return
	}
	t.Disclose(func() { t.addDice(source, c.ExtraDice) })
	if len(c.Reveal) == 0 {
		return
	}
	t.Wait(true)
	t.Disclose(func() { t.offer(source, c) })
}

func (t *Resolver) offer(source ID, c core.Card) {
	pick := &pending{Source: source, Block: c.ThenBlock}
	for range 3 {
		key := c.Reveal[t.source(&t.Offers, "reveal").Index(len(c.Reveal))]
		pick.Cards = append(pick.Cards, t.Copy(key))
	}
	t.Combat.Pending = pick
	t.Emit(Event{Kind: "reveal", Source: source})
}

// These extra dice use the first owned kind. Their identities belong to
// this combat only. A fresh face is hidden until the roll actually happens.
func (t *Resolver) addDice(source ID, n int) {
	for range n {
		d := t.Copy(t.Hero.Dice[0].Key)
		t.Combat.Pool = append(t.Combat.Pool, d)
		t.roll(d)
		t.Emit(Event{Kind: "roll", Source: source, Target: d.ID})
	}
}

func (t *Resolver) Keep(id ID) {
	b := t.Combat
	p := b.Pending
	at := slices.IndexFunc(p.Cards, func(c copyID) bool { return c.ID == id })
	b.Hand = append(b.Hand, p.Cards[at])
	b.Pending = nil
	t.Wait(false)
	kept := t.Emit(Event{Kind: "kept", Source: p.Source, Target: id})
	if p.Block > 0 {
		t.block(p.Source, p.Block, kept)
	}
}
