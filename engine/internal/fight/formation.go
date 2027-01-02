package fight

import (
	core "knifedrop/content"
	"knifedrop/engine/internal/fight/state"
	"knifedrop/engine/player"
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
func (t *Resolver) disrupt(at trigger, c core.Card) error {
	e := t.Combat.Foe(at.foe)
	if c.Dispel {
		t.dispel(e, at.parent)
	}
	if c.Interrupt && t.allows(e, "interrupt") {
		return t.stop(at, e, you, at.card.ID, "interrupt")
	}
	t.delay(e, at.card.ID, c.Delay, at.parent)
	return nil
}

// Each of these does nothing to an enemy that doesn't allow it. A delay waits
// for the next move if there's none to put off now.
func (t *Resolver) allows(e *foe, op string) bool {
	switch op {
	case "dispel":
		return e.Guard.Removable
	case "interrupt":
		return e.Intent(t.Pack).Preventable && e.Preparing()
	case "delay":
		return !e.Preparing() || !e.Intent(t.Pack).Steady
	}
	return true
}

func (t *Resolver) dispel(e *foe, parent int) {
	if e != nil && t.allows(e, "dispel") {
		t.release(e, parent)
	}
}

func (t *Resolver) delay(e *foe, source ID, n, parent int) {
	if e == nil || n <= 0 || !t.allows(e, "delay") {
		return
	}
	kind := "delay"
	if e.Preparing() {
		e.Due += n
	} else {
		kind = "wait" // nobody knows yet if the next move can be delayed
		e.Late += n
	}
	t.Emit(Event{Kind: kind, Source: source, Target: e.ID, Amount: n, Parent: parent})
}

// Witnesses are who hears that a move was stopped: the side behind that, and the
// enemy itself.
func witnesses(by, enemy ID) []ID {
	if by == you {
		return []ID{you, enemy}
	}
	return []ID{enemy}
}

// Stop ends a move before it lands. The enemy has no move until the action is over, so nothing
// can stop the next one before then.
func (t *Resolver) stop(at trigger, e *foe, by, source ID, kind string) error {
	release := e.Intent(t.Pack).Releases
	t.Preview.cancel(e)
	e.Finish()
	e.Setback = t.Pack.Rules.Broken
	at.foe = e.ID
	at.parent = t.Emit(Event{Kind: kind, Parent: at.parent, Source: source, Target: e.ID})
	if release {
		t.release(e, at.parent)
	}
	at.when, at.amount = "broken", 0
	for _, side := range witnesses(by, at.foe) {
		at.self = side
		if err := t.react(at); err != nil {
			return err
		}
	}
	return nil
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
