package fight

import (
	"fmt"
	"slices"

	core "knifedrop/content"
	"knifedrop/engine/internal/fight/state"
)

// Trigger values travel down a call chain. A response never becomes a
// second direct hit simply because its effect also deals damage.
type trigger struct {
	when           string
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
		req, err := t.Pack.Operation(l.effect, at.amount)
		if err != nil {
			return 0, fmt.Errorf("%s from #%d: %w", at.when, l.id, err)
		}
		req.Amount *= l.stacks
		at.amount = t.apply(at, l.id, req)
	}
	return at.amount, nil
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
			t.hit(at.target, id, r.Amount, at.parent)
		}
	case "block":
		t.block(id, r.Amount, at.parent)
	case "heal":
		n := min(r.Amount, t.maxHP()-t.Hero.HP)
		t.Hero.HP += n
		t.Emit(Event{Kind: "heal", Source: id, Amount: n, Parent: at.parent})
	case "aura":
		t.grant(id, r, at.parent)
	case "cleanse":
		t.remove(r.Condition, id, at.parent)
	}
	return at.amount
}

func (t *Resolver) maxHP() int { return t.Pack.Classes[t.Class].Health }

// A renewal extends the clock and stacks the existing grant. A new grant
// after a cure receives a new ID, so the old listener cannot be revived.
func (t *Resolver) grant(source ID, r core.Request, parent int) {
	b := t.Combat
	i := slices.IndexFunc(b.Auras, func(a state.Aura) bool { return a.Key == r.Condition })
	if i < 0 {
		i = len(b.Auras)
		b.Auras = append(b.Auras, state.Aura{Copy: t.Copy(r.Condition)})
	}
	a := &b.Auras[i]
	a.Stacks += max(1, r.Amount)
	a.Turns = t.Pack.Auras[r.Condition].Turns
	t.Emit(Event{Kind: "aura", Source: source, Target: a.ID, Amount: a.Stacks, Parent: parent})
}

func (t *Resolver) remove(key string, id ID, parent int) {
	b := t.Combat
	b.Auras = slices.DeleteFunc(b.Auras, func(a state.Aura) bool { return a.Key == key })
	t.Emit(Event{Kind: "cleanse", Source: id, Parent: parent})
}

// Expire the old copy before dispatch. A renewal from the expiry hook
// creates a new copy which gets its full duration.
func (t *Resolver) tick() error {
	b := t.Combat
	for i := range b.Auras {
		b.Auras[i].Turns--
	}
	for _, a := range slices.Clone(b.Auras) {
		if a.Turns > 0 || !t.active(a.ID) {
			continue
		}
		if err := t.expire(a); err != nil {
			return err
		}
	}
	return nil
}
func (t *Resolver) expire(a state.Aura) error {
	t.remove(a.Key, a.ID, 0)
	var listeners []listener
	for _, e := range t.Pack.Auras[a.Key].Effects {
		if e.When == "expire" {
			listeners = append(listeners, listener{a.ID, e, a.Stacks, false})
		}
	}
	_, err := t.dispatch(trigger{when: "expire"}, listeners)
	return err
}
