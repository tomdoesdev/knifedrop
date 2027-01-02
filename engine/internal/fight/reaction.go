package fight

import (
	core "knifedrop/content"
	"knifedrop/engine/player"
)

// A reaction is one effect on one character. The content registry can choose
// its operation, but only this resolver can read or change state.
type reaction struct {
	t    *Resolver
	at   trigger
	from listener
	to   ID
}

// A reactive hit shares protection and damage accounting with an attack,
// without starting another round of reactions to an attack.
func (r reaction) Hit(req core.Request) error {
	parts := player.Base(r.from.source, "reaction", req.Amount)
	_, err := r.t.hit(r.at, wound{by: r.from.by, source: r.from.source, to: r.to, parts: parts})
	return err
}

// Losing health isn't a hit. Nothing protects from it, and it never counts
// towards breaking a move.
func (r reaction) Lose(req core.Request) error {
	parts := player.Base(r.from.source, "lose", req.Amount)
	_, err := r.t.wound(r.at, wound{kind: "lose", by: r.from.by, source: r.from.source, to: r.to, parts: parts})
	return err
}

// Drain is a loss that somebody gains from: whoever is behind the effect, so
// the one that gave it if it's an aura. The loss can end the fight or kill them
// first. They only get what was really lost.
func (r reaction) Drain(req core.Request) error {
	hp, _ := r.t.health(r.to)
	req.Amount = min(req.Amount, *hp)
	if err := r.Lose(req); err != nil || !r.t.alive(r.from.by) || r.t.over() {
		return err
	}
	r.to = r.from.by
	return r.Heal(req)
}

func (r reaction) Block(req core.Request) error {
	r.t.block(r.from.source, r.to, req.Amount, r.at.parent)
	return nil
}

func (r reaction) Last(req core.Request) error {
	*r.t.lasting(r.to) += req.Amount
	parts := player.Base(r.from.source, "lasting", req.Amount)
	r.t.Emit(Event{Kind: "lasting", Source: r.from.source, Target: r.to, Amount: req.Amount, Parts: parts, Parent: r.at.parent})
	return nil
}

// Report only the recovery that actually happens.
func (r reaction) Heal(req core.Request) error {
	sum := player.Base(r.from.source, "heal", req.Amount)
	hp, full := r.t.health(r.to)
	sum.Limit(full-*hp, "missing health")
	*hp += sum.Total()
	r.t.Emit(Event{Kind: "heal", Source: r.from.source, Target: r.to, Parts: sum, Amount: sum.Total(), Parent: r.at.parent})
	return nil
}

func (r reaction) Grant(req core.Request) error {
	return r.t.grant(gift{Request: req, to: r.to, giver: r.from.by, source: r.from.source, parent: r.at.parent})
}

// Removal can itself run authored effects. Their errors must reach the
// outer transaction so it can discard the entire attempted play.
func (r reaction) Cleanse(req core.Request) error {
	return r.t.cure(r.to, req, r.from.source, r.at.parent)
}

func (r reaction) Draw(req core.Request) error {
	r.t.drawCards(r.from.source, req.Amount, r.at.parent)
	return nil
}

func (r reaction) Roll(req core.Request) error {
	return r.t.addDice(extra{source: r.from.source, n: req.Amount, turns: req.Turns, kind: req.Die, parent: r.at.parent})
}

func (r reaction) Grow(req core.Request) error {
	r.t.grow(r.from, req, r.at.parent)
	return nil
}

func (r reaction) Delay(req core.Request) error {
	r.t.delay(r.t.Combat.Foe(r.to), r.from.source, req.Amount, r.at.parent)
	return nil
}

func (r reaction) Interrupt(core.Request) error {
	e := r.t.Combat.Foe(r.to)
	if !r.t.allows(e, "interrupt") {
		return nil // an earlier answer got there first
	}
	return r.t.stop(r.at, e, r.from.by, r.from.source, "interrupt")
}

func (r reaction) Push(req core.Request) error {
	return r.t.shove(r.at, r.to, r.from.source, 1, req.Amount)
}

func (r reaction) Pull(req core.Request) error {
	return r.t.shove(r.at, r.to, r.from.source, -1, req.Amount)
}

func (r reaction) Swap(req core.Request) error {
	if !r.t.free(r.to, req.Place) {
		return nil
	}
	return r.t.trade(r.at, r.to, r.from.source, req.Place)
}

func (r reaction) Dispel(core.Request) error {
	r.t.dispel(r.t.Combat.Foe(r.to), r.at.parent)
	return nil
}
