package fight

import (
	core "knifedrop/content"
	"knifedrop/engine/internal/fight/state"
	"knifedrop/engine/player"
	"slices"
)

// Several links can coexist. Use the strongest live one for a hit and
// leave a point of damage possible even against a very strong guard.
func (t *Resolver) protect(target ID, parts *player.Sum) {
	var defender ID
	reduction := 0
	for _, e := range t.Combat.Foes {
		if e.HP > 0 && e.Guard.Target == target && e.Guard.Percent > reduction {
			defender, reduction = e.ID, e.Guard.Percent
		}
	}
	parts.Add(defender, "guard", -parts.Total()*reduction/100)
}

// A stun cancels a cast, a delay keeps its damage progress, and dispelling
// an active link does neither. A move can also release its own link on break.
func (t *Resolver) disrupt(at trigger, c core.Card) {
	e := at.target
	if c.Dispel && e.Guard.Removable {
		t.release(e, at.parent)
	}
	if c.Interrupt && e.Plan(t.Pack).Preventable {
		t.cancel(e, at.card.ID, at.parent, "interrupt")
		return
	}
	if c.Delay > 0 {
		e.Due += c.Delay
		t.Emit(Event{Kind: "delay", Source: at.card.ID, Target: e.ID, Amount: c.Delay, Parent: at.parent})
	}
}

func (t *Resolver) cancel(e *foe, id ID, parent int, kind string) {
	release := e.Plan(t.Pack).Releases
	t.Broke = true
	e.Advance(t.Pack)
	e.Due++
	cause := t.Emit(Event{Kind: kind, Parent: parent, Source: id, Target: e.ID})
	if release {
		t.release(e, cause)
	}
}

func (t *Resolver) release(e *foe, parent int) {
	target := e.Guard.Target
	if target == 0 {
		return
	}
	e.Guard = state.Link{}
	t.Emit(Event{Kind: "unguard", Source: e.ID, Target: target, Parent: parent})
}
func (t *Resolver) unlink(dead ID, parent int) {
	for i, e := range t.Combat.Foes {
		if e.ID == dead || e.Guard.Target == dead {
			t.release(&t.Combat.Foes[i], parent)
		}
	}
}
func (t *Resolver) ageGuards() {
	for i := range t.Combat.Foes {
		e := &t.Combat.Foes[i]
		if e.Guard.Turns > 0 {
			e.Guard.Turns--
			if e.Guard.Turns == 0 {
				t.release(e, 0)
			}
		}
	}
}

func (t *Resolver) support(e *foe, m core.Move) {
	switch {
	case m.Heal > 0:
		parts := player.Base(e.ID, "heal", m.Heal)
		parts.Limit(t.Pack.Enemies[e.Key].HP-e.HP, "missing health")
		e.HP += parts.Total()
		t.Emit(Event{Kind: "heal", Source: e.ID, Target: e.ID, Amount: parts.Total(), Parts: parts})
	case m.Summon != "":
		t.summon(e.ID, m.Summon)
	case m.Guard <= len(t.Combat.Foes):
		other := t.Combat.Foes[m.Guard-1]
		if other.HP == 0 || other.ID == e.ID {
			return
		}
		e.Guard = state.Link{Target: other.ID, Percent: m.Protection, Turns: m.Duration, Removable: m.Removable}
		t.Emit(Event{Kind: "guard", Source: e.ID, Target: other.ID, Amount: m.Protection})
	}
}

func (t *Resolver) summon(source ID, key string) {
	b := t.Combat
	i := slices.IndexFunc(b.Foes, func(e foe) bool { return e.HP == 0 })
	if i < 0 && len(b.Foes) >= 6 {
		return
	}
	d := t.Pack.Enemies[key]
	e := foe{Copy: t.Copy(key), HP: d.HP, Due: t.Pack.Moves[d.Moves[0]].Turns}
	if i < 0 {
		b.Foes = append(b.Foes, e)
	} else {
		b.Foes[i] = e
	}
	t.Emit(Event{Kind: "summon", Source: source, Target: e.ID})
}
