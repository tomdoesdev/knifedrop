package fight

import "knifedrop/engine/internal/fight/state"

// Tell remembers what the player ended the turn with. Otherwise it would change
// while enemies act, and change back again.
func (t *Resolver) tell() {
	for id, told := range t.Warnings() {
		t.Combat.Foe(id).Told = &told
	}
}

// Forget what you were told, also about an enemy that died before its turn.
func (t *Resolver) forget() {
	if t.over() {
		return
	}
	for i := range t.Combat.Foes {
		t.Combat.Foes[i].Told = nil
	}
}

// Warnings are about each enemy's next move. The hits of a move that lands this
// turn count what others do first, such as an enemy in front that makes this
// one stronger. A later move is as it would be now. They say how hard an attack
// is, whether or not you'd live to see it all, and even if something stops it
// first. Then the warning says so. The forecast says what really happens.
func (t *Resolver) Warnings() map[ID]state.Warning {
	all := map[ID]state.Warning{}
	var heard rehearsal
	if !t.Combat.Ended {
		heard = t.rehearse(0, (*Resolver).playOut)
	}
	for _, e := range t.Combat.Foes {
		if e.Told != nil {
			all[e.ID] = state.Warning{Hits: e.Told.Hits, Stopped: e.Told.Stopped && e.Due == 1}
		} else if e.HP > 0 {
			hits, begins := heard.hits[e.ID]
			all[e.ID] = state.Warning{Hits: t.whole(e, hits), Stopped: e.Due == 1 && !begins && !t.Combat.Ended && !heard.pending[e.ID]}
		}
	}
	return all
}

// Whole fills in the hits that an enemy won't get to, because it dies or its
// move won't land this turn. The others count what really happens to it, but
// its own number still says how hard its attack is. If it dies before its
// move, that's how hard it would be now.
func (t *Resolver) whole(e foe, heard []int) []int {
	if len(heard) >= e.Intent(t.Pack).Strikes() {
		return heard
	}
	if e.Due == 1 && !t.Combat.Ended {
		if heard = t.rehearse(e.ID, (*Resolver).playOut).hits[e.ID]; len(heard) > 0 {
			return heard
		}
	}
	return t.rehearse(e.ID, func(r *Resolver) { _ = r.perform(r.Combat.Foe(e.ID)) }).hits[e.ID]
}

// PlayOut ends the turn. A rehearsal leaves out what fails, as an enemy's turn
// does.
func (t *Resolver) playOut() { _ = t.handOver() }

// A rehearsal measures only the moves the player can see. Like a forecast, it
// never lets an enemy choose again.
type rehearsal struct {
	spare   ID
	hits    map[ID][]int
	pending map[ID]bool
}

// At the first unknown outcome, remember which visible moves could still
// land. A later simulated interruption cannot prove one of those is stopped.
// Keep earlier definite stops, even if the replacement move could land too.
func (w *rehearsal) uncertain(b *battle) {
	w.pending = make(map[ID]bool)
	for _, e := range b.Foes {
		if e.HP > 0 && e.Due == 1 {
			w.pending[e.ID] = true
		}
	}
}

// Run the same combat rules on a private copy, without drawing, rolling
// or publishing events. The warning ends when this copy's fight ends.
func (t *Resolver) rehearse(spare ID, play func(*Resolver)) rehearsal {
	field := *t.Field
	field.Combat = t.Combat.Clone()
	w := rehearsal{spare: spare, hits: map[ID][]int{}}
	r := &Resolver{
		Field: &field, Pack: t.Pack, Class: t.Class, Threat: t.Threat, Step: t.Step,
		forced: true, warning: &w,
		Preview: NewPreview(func() { w.uncertain(field.Combat) }),
		Emit:    func(Event) int { return 0 }, Skip: func(Skip) {}, Wait: func(bool) {},
		Finish: func(bool) { field.Combat = nil },
	}
	play(r)
	return w
}

// The start of a move creates an entry even when it never hits.
func (w *rehearsal) hear(id ID, hits ...int) {
	if w != nil {
		w.hits[id] = append(w.hits[id], hits...)
	}
}

// Keep the player alive long enough to measure all hits, and the chosen
// enemy only while it is performing its own move.
func (w *rehearsal) spares(b *battle, id ID) bool {
	return w != nil && (id == you || id == w.spare && b.Foe(id).Landing())
}
