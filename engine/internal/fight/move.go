package fight

import (
	core "knifedrop/content"
	"knifedrop/engine/internal/fight/state"
	"knifedrop/engine/player"
)

// Act is an enemy's turn: one step closer to its move, or the move itself.
func (t *Resolver) act(e *foe) error {
	if e.Due > 1 {
		e.Due--
		e.Told = nil // that was about landing now
		t.Emit(Event{Kind: "countdown", Source: e.ID})
		return nil
	}
	return t.perform(e)
}

// Perform does all the parts of a move in order. Once it has begun, only the
// death of the enemy or the end of the fight cuts it short. The enemy goes on
// to its next move after that, so that everyone sees this one until it's over.
func (t *Resolver) perform(e *foe) error {
	m, id := e.Plan(t.Pack), e.ID
	e.Due = 0
	parent := 0
	if len(m.Parts) > 0 {
		parent = t.Emit(Event{Kind: "act", Source: id, Name: m.Name})
	}
	for _, x := range m.All() {
		if err := t.part(id, x, parent); err != nil {
			return err
		}
	}
	if !t.over() {
		t.Combat.Foe(id).Advance(t.Pack)
	}
	return nil
}

func (t *Resolver) part(id ID, x core.Part, parent int) error {
	switch {
	case t.over() || !t.alive(id):
		return nil
	case x.IsEffect():
		at := trigger{when: "move", foe: id, parent: parent}
		return t.dispatch(at, []listener{{id: id, owner: id, source: id, by: id, effect: x.Does(), stacks: 1}})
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

// Guard protects whoever stands at a rank now, and follows them from then on.
func (t *Resolver) guard(id ID, x core.Part, parent int) {
	if x.Guard > len(t.Combat.Foes) {
		return
	}
	other := t.Combat.Foes[x.Guard-1]
	if other.HP == 0 || other.ID == id {
		return
	}
	t.Combat.Foe(id).Guard = state.Link{Target: other.ID, Percent: x.Protection, Turns: x.Duration, Removable: x.Removable}
	t.Emit(Event{Kind: "guard", Source: id, Target: other.ID, Amount: x.Protection, Parent: parent})
}
