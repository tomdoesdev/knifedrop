package fight

import (
	"slices"

	"knifedrop/engine/internal/fight/state"
)

// Cure selects the copy present at the time of the request. A grant made
// by a removal hook is a different copy and keeps its full lifetime.
func (t *Resolver) cure(key string, source ID, parent int) error {
	for _, a := range t.Combat.Auras {
		if a.Key == key && !t.ending[a.ID] {
			return t.endAura(a, source, parent, "cured")
		}
	}
	return nil
}

// A preceding expiry can renew or remove a later listener. Recheck its
// identity and current duration against the snapshot before removing it.
func (t *Resolver) tick() error {
	b := t.Combat
	for i := range b.Auras {
		b.Auras[i].Turns--
	}
	for _, a := range slices.Clone(b.Auras) {
		i := slices.IndexFunc(b.Auras, func(cur state.Aura) bool { return cur.ID == a.ID && cur.Turns <= 0 })
		if i < 0 {
			continue
		}
		if err := t.endAura(b.Auras[i], a.ID, 0, "expire"); err != nil {
			return err
		}
	}
	return nil
}

// The source is still present during ending and timeout. Only the old
// listener receives the post-removal notifications, even after renewal.
func (t *Resolver) endAura(a state.Aura, source ID, parent int, why string) error {
	if t.ending == nil {
		t.ending = make(map[ID]bool)
	}
	t.ending[a.ID] = true
	defer delete(t.ending, a.ID)
	if err := t.lifecycle(a, "ending", parent); err != nil {
		return err
	}
	if why == "expire" {
		if err := t.lifecycle(a, "timeout", parent); err != nil {
			return err
		}
	}
	b := t.Combat
	b.Auras = slices.DeleteFunc(b.Auras, func(cur state.Aura) bool { return cur.ID == a.ID })
	cause := t.Emit(Event{Kind: "cleanse", Source: source, Target: a.ID, Parent: parent})
	if err := t.lifecycle(a, "ended", cause); err != nil {
		return err
	}
	return t.lifecycle(a, why, cause)
}

func (t *Resolver) lifecycle(a state.Aura, when string, parent int) error {
	group := audience{when: when}
	group.collect(a.ID, t.Pack.Auras[a.Key].Effects, a.Stacks, false)
	_, err := t.dispatch(trigger{when: when, parent: parent}, group.listeners)
	return err
}
