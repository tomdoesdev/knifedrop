package fight

// Tell remembers the numbers that the player ended the turn with. Otherwise
// they would change while enemies act, and change back again.
func (t *Resolver) tell() {
	told := t.Warnings()
	for i := range t.Combat.Foes {
		e := &t.Combat.Foes[i]
		e.Told = told[e.ID]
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

// Warnings are the sizes of the hits in each enemy's next move, before block.
// For a move that lands this turn, that counts what others do first, such as
// an enemy in front that makes this one stronger. A later move is as it would
// be now. They say how hard an attack is, whether or not you'd live to see it
// all. The forecast says what really happens.
func (t *Resolver) Warnings() map[ID][]int {
	sizes := map[ID][]int{}
	if !t.Combat.Ended {
		sizes = t.rehearse(0, (*Resolver).playOut)
	}
	for _, e := range t.Combat.Foes {
		if e.Told != nil {
			sizes[e.ID] = e.Told
		} else if e.HP > 0 {
			sizes[e.ID] = t.whole(e, sizes[e.ID])
		}
	}
	return sizes
}

// Whole fills in the hits that an enemy won't get to, because it dies or its
// move won't land this turn. The others count what really happens to it, but
// its own number still says how hard its attack is. If it dies before its
// move, that's how hard it would be now.
func (t *Resolver) whole(e foe, heard []int) []int {
	if len(heard) >= e.Plan(t.Pack).Strikes() {
		return heard
	}
	if e.Due == 1 && !t.Combat.Ended {
		if heard = t.rehearse(e.ID, (*Resolver).playOut)[e.ID]; len(heard) > 0 {
			return heard
		}
	}
	return t.rehearse(e.ID, func(r *Resolver) { _ = r.perform(r.Combat.Foe(e.ID)) })[e.ID]
}

// PlayOut ends the turn. A rehearsal leaves out what fails, as an enemy's turn
// does.
func (t *Resolver) playOut() {
	t.Combat.Expire()
	if t.closeTurn() == nil && !t.over() {
		_ = t.respond()
	}
}

// Rehearse plays something on a copy and listens to how hard enemies hit.
// Nothing hidden is drawn or rolled, and nobody hears about it. It only
// listens to the move that you can see, and not to one that comes after it.
func (t *Resolver) rehearse(spare ID, play func(*Resolver)) map[ID][]int {
	sizes, field := map[ID][]int{}, *t.Field
	field.Combat = t.Combat.Clone()
	r := &Resolver{
		Field: &field, Pack: t.Pack, Class: t.Class, Threat: t.Threat, Step: t.Step,
		forced: true, limited: true, spare: spare,
		Disclose: func(func()) {}, Emit: func(Event) int { return 0 }, Open: func() {}, Wait: func(bool) {},
		Finish: func(bool) { field.Combat = nil },
	}
	r.Hear = func(id ID, size int) {
		if shown, now := t.Combat.Foe(id), r.Combat.Foe(id); shown != nil && shown.Opening == now.Opening && shown.Move == now.Move {
			sizes[id] = append(sizes[id], size)
		}
	}
	play(r)
	return sizes
}

// Spared keeps you alive in a rehearsal, so that it hears every attack. It can
// do the same for one enemy during its move.
func (t *Resolver) spared(id ID) bool {
	if t.Hear == nil || id == you {
		return t.Hear != nil
	}
	return id == t.spare && t.Combat.Foe(id).Landing()
}
