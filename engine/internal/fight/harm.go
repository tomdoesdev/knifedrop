package fight

import (
	"slices"

	"knifedrop/engine/internal/fight/state"
	"knifedrop/engine/player"
)

// A wound is health about to be lost. By is the side behind it. Counts says that it works towards
// breaking the move of the enemy that loses it.
type wound struct {
	kind       string
	by         ID
	source, to ID
	parts      player.Sum
	counts     bool
}

func (t *Resolver) health(id ID) (hp *int, full int) {
	if e := t.Combat.Foe(id); e != nil {
		return &e.HP, t.Pack.Enemies[e.Key].HP
	}
	return &t.Hero.HP, t.Hero.MaxHP
}

func (t *Resolver) shields(id ID) (block, lasting *int) {
	if e := t.Combat.Foe(id); e != nil {
		return &e.Block, &e.Lasting
	}
	return &t.Combat.Block, &t.Combat.Lasting
}

func (t *Resolver) lasting(id ID) *int {
	_, n := t.shields(id)
	return n
}

func (t *Resolver) block(source, to ID, n, parent int) {
	parts := player.Base(source, "block", n)
	b, _ := t.shields(to)
	*b += n
	t.Emit(Event{Kind: "block", Parent: parent, Source: source, Target: to, Amount: n, Parts: parts})
}

// Anything that deals damage meets a guard, then block, then block that
// lasts. It gives the step that showed it, for whatever follows.
func (t *Resolver) hit(at trigger, w wound) (int, error) {
	t.protect(w.to, &w.parts)
	block, lasting := t.shields(w.to)
	a, b := state.Absorb(max(0, w.parts.Total()), block, lasting)
	w.parts.Add(0, "block", -a)
	w.parts.Add(0, "lasting block", -b)
	w.kind, w.counts = "hit", !t.spent[w.to]
	if w.to == you {
		w.kind = "hurt"
	}
	return t.wound(at, w)
}

// Wound is the only way that anyone loses health. Report it first, and then
// what follows from it: a death, or a broken move and a cry of pain.
func (t *Resolver) wound(at trigger, w wound) (int, error) {
	hp, _ := t.health(w.to)
	w.parts.Limit(*hp, "remaining health")
	loss := w.parts.Total()
	*hp -= loss
	if *hp == 0 && t.spared(w.to) {
		*hp = 1
	}
	e := t.Combat.Foe(w.to)
	t.record(w, at.foe, loss)
	at.parent = t.Emit(Event{Kind: w.kind, Parent: at.parent, Source: w.source, Target: w.to, Amount: loss, Parts: w.parts})
	if *hp == 0 {
		return at.parent, t.fall(at, w.to)
	}
	if err := t.broke(at, w, e); err != nil {
		return at.parent, err
	}
	if w.to == you && w.by != you {
		at.foe = w.by // answer whoever did it, and not the enemy you were aiming at
	}
	return at.parent, t.cry(at, w.to, loss)
}

// Record what a wound means besides the health.
func (t *Resolver) record(w wound, foe ID, loss int) {
	if e := t.Combat.Foe(w.to); e != nil {
		if w.counts && !e.Landing() {
			e.Taken += loss
		}
		return
	}
	if t.Hero.HP == 0 {
		t.blame(w.by, foe)
	}
}

// The defeat screen shows who did it. Your own effect can, so then it's the
// enemy you were facing.
func (t *Resolver) blame(ids ...ID) {
	for _, id := range append(ids, t.Combat.Foes[0].ID) {
		if e := t.Combat.Foe(id); e != nil {
			t.LastEnemy = t.Pack.Enemies[e.Key].Art
			return
		}
	}
}

func (t *Resolver) cry(at trigger, id ID, loss int) error {
	if loss == 0 || t.over() || !t.alive(id) {
		return nil
	}
	at.when, at.self, at.amount = "hurt", id, loss
	return t.react(at)
}

// Only the side that broke a move hears about it, and the enemy itself.
func (t *Resolver) broke(at trigger, w wound, e *foe) error {
	if e == nil || !e.Broken(t.Pack) {
		return nil
	}
	at.foe = e.ID
	at.parent = t.cancel(e, w.source, at.parent, "break")
	if t.stopped != nil {
		t.stopped[at.foe] = true
	}
	at.when, at.amount = "broken", 0
	hears := []ID{you, at.foe}
	if w.by != you {
		hears = hears[1:]
	}
	for _, side := range hears {
		at.self = side
		if err := t.react(at); err != nil {
			return err
		}
	}
	return nil
}

// The fight ends as soon as the player or the last enemy falls. Nothing that
// either of them has can happen after that.
func (t *Resolver) fall(at trigger, id ID) error {
	if id != you {
		t.unlink(id, at.parent)
	}
	t.settle()
	at.foe, at.self, at.amount = id, id, 0
	for _, when := range []string{"died", "fallen"} {
		at.when = when
		if err := t.react(at); err != nil {
			return err
		}
	}
	return t.bury(id, at.parent)
}

// The dead keep nothing. What they gave ends with them only if it says so.
func (t *Resolver) bury(id ID, parent int) error {
	if list := t.auras(id); list != nil {
		*list = nil
	}
	return t.orphans(id, parent)
}

// Settle reports the outcome once, leaving progression and the disposal of
// the combat-only pool to the run.
func (t *Resolver) settle() {
	if t.Hero.HP <= 0 {
		t.Finish(false)
		return
	}
	if !slices.ContainsFunc(t.Combat.Foes, func(f foe) bool { return f.HP > 0 }) {
		t.Finish(true)
	}
}
