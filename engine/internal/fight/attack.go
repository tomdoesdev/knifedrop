package fight

import "slices"

// An attack owns the auras due to expire. Reactions share this state until the
// last expiry has been answered.
// Outside an attack the zero value leaves all effects eligible.
type attackState struct {
	leaving map[ID]bool // present before the first hit
	waiting map[ID]bool // gained during this attack, saved for the next one
}

// Assault follows the same order for cards and enemy moves. A strike can
// change the parent step that the final expiries should answer.
func (t *Resolver) assault(attacker ID, victims []ID, hits int, parent *int, strike func(victim ID) error) error {
	ids := t.upTo(attacker, victims)
	t.currentAttack = startAttack(ids)
	defer func() { t.currentAttack = attackState{} }()
	for _, id := range slices.Repeat(victims, hits) {
		t.currentAttack.nextHit(t.upTo(attacker, victims))
		if err := strike(id); err != nil {
			return err
		}
	}
	return t.endEach(ids, *parent)
}

func startAttack(auras []ID) attackState {
	a := attackState{leaving: map[ID]bool{}, waiting: map[ID]bool{}}
	for _, id := range auras {
		a.leaving[id] = true
	}
	return a
}

// Take a snapshot before each hit so that an aura can still answer the hit
// that gave it, even if the attack has more hits to come.
func (a *attackState) nextHit(auras []ID) {
	clear(a.waiting)
	for _, id := range auras {
		if !a.leaving[id] {
			a.waiting[id] = true
		}
	}
}
