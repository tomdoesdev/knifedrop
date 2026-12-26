package player

import (
	"fmt"

	"knifedrop/sim"
)

// Stair uses original, one-based slot numbers everywhere, even for rows
// displayed at centre. A client never has to infer legality from the drawing.
type Stair struct {
	Journey []sim.Passage
	Picks   []sim.Command
	Actions []sim.Command
	Links   [][]int
	Extras  []*RowCard
	Guard   *RowCard
}

// Action returns the legal command for a slot and a selected hand copy.
// Each copy can either replace or force a given slot, never both.
func (s *Stair) Action(place, num int) (sim.Command, bool) {
	for _, c := range s.Actions {
		if c.Place == place && c.Num == num {
			return c, true
		}
	}
	return sim.Command{}, false
}

// showStair projects swaps over the deal without exposing the future deck.
// While walking, Places is already the ordered timeline.
func (v *Row) showStair(r *sim.Run) {
	d, s := r.Delve, r.Delve.Stair
	v.Wide, v.Floors = s.Shape.Wide, s.Shape.Floors
	v.Stair = &Stair{Guard: maybe(r, s.Guard)}
	v.Advice = "Pick 1 card from each row. Enemy cards that come one after another fight you in pairs. If a pair matches, it gains a level."
	for _, c := range d.Row {
		v.Places = append(v.Places, Spot{Card: maybe(r, c)})
	}
	if d.Phase != sim.Placing {
		v.Stair.Journey = d.Journey()
		return
	}
	v.NoWalk = ""
	if len(s.Picks) == v.Floors {
		v.NoWalk = why(r, sim.Command{Kind: sim.CommitLine})
	}
	p := d.Selection()
	v.Hand = list(p.Hand, func(c *sim.DelveCard) RowCard { return rowCard(r, c) })
	v.Holding = p.Cost() - 1
	v.Stair.Picks = append([]sim.Command{}, s.Picks...)
	for i, c := range s.Picks {
		v.Places[c.Place-1].Card = maybe(r, p.Line[i])
		v.Stair.Extras = append(v.Stair.Extras, maybe(r, p.Extras[i]))
	}
	v.showForks(r)
}

func (v *Row) showForks(r *sim.Run) {
	d, s := r.Delve, r.Delve.Stair
	for _, cmd := range r.Legal() {
		if cmd.Kind >= sim.SelectSlot && cmd.Kind <= sim.ForceSlot {
			v.Stair.Actions = append(v.Stair.Actions, cmd)
		}
	}
	v.Stair.Links = make([][]int, len(d.Row))
	for i, cols := range s.Links {
		for _, j := range cols {
			v.Stair.Links[i] = append(v.Stair.Links[i], (i/v.Wide+1)*v.Wide+j+1)
		}
	}
}

// Scout is deliberately outside the command stream. Only the focused fork
// needs an assumed-victory preview, even on a large board.
func Scout(r *sim.Run, c sim.Command) Ahead {
	return aheadOf(r.Delve, r.PreviewSlot(c), nil)
}

// StepLabel makes interruptions, extras and a possible next pairing explicit
// in both the keyboard forecast and the graphical one.
func StepLabel(p sim.Passage) string {
	switch {
	case p.Guard:
		return "Guard: " + p.Name
	case p.Forced:
		return "Forced: " + p.Name
	case p.Match > 0:
		tag := ""
		if p.Match == sim.TopLevel {
			tag = " (max)"
		}
		return fmt.Sprintf("%s, level %d%s", p.Name, p.Match, tag)
	case p.Pending:
		return p.Name + ", could pair up"
	}
	return p.Name
}
