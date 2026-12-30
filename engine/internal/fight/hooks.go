package fight

import (
	"fmt"
	"slices"

	core "knifedrop/content"
	"knifedrop/engine/internal/fight/state"
	"knifedrop/engine/player"
)

// Trigger values travel down a call chain. A response never becomes a
// second direct hit simply because its effect also deals damage.
type trigger struct {
	when           string
	parts          *player.Sum
	rank           int
	amount, parent int
	target         *foe
	card           copyID
	dice           []result
}

type listener struct {
	id        ID
	effect    core.Effect
	stacks    int
	temporary bool
}

// Freeze the audience before applying the first effect. Card and payment
// order come first, then owned gear, active conditions and the enemy team.
func (t *Resolver) listeners(at trigger) []listener {
	list := audience{when: at.when}
	collect := list.collect
	collect(at.card.ID, t.Pack.Cards[at.card.Key].Effects, 1, false)
	for _, r := range at.dice {
		collect(r.Die.ID, t.Pack.Dice[r.Die.Key].Effects, 1, false)
	}
	for _, g := range t.Hero.Gear {
		collect(g.ID, t.Pack.Gear[g.Key].Effects, 1, false)
	}
	for _, a := range t.Combat.Auras {
		collect(a.ID, t.Pack.Auras[a.Key].Effects, a.Stacks, true)
	}
	for _, e := range t.Combat.Foes {
		if e.HP > 0 {
			collect(e.ID, t.Pack.Enemies[e.Key].Effects, 1, false)
		}
	}
	return list.listeners
}

type audience struct {
	when      string
	listeners []listener
}

func (a *audience) collect(id ID, defs []core.Effect, count int, temporary bool) {
	for _, e := range defs {
		if e.When == a.when {
			a.listeners = append(a.listeners, listener{id, e, count, temporary})
		}
	}
}

// Each listener receives the running total. Refresh and removal may change
// the next audience, but never insert a response into this one.
func (t *Resolver) react(at trigger) (int, error) {
	return t.dispatch(at, t.listeners(at))
}
func (t *Resolver) dispatch(at trigger, list []listener) (int, error) {
	for _, l := range list {
		if l.temporary && !t.active(l.id) {
			continue
		}
		if err := t.respondTo(&at, l); err != nil {
			return 0, err
		}
	}
	return at.amount, nil
}

// Cap the whole causal chain, including recursive removal hooks. A malformed
// pack aborts the transaction instead of locking up the client.
func (t *Resolver) respondTo(at *trigger, l listener) error {
	t.reactions++
	if t.reactions > 256 {
		return fmt.Errorf("too many reactions at %s from #%d", at.when, l.id)
	}
	req, err := t.Pack.Operation(l.effect, at.amount)
	if err != nil {
		return fmt.Errorf("%s from #%d: %w", at.when, l.id, err)
	}
	if core.ActionOf(req.Op).Targeted && at.target == nil {
		return fmt.Errorf("%s from #%d needs a target", req.Op, l.id)
	}
	req.Amount *= l.stacks
	if req.Op == "cleanse" {
		return t.cure(req.Condition, l.id, at.parent)
	}
	before := at.amount
	at.amount = t.apply(*at, l.id, req)
	if at.parts != nil {
		at.parts.Add(l.id, l.effect.When, at.amount-before)
	}
	return nil
}
func (t *Resolver) active(id ID) bool {
	return slices.ContainsFunc(t.Combat.Auras, func(a state.Aura) bool { return a.ID == id })
}

// The operation table has already validated the hook kind and target.
func (t *Resolver) apply(at trigger, id ID, r core.Request) int {
	switch r.Op {
	case "add":
		return at.amount + r.Amount
	case "stop":
		return 0
	case "damage":
		if at.target != nil && at.target.HP > 0 {
			t.hit(at.target, id, player.Base(id, "reaction", r.Amount), at.parent)
		}
	case "block":
		t.block(id, r.Amount, at.parent)
	case "heal":
		sum := player.Base(id, "heal", r.Amount)
		sum.Limit(t.maxHP()-t.Hero.HP, "missing health")
		t.Hero.HP += sum.Total()
		t.Emit(Event{Kind: "heal", Source: id, Parts: sum, Amount: sum.Total(), Parent: at.parent})
	case "aura":
		t.grant(id, r, at.parent)
	}
	return at.amount
}

func (t *Resolver) maxHP() int { return t.Hero.MaxHP }

// A renewal extends the clock and stacks the existing grant. A new grant
// after a cure receives a new ID, so the old listener cannot be revived.
func (t *Resolver) grant(source ID, r core.Request, parent int) {
	b := t.Combat
	i := slices.IndexFunc(b.Auras, func(a state.Aura) bool { return a.Key == r.Condition && !t.ending[a.ID] })
	if i < 0 {
		i = len(b.Auras)
		b.Auras = append(b.Auras, state.Aura{Copy: t.Copy(r.Condition)})
	}
	a := &b.Auras[i]
	a.Stacks += max(1, r.Amount)
	a.Turns = t.Pack.Auras[r.Condition].Turns
	t.Emit(Event{Kind: "aura", Source: source, Target: a.ID, Amount: a.Stacks, Parent: parent})
}
