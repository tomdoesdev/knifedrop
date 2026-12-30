package sim

import (
	"reflect"
	"slices"
)

// StairFight freezes the public opening before combat starts. Keep sources
// in the timeline, not a second set of physical cards. Enemy clocks and
// choices are private to combat and rebuilt from its original seed.
type StairFight struct {
	Team    []StairEnemy
	Opening OpeningAuras
	Why     []string
	Danger  int
}

type StairEnemy struct {
	ID EnemyID
	At Rank
}

// freeze records final ranks after the Keeper and mandatory attackers
// have taken priority. Combat can subsequently change threat and health.
func freeze(c Clash) *StairFight {
	f := &StairFight{Opening: c.OpeningAuras, Why: c.Why, Danger: c.Danger}
	for _, e := range c.Enemies {
		f.Team = append(f.Team, StairEnemy{e.ID, e.At})
	}
	return f
}

func (f *StairFight) clone() *StairFight {
	if f == nil {
		return nil
	}
	out := *f
	out.Team = slices.Clone(f.Team)
	out.Why = slices.Clone(f.Why)
	out.Opening.Yours = slices.Clone(f.Opening.Yours)
	out.Opening.AllEnemies = slices.Clone(f.Opening.AllEnemies)
	out.Opening.Auras = slices.Clone(f.Opening.Auras)
	for i, side := range f.Opening.Auras {
		out.Opening.Auras[i] = slices.Clone(side)
	}
	return &out
}

// Only accept a saved opening that agrees with the deal, including
// mandatory extras. This also rejects unknown enemies or malformed ranks
// before handing any of the loaded data to combat.
func (d *Delve) checkPending(fighting bool) error {
	f := d.Stair.Pending
	if !fighting && f == nil {
		return nil
	}
	return errorIf(!fighting || f == nil || !reflect.DeepEqual(f, freeze(d.stairClash(d.At))), errStairSave)
}

// resumeClash restores the initial actors, never their mid-turn state.
// Save.Continue replays accepted combat commands after this point.
func (d *Delve) resumeClash() Clash {
	f := d.pendingFight()
	c := Clash{OpeningAuras: f.Opening, Why: f.Why, Keeper: d.Door}
	for _, e := range f.Team {
		c.Enemies = append(c.Enemies, d.Catalog.NewEnemy(e.ID, e.At))
	}
	return c
}

// Both exploration layouts resume through the same combat replay.
func (d *Delve) pendingFight() *StairFight {
	if d.Stacks != nil {
		return d.Stacks.Pending
	}
	return d.Stair.Pending
}

// wonStep settles the exact encounter that opened. Resolve each physical
// card once even when a match supplied just one team.
func (d *Delve) wonStep() Clash {
	f := d.Stair.Pending
	d.Stair.Pending = nil
	last := d.At + d.Stair.Steps[d.At].Span - 1
	c := Clash{From: d.At, Last: last, Keeper: d.Door, Danger: f.Danger}
	c.Cards = slices.Clone(d.Row[d.At : last+1])
	for _, step := range d.Stair.Steps[d.At : last+1] {
		c.Cards = append(c.Cards, step.Extra...)
	}
	return c
}
