package fight

import (
	"slices"

	core "knifedrop/content"
	"knifedrop/engine/internal/fight/state"
	"knifedrop/engine/player"
)

// Act is an enemy's turn: one step closer to its move, or the move itself.
func (t *Resolver) act(e *foe) error {
	if e.Undecided { // only in a forecast
		if e.Setback == 0 {
			t.Preview.open() // its next move could already land
		}
		return nil
	}
	if e.Due > 1 {
		e.Due--
		e.Told = nil // that was about landing now
		t.Emit(Event{Kind: "countdown", Source: e.ID})
		return nil
	}
	return t.perform(e)
}

// Perform does all the parts of a move in order. Once it has begun, only the
// death of the enemy or the end of the fight cuts it short. Everyone sees this
// move until it's over.
func (t *Resolver) perform(e *foe) error {
	m, id := e.Intent(t.Pack), e.ID
	from := origin{"moves", e.Moving(t.Pack)}
	e.Due = 0
	t.warning.hear(id)
	parent := 0
	if len(m.Parts) > 0 {
		parent = t.Emit(Event{Kind: "act", Source: id, Name: m.Name})
	}
	for i, x := range m.All() {
		if err := t.part(effectKey{ID: id, Index: i}, from, x, parent); err != nil {
			return err
		}
	}
	if !t.over() {
		t.Combat.Foe(id).Finish()
	}
	return nil
}

func (t *Resolver) part(key effectKey, from origin, x core.Part, parent int) error {
	id := key.ID
	switch {
	case t.over() || !t.alive(id):
		return nil
	case x.IsEffect():
		at := trigger{when: "move", foe: id, parent: parent}
		return t.dispatch(at, []listener{{effectKey: key, from: from, owner: id, source: id, by: id, effect: x.Does(), stacks: 1}})
	case x.Damage > 0:
		return t.batter(id, x, parent)
	case x.Summon != "":
		t.summon(id, x.Summon, parent)
	default:
		t.guard(id, x, parent)
	}
	return nil
}

// Batter is an enemy's attack, with a windup for every hit.
func (t *Resolver) batter(id ID, x core.Part, parent int) error {
	last := parent
	return t.assault(id, []ID{you}, x.Strikes(), &last, func(victim ID) error {
		if t.over() || !t.alive(id) {
			return nil
		}
		last = t.Emit(Event{Kind: "strike", Source: id, Parent: parent})
		at := trigger{foe: id, parent: last}
		return t.swing(at, id, victim, blow{id, player.Base(id, "strike", x.Damage)})
	})
}

// A pending guard follows a rank. Both the preview and the cast must
// ignore an empty place or a defender pushed into its own target rank.
func (t *Resolver) guardTarget(id ID, rank int) ID {
	if !t.Combat.Stands(rank) || t.rank(id) == rank {
		return 0
	}
	return t.Combat.Foes[rank-1].ID
}

// Guard protects whoever stands at a rank now, and follows them from then on.
func (t *Resolver) guard(id ID, x core.Part, parent int) {
	target := t.guardTarget(id, x.Guard)
	if target == 0 {
		return
	}
	t.Combat.Foe(id).Guard = state.Link{Target: target, Percent: x.Protection, Turns: x.Duration, Removable: x.Removable}
	t.Emit(Event{Kind: "guard", Source: id, Target: target, Amount: x.Protection, Parent: parent})
}

// MoveTargets describes the announced move against the current line. Don't
// run it to find out who it reaches: a heal still targets someone at full
// health, and a later move can land in a different formation.
func (t *Resolver) MoveTargets(id ID, move core.Move) (targets []ID) {
	for _, part := range move.All() {
		for _, target := range t.partTargets(id, part) {
			if !slices.Contains(targets, target) {
				targets = append(targets, target)
			}
		}
	}
	return targets
}

// Only highlight recipients the player can know. Summons have no actor
// yet, and a script can choose its operation only when the move lands.
func (t *Resolver) partTargets(id ID, x core.Part) []ID {
	switch {
	case x.Damage > 0:
		return []ID{you}
	case x.Guard > 0:
		if target := t.guardTarget(id, x.Guard); target != 0 {
			return []ID{target}
		}
	case x.IsEffect() && !t.Pack.Silent(x.Does()):
		return t.effectTargets(id, t.Pack.Meaning(x.Does()))
	}
	return nil
}

// Use the same target selection as a live effect. Drain also heals its
// owner when it has a victim.
func (t *Resolver) effectTargets(id ID, e core.Effect) []ID {
	if e.Script != "" && e.To == "" && e.Rank == 0 {
		return nil
	}
	l := listener{owner: id, by: id, effect: e}
	who := t.reached(trigger{when: "move", foe: id}, l, core.Request{Op: e.Op})
	if e.Op == "drain" && len(who) > 0 {
		who = append(who, id)
	}
	return who
}
