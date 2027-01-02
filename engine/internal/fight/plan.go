package fight

// Action is one thing that happens with everything that follows from it, such as
// a card, an enemy's turn or the start of yours. Enemies choose their next moves
// once it's over, so one action stops at most one move of each.
func (t *Resolver) action(do func() error) error {
	if err := do(); err != nil {
		return err
	}
	t.decide()
	return nil
}

// Decide lets every enemy without a move choose one, from front to back.
func (t *Resolver) decide() {
	if t.over() {
		return
	}
	for i := range t.Combat.Foes {
		if e := &t.Combat.Foes[i]; e.Undecided && !t.Preview.hidden(e.ID) {
			t.next(e)
		}
	}
}

func (t *Resolver) next(e *foe) {
	was := e.Plan
	t.choose(e)
	if e.Plan != was {
		t.Emit(Event{Kind: "plan", Source: e.ID})
	}
}

// Choose gives an enemy its next move, and the time that takes. This is the only
// place that does, and it comes once the enemy stands in the line. A new plan
// starts with its first move. After the last move, a plan starts again. In a
// forecast nobody chooses, because that would give away what comes next.
func (t *Resolver) choose(e *foe) {
	if t.Preview != nil {
		t.Preview.moves[e.ID] = true
		return
	}
	if plan := t.fitting(*e); plan != e.Plan {
		e.Plan, e.Move = plan, 0
	}
	if e.Plan > 0 && t.Pack.Enemies[e.Key].Plans[e.Plan-1].Stays {
		e.Stays = e.Plan
	}
	e.Move %= len(e.Moves(t.Pack))
	e.Undecided = false
	move := e.Intent(t.Pack)
	e.Due = move.Turns + e.Setback
	if !move.Steady {
		e.Due += e.Late
	}
	e.Late, e.Setback = 0, 0
}

// Fitting is the last plan whose check passes. Without one, it's the plan that
// the enemy stays in, or 0 for its usual moves. A first move from threat belongs
// to no plan, so that changes nothing yet.
func (t *Resolver) fitting(e foe) int {
	plans := t.Pack.Enemies[e.Key].Plans
	if e.Opening != "" || e.HP == 0 {
		return e.Plan
	}
	for n := len(plans); n > e.Stays; n-- {
		if t.meets(trigger{}, e.ID, plans[n-1].Only) {
			return n
		}
	}
	return e.Stays
}
