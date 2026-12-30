package sim

import (
	"errors"
	"slices"
)

const StairHand = 2

// Stair is the persistent journey. During planning Row and Hand are the deal.
// On commitment Row becomes a compact timeline and Hand owns the retained copies.
type Stair struct {
	Pending *StairFight
	Shape   Board
	Links   [][]int // zero-based next columns, flat bottom-up slots, no top row entries
	Picks   []SlotPick
	Ends    []*DelveCard // what's after the last row, whichever way you go
	Steps   []StairStep
	Echoes  []*DelveCard // standing cards waiting for the next encounter
}

// StairStep describes one entry of the compact walk. Span is two only on the
// first row of a pair. A forced fight before an event has its own entry.
type StairStep struct {
	Row    int
	Span   int
	Extra  []*DelveCard
	Forced bool
}

func (s *Stair) clone() *Stair {
	if s == nil {
		return nil
	}
	c := *s
	c.Pending = s.Pending.clone()
	c.Picks = slices.Clone(s.Picks)
	c.Links = slices.Clone(s.Links)
	for i, l := range c.Links {
		c.Links[i] = slices.Clone(l)
	}
	c.Ends = cloneCards(s.Ends)
	c.Steps = slices.Clone(s.Steps)
	for i, step := range c.Steps {
		c.Steps[i].Extra = cloneCards(step.Extra)
	}
	c.Echoes = cloneCards(s.Echoes)
	return &c
}

// Selection is ephemeral. Replaying the prefix keeps a displaced card usable
// on a later row while making undo independent of card names and RNG.
type Selection struct {
	Line, Extras, Hand []*DelveCard
}

func (d *Delve) Selection() Selection {
	p := Selection{Hand: slices.Clone(d.Hand)}
	for _, cmd := range d.Stair.Picks {
		c := d.Row[cmd.Place-1]
		var extra *DelveCard
		i := p.index(cmd.Num)
		switch cmd.Kind {
		case ReplaceSlot:
			c, p.Hand[i] = p.Hand[i], c
		case ForceSlot:
			extra = p.Hand[i]
			p.Hand = slices.Delete(p.Hand, i, i+1)
		}
		p.Line = append(p.Line, c)
		p.Extras = append(p.Extras, extra)
	}
	return p
}

func (p Selection) index(num int) int {
	return slices.IndexFunc(p.Hand, func(c *DelveCard) bool { return c.Num == num })
}

// Cost is paid once, before retained monsters grow. Alert-granted levels
// already have their discount in HoldCost.
func (p Selection) Cost(cat *Catalog) int {
	cost := 1
	for _, c := range p.Hand {
		if c.kind(cat).Kind == Monsters {
			cost += cat.HoldCost(c)
		}
	}
	return cost
}

func (s *Stair) open(i int) bool {
	n := len(s.Picks)
	return n == 0 || slices.Contains(s.Links[s.Picks[n-1].Place-1], i%s.Shape.Wide)
}

func (r *Run) checkStair(c SlotPick) error {
	d := r.Delve
	s := d.Stair
	switch {
	case c.Kind == WalkOn && d.Phase == Walking:
		return nil
	case d.Phase != Placing:
		return ErrNotNow
	case c.Kind == UndoPick && len(s.Picks) > 0:
		return nil
	case c.Kind == CommitLine && len(s.Picks) == s.Shape.Floors:
		return nil
	case !c.Kind.PicksSlot():
		return ErrNotNow
	}
	return d.checkSlot(c)
}

func (d *Delve) checkSlot(c SlotPick) error {
	i, s := c.Place-1, d.Stair
	if !s.Shape.has(i) || s.Shape.floorOf(i) != len(s.Picks) || d.Row[i] == nil {
		return ErrNoPlace
	}
	if s.open(i) == (c.Kind == ForceSlot) {
		return ErrNoPath
	}
	if c.Kind == ReplaceSlot && d.Row[i].kind(d.Catalog).anchored() {
		return ErrAnchored
	}
	return d.checkSpend(c)
}

func (d *Delve) checkSpend(c SlotPick) error {
	if c.Kind == SelectSlot && c.Num == 0 {
		return nil
	}
	p := d.Selection()
	j := p.index(c.Num)
	if j < 0 || c.Kind == SelectSlot {
		return ErrNoSuchCard
	}
	return invalidIf(c.Kind == ForceSlot && p.Hand[j].kind(d.Catalog).Kind != Monsters, "you can only force a locked card with a monster")
}

// Run.Legal filters these candidates through exactly the same checks as
// explicit commands. Original flat slot numbers make double clicks stale.
func (d *Delve) stairCommands() []Command {
	if d.Phase == Walking {
		return []Command{{Kind: WalkOn}}
	}
	s := d.Stair
	cmds := []Command{{Kind: CommitLine}, {Kind: UndoPick}}
	if len(s.Picks) == s.Shape.Floors {
		return cmds
	}
	p := d.Selection()
	for _, i := range s.Shape.onFloor(len(s.Picks)) {
		k := ForceSlot
		if s.open(i) {
			cmds = append(cmds, Command{Kind: SelectSlot, Place: i + 1})
			k = ReplaceSlot
		}
		for _, c := range p.Hand {
			cmds = append(cmds, Command{Kind: k, Place: i + 1, Num: c.Num})
		}
	}
	return cmds
}

var errStairSave = errors.New("invalid saved stair journey")

// Restore drafts by validating each prefix, including spends of cards
// obtained by an earlier replacement. Never trust the last pick in isolation.
func (d *Delve) checkStairSave(fighting bool) error {
	s := d.Stair
	if s.Shape.Validate() != nil || len(d.Hand) > StairHand {
		return errStairSave
	}
	if fighting && (d.Phase != Walking || d.At < 0 || d.At >= len(d.Row) || d.Row[d.At] == nil || !d.Row[d.At].kind(d.Catalog).fights()) {
		return errStairSave
	}
	if err := d.checkStairCards(); err != nil {
		return err
	}
	if err := d.checkStairPhase(fighting); err != nil {
		return err
	}
	return d.checkPending(fighting)
}

func (d *Delve) checkStairPhase(fighting bool) error {
	switch {
	case d.Phase == Placing:
		return d.checkDraft()
	case d.Phase == Walking || d.Resume == Walking:
		return d.checkTimeline(fighting)
	}
	return errStairSave
}

func (d *Delve) checkStairCards() error {
	s := d.Stair
	all := slices.Concat(dealt(d.Row), d.Hand, d.Deck, s.Echoes, s.Ends)
	for _, step := range s.Steps {
		all = append(all, step.Extra...)
	}
	if err := checkCards(d.Catalog, "on stair", all); err != nil {
		return err
	}
	seen := map[int]bool{}
	for _, c := range all {
		if c.Num < 1 || c.Num > d.Made || seen[c.Num] {
			return errStairSave
		}
		seen[c.Num] = true
	}
	return nil
}

func (d *Delve) checkDraft() error {
	s := d.Stair
	if d.At != -1 || len(s.Steps) > 0 || !d.Catalog.ValidStairHand(d.Hand) {
		return errStairSave
	}
	if err := s.Shape.CheckDeal(d.Catalog, d.Row, s.Links); err != nil {
		return err
	}
	test := d.clone()
	test.Stair.Picks = nil
	for _, cmd := range s.Picks {
		if !cmd.Kind.PicksSlot() || test.checkSlot(cmd) != nil {
			return errStairSave
		}
		test.Stair.Picks = append(test.Stair.Picks, cmd)
	}
	return nil
}

func (d *Delve) checkTimeline(fighting bool) error {
	steps := d.Stair.Steps
	if len(steps) != len(d.Row) || len(steps) == 0 || d.At >= len(steps) || len(d.Stair.Picks) > 0 || slices.Contains(d.Row, nil) {
		return errStairSave
	}
	for i := range steps {
		if !d.validStep(i) {
			return errStairSave
		}
	}
	return errorIf(fighting && steps[d.At].Span == 0, errStairSave)
}

// Only the tail of a pair can have zero width. A malformed timeline could
// otherwise leave a restored game pointing inside a consumed encounter.
func (d *Delve) validStep(i int) bool {
	s := d.Stair
	step := s.Steps[i]
	if step.Row < 0 || step.Row >= s.Shape.Floors+len(d.Grid().Ends) || len(step.Extra) > StairHand {
		return false
	}
	if step.Span == 0 {
		return i > 0 && s.Steps[i-1].Span == 2
	}
	return step.Span == 1 || step.Span == 2 && d.validPair(i)
}
func (d *Delve) validPair(i int) bool {
	steps := d.Stair.Steps
	return i+1 < len(steps) && steps[i+1].Span == 0 && d.pairable(i) && d.pairable(i+1)
}
