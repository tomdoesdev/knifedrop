package fight

import (
	core "knifedrop/content"
	"knifedrop/engine/player"
)

// A reaction is bound to a single listener. The content registry can choose
// its operation, but only this resolver can read the target or change state.
type reaction struct {
	t  *Resolver
	at *trigger
	id ID
}

// Numeric hooks adjust the running value. The caller records the actual
// change, including the portion that a previous listener already prevented.
func (r reaction) Increase(req core.Request) error {
	r.at.amount += req.Amount
	return nil
}

func (r reaction) Prevent(core.Request) error {
	r.at.amount = 0
	return nil
}

// A reactive hit shares protection and damage accounting with a direct
// hit, without starting another round of on-hit reactions.
func (r reaction) Hit(req core.Request) error {
	if r.at.target.HP > 0 {
		r.t.hit(r.at.target, r.id, player.Base(r.id, "reaction", req.Amount), r.at.parent)
	}
	return nil
}

func (r reaction) Block(req core.Request) error {
	r.t.block(r.id, req.Amount, r.at.parent)
	return nil
}

// Report only the recovery the hero actually receives.
func (r reaction) Heal(req core.Request) error {
	sum := player.Base(r.id, "heal", req.Amount)
	sum.Limit(r.t.Hero.MaxHP-r.t.Hero.HP, "missing health")
	r.t.Hero.HP += sum.Total()
	r.t.Emit(Event{Kind: "heal", Source: r.id, Parts: sum, Amount: sum.Total(), Parent: r.at.parent})
	return nil
}

func (r reaction) Grant(req core.Request) error {
	r.t.grant(r.id, req, r.at.parent)
	return nil
}

// Removal can itself run authored effects. Their errors must reach the
// outer transaction so it can discard the entire attempted play.
func (r reaction) Cleanse(req core.Request) error {
	return r.t.cure(req.Condition, r.id, r.at.parent)
}
