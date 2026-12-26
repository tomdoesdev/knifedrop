package headless

import (
	"cmp"
	"errors"
	"slices"

	"knifedrop/sim"
)

// Slot references are one-based like the other client commands. An exact
// deal lists forks in bottom-up slot order, with one-based target columns.
func (s DelveSetup) stairStart(start sim.DelveStart, plan sim.DelvePlan) (sim.DelveStart, error) {
	start.Shape = sim.TheBoard()
	if s.Shape != nil {
		start.Shape = *s.Shape
	}
	if err := start.Shape.Validate(); err != nil {
		return start, err
	}
	if !start.Exact {
		if s.Links != nil {
			return start, errors.New("explicit links need an exact deal")
		}
		return start, nil
	}
	return s.exactStair(start, plan)
}

func (s DelveSetup) exactStair(start sim.DelveStart, plan sim.DelvePlan) (sim.DelveStart, error) {
	if s.Level < 0 || s.Level > len(plan.Levels) || len(s.Asks) > 0 || len(s.Hand) > sim.StairHand {
		return start, errors.New("invalid stair setup")
	}
	if err := s.fill(&start); err != nil {
		return start, err
	}
	if !sim.ValidStairCards(start.Hand) {
		return start, errors.New("invalid stair hand")
	}
	return s.readForks(start)
}

func (s DelveSetup) readForks(start sim.DelveStart) (sim.DelveStart, error) {
	for _, fork := range s.Links {
		var targets []int
		for _, j := range fork {
			targets = append(targets, j-1)
		}
		start.Links = append(start.Links, targets)
	}
	return start, start.Shape.CheckDeal(start.Row, start.Links)
}

// A replacement can move a board copy into the hand before it is forced.
func (l Line) stairMove(d *sim.Delve) (sim.Command, error) {
	c := sim.Command{Kind: sim.ReplaceSlot, Place: l.In}
	if l.Force != "" {
		c.Kind = sim.ForceSlot
	}
	if d.Stair == nil || d.Phase != sim.Placing {
		return c, sim.ErrNotNow
	}
	id, num, exact, err := cmp.Or(l.Swap, l.Force).parts()
	if err != nil {
		return c, err
	}
	c.Num = heldNumber(d, id, num, exact)
	return c, nil
}

func heldNumber(d *sim.Delve, id string, num int, exact bool) int {
	for _, card := range d.Selection().Hand {
		if string(card.ID) == id && (!exact || card.Num == num) {
			return card.Num
		}
	}
	return 0
}

func (want ExpectDelve) checkHand(m *mismatches, r *sim.Run) {
	d := r.Delve
	p := sim.Selection{Hand: d.Hand}
	var open []int
	if d.Stair != nil && d.Phase == sim.Placing {
		p = d.Selection()
		for _, cmd := range r.Legal() {
			if cmd.Kind == sim.SelectSlot {
				open = append(open, cmd.Place)
			}
		}
	}
	sameList(m, "reachable slots", open, want.Reachable)
	sameList(m, "selected line", writeDelveCards(p.Line), want.Line)
	sameList(m, "forced extras", writeDelveCards(p.Extras), want.Extra)
	sameList(m, "board's hand", slices.Sorted(slices.Values(writeDelveCards(p.Hand))), sortedIfAny(want.Hand))
}
