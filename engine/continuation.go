package engine

import (
	"slices"

	"knifedrop/engine/internal/core"
)

// pending is the continuation for a keep-one effect. The remaining grant
// is data. The interpreter that authored the card can already be gone.
type pending struct {
	Source ID
	Cards  []copyID
	Block  int
}

// Finish deterministic effects first. A lethal play ends immediately and
// cannot open another decision or smuggle a temporary die into the run.
func (t *transaction) follow(source ID, c core.Card) {
	if t.Combat == nil {
		return
	}
	if !t.preview {
		t.addDice(source, c.ExtraDice)
	}
	if len(c.Reveal) == 0 {
		return
	}
	t.Decision = Pick
	if t.preview {
		return
	}
	pick := &pending{Source: source, Block: c.ThenBlock}
	for range 3 {
		key := c.Reveal[t.Offers.index(len(c.Reveal))]
		pick.Cards = append(pick.Cards, t.copy(key))
	}
	t.Combat.Pending = pick
	t.emit(Event{Kind: "reveal", Source: source})
}

// These extra dice use the first owned kind. Their identities belong to
// this combat only. A fresh face is hidden until the roll actually happens.
func (t *transaction) addDice(source ID, n int) {
	for range n {
		d := t.copy(t.Hero.Dice[0].Key)
		t.Combat.Pool = append(t.Combat.Pool, d)
		t.roll(d)
		t.emit(Event{Kind: "roll", Source: source, Target: d.ID})
	}
}

func (t *transaction) keep(id ID) {
	b := t.Combat
	p := b.Pending
	at := slices.IndexFunc(p.Cards, func(c copyID) bool { return c.ID == id })
	b.Hand = append(b.Hand, p.Cards[at])
	b.Pending = nil
	t.Decision = Fight
	t.emit(Event{Kind: "kept", Source: p.Source, Target: id})
	if p.Block > 0 {
		t.block(p.Source, p.Block)
	}
}
