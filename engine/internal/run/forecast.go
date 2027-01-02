package run

import (
	"slices"

	"knifedrop/engine/player"
)

// Resolve the real command on a redacted copy. Service previews stop
// once the move is done. Combat also forecasts the following enemy turn.
func (r *Run) Forecast(c Command) (Forecast, error) {
	if !r.Foresees(c) || !slices.Contains(r.Choices(), c) {
		return Forecast{}, ErrInvalid
	}
	combat := r.inFight()
	t := r.begin(true)
	if combat {
		t.watch()
	}
	if err := t.resolve(c); err != nil {
		return Forecast{Uncertain: true, UnknownTarget: true}, fault(err)
	}
	if service(c) {
		return Forecast{Coins: t.Hero.Coins, HP: t.Hero.HP, MaxHP: t.Hero.MaxHP, Threat: t.Board.Threat}, nil
	}
	f, err := r.consequences(t, c)
	// Cancellations can happen in the response too, after the direct
	// consequences were recorded. A partial forecast still knows earlier stops.
	preview := t.fighter().Preview
	for i, o := range f.Foes {
		f.Foes[i].Cancelled = preview.Cancelled(o.ID)
		f.Foes[i].GuardEnds = t.guardLost(r.live.Combat, o.ID)
	}
	return f, fault(err)
}

func (r *Run) inFight() bool { return r.live.Decision == Fight || r.live.Decision == Pick }

// Foresees says if a move has a forecast. Anything else, such as entering a
// room, would show the player something new.
func (r *Run) Foresees(c Command) bool { return r.inFight() || service(c) }

func service(c Command) bool {
	return slices.Contains([]string{"buy", "accept", "rest", "carve", "bind", "decline"}, c.Action)
}

// Watch names the enemies who are there when the player decides. Anyone
// summoned later isn't part of the question.
func (t *transaction) watch() {
	for i, e := range t.Combat.Foes {
		t.impact.Foes[i].ID = e.ID
	}
}

// Attribute disruption to the target of the same cue that playback uses.
func (t *transaction) noteImpact(e Event) {
	if i := slices.IndexFunc(t.impact.Foes[:], func(o player.Outcome) bool { return o.ID != 0 && o.ID == e.Target }); i >= 0 {
		disrupted(&t.impact.Foes[i], e)
	}
}

func disrupted(o *player.Outcome, e Event) {
	switch e.Kind {
	case "delay":
		o.Delay += e.Amount
	case "wait":
		o.Waits += e.Amount
	case "interrupt":
		o.Interrupted = true
	case "break":
		o.Break = true
	case "stay":
		o.Stays = true
	}
}

// A fight that ended in the forecast still has a last state to compare.
func (t *transaction) line() *battle {
	if t.Combat == nil {
		return t.ended
	}
	return t.Combat
}

// Once a decision interrupts the play, anything beyond it is uncertain.
func (r *Run) consequences(t *transaction, c Command) (Forecast, error) {
	f, before := t.impact, r.live.Combat
	if c.Action != "end" {
		t.immediately(&f, before)
		before = t.line().Clone()
	}
	aim := f.Foe(c.Target)
	f.Loss, f.Kill, f.Break, f.Interrupted, f.Delay = aim.Loss, aim.Kill, aim.Break, aim.Interrupted, aim.Delay
	if t.Decision == Pick {
		f.Uncertain = true
		return f, nil
	}
	if err := t.restOfTurn(c); err != nil {
		f.Uncertain = true
		return f, err
	}
	t.afterwards(&f, before, c.Action == "end")
	f.Incoming = r.live.Hero.HP - t.Hero.HP
	f.Lethal = t.Hero.HP == 0
	f.Open = t.impact.Open
	r.keeps(t, &f)
	return f, nil
}

// Keeps shows the tray as your next turn starts, if there is one. Only dice that
// you held, and what split off from them, are in it, because nothing was really
// rolled.
func (r *Run) keeps(t *transaction, f *Forecast) {
	if t.Combat == nil {
		return
	}
	for i, x := range t.Combat.Rolled {
		f.Next[i] = rollView(x, r.content.p)
		if x.ID > r.live.Next {
			f.Next[i].ID, f.Next[i].Die = 0, 0
		}
	}
}

func (t *transaction) restOfTurn(c Command) error {
	if c.Action == "end" || t.Decision != Fight {
		return nil
	}
	return t.fighter().EndTurn()
}

func (t *transaction) immediately(f *Forecast, before *battle) {
	for i := range f.Foes {
		o := &f.Foes[i]
		hp, now := before.Health(o.ID), t.line().Health(o.ID)
		o.Loss, o.Kill = hp-now, hp > 0 && now == 0
		o.Releases = t.guardLost(before, o.ID)
		o.Moves = t.goes(before, o.ID)
		o.Stays = o.Stays && !o.Kill && o.Moves == 0
	}
}

// Afterwards is the rest of the turn. When that's all there is, whoever stays does so
// in it. Otherwise that was about the play.
func (t *transaction) afterwards(f *Forecast, before *battle, all bool) {
	for i := range f.Foes {
		o := &f.Foes[i]
		hp, now := before.Health(o.ID), t.line().Health(o.ID)
		o.Later, o.Falls = hp-now, hp > 0 && now == 0
		o.Ends = t.goes(before, o.ID)
		o.Stays = o.Stays && (!all || !o.Falls && o.Ends == 0)
	}
}

// Compare links by actor identity. Ageing can release a link and recast
// it on the same ally before the player gets another decision.
func (t *transaction) guardLost(before *battle, id ID) bool {
	source := before.Foe(id)
	if source == nil || source.Guard.Target == 0 {
		return false
	}
	next := t.line().Foe(id)
	return next == nil || next.Guard.Target != source.Guard.Target
}

// Goes is the new rank of an enemy, or 0 if it's where it was or dead.
func (t *transaction) goes(before *battle, id ID) int {
	if now := t.line(); now.Health(id) > 0 && now.Rank(id) != before.Rank(id) {
		return now.Rank(id)
	}
	return 0
}
