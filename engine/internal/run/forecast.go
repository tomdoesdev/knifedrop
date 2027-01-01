package run

import (
	"slices"

	"knifedrop/engine/player"
)

// Resolve the real command on a redacted copy. Service previews stop at
// the purchase or rest. Combat also forecasts the following enemy turn.
func (r *Run) Forecast(c Command) (Forecast, error) {
	combat := r.live.Decision == Fight || r.live.Decision == Pick
	if (!combat && !service(c)) || !slices.Contains(r.Choices(), c) {
		return Forecast{}, ErrInvalid
	}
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
	return f, fault(err)
}

func service(c Command) bool {
	return c.Action == "buy" || c.Action == "accept" || c.Action == "rest"
}

// Watch names the enemies who are there when the player decides. Anyone
// summoned later isn't part of the question.
func (t *transaction) watch() {
	for i, e := range t.Combat.Foes {
		t.impact.Foes[i].ID = e.ID
	}
}

// Read the same cues as playback, before simulating a subsequent end turn.
// A link expiring naturally later must not look like the card dispelled it.
func (t *transaction) noteImpact(e Event) {
	if e.Kind == "unguard" {
		i := slices.IndexFunc(t.impact.Foes[:], func(o player.Outcome) bool { return o.ID == e.Source })
		if i >= 0 {
			t.impact.Released[i] = e.Source
		}
		return
	}
	if i := slices.IndexFunc(t.impact.Foes[:], func(o player.Outcome) bool { return o.ID != 0 && o.ID == e.Target }); i >= 0 {
		disrupted(&t.impact.Foes[i], e)
	}
}

func disrupted(o *player.Outcome, e Event) {
	switch e.Kind {
	case "delay":
		o.Delay += e.Amount
	case "interrupt":
		o.Interrupted = true
	case "break":
		o.Break = true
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
	t.afterwards(&f, before)
	f.Incoming = r.live.Hero.HP - t.Hero.HP
	f.Lethal = t.Hero.HP == 0
	f.Open = t.impact.Open
	return f, nil
}

func (t *transaction) restOfTurn(c Command) error {
	if c.Action == "end" || t.Decision != Fight {
		return nil
	}
	return t.fighter().EndTurn()
}

func (t *transaction) immediately(f *Forecast, before *battle) {
	for i, e := range before.Foes {
		now := t.line().Health(e.ID)
		f.Foes[i].Loss, f.Foes[i].Kill = e.HP-now, e.HP > 0 && now == 0
	}
}

func (t *transaction) afterwards(f *Forecast, before *battle) {
	for i := range f.Foes {
		hp, now := before.Health(f.Foes[i].ID), t.line().Health(f.Foes[i].ID)
		f.Foes[i].Later, f.Foes[i].Falls = hp-now, hp > 0 && now == 0
	}
}
