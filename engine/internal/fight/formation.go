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
// an active link does neither. A steady move can be stopped, but not put
// off. A move can also release its own link on break.
func (t *Resolver) disrupt(at trigger, c core.Card) {
	e := t.Combat.Foe(at.foe)
	if c.Dispel {
		t.dispel(e, at.parent)
	}
	if c.Interrupt && t.interrupt(e, at.card.ID, at.parent) {
		return
	}
	t.delay(e, at.card.ID, c.Delay, at.parent)
}

// Each of these does nothing to an enemy that doesn't allow it. An effect
// can also reach you, and you have no move to get in the way of.
func (t *Resolver) allows(e *foe, op string) bool {
	switch op {
	case "dispel":
		return e.Guard.Removable
	case "interrupt":
		return e.Plan(t.Pack).Preventable && !e.Landing()
	}
	return !e.Ahead(t.Pack).Steady
}

func (t *Resolver) dispel(e *foe, parent int) {
	if e != nil && t.allows(e, "dispel") {
		t.release(e, parent)
	}
}

func (t *Resolver) interrupt(e *foe, source ID, parent int) bool {
	if e == nil || !t.allows(e, "interrupt") {
		return false
	}
	t.cancel(e, source, parent, "interrupt")
	return true
}

func (t *Resolver) delay(e *foe, source ID, n, parent int) {
	if e == nil || n <= 0 || !t.allows(e, "delay") {
		return
	}
	if e.Landing() {
		e.Late += n
	} else {
		e.Due += n
	}
	t.Emit(Event{Kind: "delay", Source: source, Target: e.ID, Amount: n, Parent: parent})
}

func (t *Resolver) cancel(e *foe, id ID, parent int, kind string) int {
	release := e.Plan(t.Pack).Releases
	e.Advance(t.Pack)
	e.Due += t.Pack.Rules.Broken
	cause := t.Emit(Event{Kind: kind, Parent: parent, Source: id, Target: e.ID})
	if release {
		t.release(e, cause)
	}
	return cause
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

func (t *Resolver) summon(source ID, key string, parent int) {
	b := t.Combat
	i := slices.IndexFunc(b.Foes, func(e foe) bool { return e.HP == 0 })
	if i < 0 && len(b.Foes) >= core.MaxFoes {
		return
	}
	e := t.newcomer(key)
	for i := range e.Auras {
		e.Auras[i].Fresh = true // this turn is nearly over, and isn't one of its own
	}
	if i < 0 {
		b.Foes = append(b.Foes, e)
	} else {
		b.Foes[i] = e
	}
	t.Emit(Event{Kind: "summon", Source: source, Target: e.ID, Parent: parent})
}
