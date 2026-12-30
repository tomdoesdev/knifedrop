package sim

import (
	"slices"
	"strings"
)

// Passage preserves the relation between a forecast fight and its source
// rows even when a forced foe inserted a step before a prize.
type Passage struct {
	ID               DelveCardID
	Kind             DelveKind
	Effect           string
	Place, Row, Span int
	Name             string
	Guard            bool // a monster that's always there
	Forced, Pending  bool
	Match            int
}

// Journey lists committed steps, including completed fights, so the walk
// can highlight a pair or a forced stop without scanning nearby cards.
func (d *Delve) Journey() []Passage { return d.route(-1) }

func (d *Delve) route(after int) []Passage {
	var out []Passage
	for i, step := range d.Stair.Steps {
		if step.Span == 0 || i <= after {
			continue
		}
		p := d.passage(i, step)
		out = append(out, p)
	}
	return out
}

func (d *Delve) passage(i int, step StairStep) Passage {
	c := d.Row[i]
	k := c.kind(d.Catalog)
	p := Passage{ID: c.ID, Kind: k.Kind, Place: i + 1, Row: step.Row + 1, Span: step.Span, Name: c.Name(d.Catalog), Forced: step.Forced}
	p.Pending = d.pairable(i) && step.Span == 1 && i == len(d.Row)-1 && p.Row < d.Stair.Shape.Floors
	switch {
	case k.fights():
		p.Guard = c.Fixed && !k.elite()
		p.Name = d.encounterName(i)
		if step.Span == 2 && c.matches(d.Catalog, d.Row[i+1]) {
			p.Match = promoted(c, d.Row[i+1])
		}
	case k.Kind == Prize:
		p.Effect = "Gives nothing without a fight"
	case k.Kind == Happening || k.Kind == Stopping:
		p.Effect = c.Summary(d.Catalog)
	}
	return p
}

// Include spent attackers in the label while retaining the pair's own span.
func (d *Delve) encounterName(i int) string {
	var names []string
	for j := i; j < i+d.Stair.Steps[i].Span; j++ {
		names = append(names, d.Row[j].Name(d.Catalog))
		for _, extra := range d.Stair.Steps[j].Extra {
			names = append(names, extra.Name(d.Catalog)+" (forced)")
		}
	}
	return strings.Join(names, " + ")
}

// matches is whether two cards make a stronger group. You can't tell while they're hidden.
func (c *DelveCard) matches(cat *Catalog, other *DelveCard) bool {
	return c.ID == other.ID && !c.kind(cat).Hidden
}

func promoted(a, b *DelveCard) int { return min(TopLevel, max(a.Level, b.Level)+1) }

// lockStair compiles the draft once, before the first combat snapshot.
// Forced monsters on non-enemies get a separate, non-pairing step.
func (v *delver) lockStair() {
	d := v.Delve
	s := d.Stair
	p := d.Selection()
	d.Row, d.Hand, d.Phase, d.At = nil, p.Hand, Walking, -1
	s.Links, s.Picks = nil, nil
	for i, c := range p.Line {
		d.addStep(i, c, p.Extras[i])
	}
	if len(p.Line) == s.Shape.Floors {
		for i, c := range s.Ends {
			d.addStep(s.Shape.Floors+i, c, nil)
		}
	}
	s.Ends = nil
	d.pairSteps()
	v.addThreat(p.Cost(v.Catalog))
	v.settle()
}

func (d *Delve) addStep(row int, c, extra *DelveCard) {
	s := d.Stair
	step := StairStep{Row: row, Span: 1}
	if extra != nil && !c.kind(d.Catalog).fights() {
		d.Row = append(d.Row, extra)
		s.Steps = append(s.Steps, StairStep{Row: row, Span: 1, Forced: true})
	} else if extra != nil {
		step.Extra = []*DelveCard{extra}
	}
	s.Steps = append(s.Steps, step)
	d.Row = append(d.Row, c)
}

// Pair greedily from the start of each run. The consumed second card has
// span zero, so it can never become the start of another encounter.
func (d *Delve) pairSteps() {
	steps := d.Stair.Steps
	for i := 0; i+1 < len(steps); i++ {
		if d.pairable(i) && d.pairable(i+1) {
			steps[i].Span, steps[i+1].Span = 2, 0
			i++
		}
	}
}
func (d *Delve) pairable(i int) bool {
	return !d.Stair.Steps[i].Forced && !d.Row[i].Fixed && d.Row[i].kind(d.Catalog).Kind == Monsters
}

// walkStair advances on explicit continuation, stopping for actual combat or queued loot. The cursor always precedes the next step.
func (v *delver) walkStair() {
	d := v.Delve
	d.Visit = nil // you're leaving wherever you were
	if d.At+1 == len(d.Row) {
		v.finishStair()
		return
	}
	d.At++
	c := d.Row[d.At]
	if c.kind(v.Catalog).fights() {
		if !v.looking {
			v.reveal(d.At)
		}
		c := d.stairClash(d.At)
		d.Stair.Pending = freeze(c)
		v.met = &c
		return
	}
	v.crossStair(c)
	v.afterStep()
}

func (v *delver) crossStair(c *DelveCard) {
	d := v.Delve
	k := c.kind(v.Catalog)
	v.emit(Event{Kind: CardReached, Name: c.Name(v.Catalog)})
	switch k.Kind {
	case Prize:
		if len(d.Victories) > 0 {
			v.stairPrize(d.At, d.Victories[len(d.Victories)-1].Danger)
		}
	case Treasure:
		v.take(c.worth(v.Catalog))
	case Stopping:
		v.stopAt(c)
	default:
		v.happen(k.onReach, c.Level, passing{from: k.Name, card: c})
	}
	if v.outcome == Ongoing {
		v.pass(c)
	}
}

func (v *delver) stairPrize(i, danger int) {
	v.payDanger(Payout{Place: i, Danger: danger})
}

// Complete all earned choices before a threshold interruption. Resume
// advances past this step, never through the old end-of-round collector.
func (v *delver) afterStep() {
	if v.outcome == Ongoing && !v.looking && !v.offerLoot() {
		v.settle()
	}
}

func (v *delver) finishStair() {
	d := v.Delve
	v.emit(Event{Kind: RoundOver, Amount: len(d.Hand)})
	for _, c := range d.Hand {
		v.happen(c.kind(v.Catalog).onHeld, c.Level, passing{from: c.Name(v.Catalog), card: c})
	}
	d.At, d.Row, d.Victories = -1, nil, nil
	d.Rested = len(d.Stair.Echoes) > 0
	d.Stair.Steps = nil
	if !v.settle() {
		v.nextGrid()
	}
}

// A Keeper encounter replaces the unwalked suffix, including any guard.
// Forced foes still owed cannot be discarded by filling the threat clock.
func (v *delver) stairKeeper() {
	d := v.Delve
	var owed []*DelveCard
	for i, step := range d.Stair.Steps {
		if i <= d.At {
			continue
		}
		if step.Forced {
			owed = append(owed, d.Row[i])
		}
		owed = append(owed, step.Extra...)
	}
	k := d.newCard(d.plan().Keeper, TopLevel)
	d.Row = []*DelveCard{k}
	d.Stair.Steps = []StairStep{{Span: 1, Extra: owed}}
	d.At, d.Phase, d.Door = -1, Walking, true
	d.Visit = nil
	v.emit(Event{Kind: KeeperMet, Name: k.Name(v.Catalog)})
}

// Complete a real battle using its immutable opening inputs. Preserve the
// distinction between combat XP and prizes unlocked by that victory.
func (v *delver) beatStair(standing []CardID) {
	d := v.Delve
	c := d.wonStep()
	d.At = c.Last
	w := Victory{From: c.From, Last: c.Last, Danger: c.Danger}
	d.plan().onWin(v, w)
	if c.Keeper {
		d.Found = nil // there's no next fight to get ready for
		v.outcome = Won
		return
	}
	d.Rested = false
	d.Stair.Echoes = nil
	for _, id := range standing {
		v.queueStanding(id)
	}
	if len(d.Victories) == 0 {
		v.leadingPrizes(c)
	}
	d.Victories = append(d.Victories, w)
	if !c.Cards[0].kind(v.Catalog).elite() {
		d.Fought++
	}
	for _, source := range c.Cards {
		v.pass(source)
		if loot := source.kind(v.Catalog).Becomes; loot != "" {
			v.take((&DelveCard{ID: loot, Level: source.Level}).worth(v.Catalog))
		}
	}
	v.afterStep()
}

func (v *delver) leadingPrizes(c Clash) {
	for i := 0; i < c.From; i++ {
		if v.Delve.Row[i].kind(v.Catalog).Kind == Prize {
			v.stairPrize(i, c.Danger)
		}
	}
}

// Standing creations keep their scripted rest and opening effects even
// though the new line has no empty placement slots.
func (v *delver) queueStanding(id CardID) {
	k, ok := v.Catalog.standing(id)
	if !ok {
		return
	}
	d := v.Delve
	c := d.newCard(k, 1)
	if d.Stacks != nil {
		d.Stacks.Echoes = append(d.Stacks.Echoes, c)
	} else {
		d.Stair.Echoes = append(d.Stair.Echoes, c)
	}
	v.happen(c.kind(v.Catalog).onReach, 1, passing{from: c.Name(v.Catalog), card: c})
	v.emit(Event{Kind: CardStands, Name: id.kind(v.Catalog).Name})
}

// Each source contributes danger
// once, regardless of the number of actors its tactical team contains.
func (d *Delve) stairClash(from int) Clash {
	last := from + d.Stair.Steps[from].Span - 1
	base := d.Row[from : last+1]
	m := &muster{Clash: Clash{From: from, Last: last, Cards: slices.Clone(base), Keeper: d.Door}, d: d, kinds: map[DelveCardID]bool{}}
	for _, c := range base {
		m.kinds[c.ID] = true
	}
	m.stairTeams(base)
	for _, step := range d.Stair.Steps[from : last+1] {
		for _, extra := range step.Extra {
			m.stairSide(extra, 1)
			m.Cards = append(m.Cards, extra)
		}
	}
	m.Danger = len(base) - 1
	for _, c := range m.Cards {
		m.Danger += c.Level
		m.Hidden = m.Hidden || c.kind(d.Catalog).Hidden
	}
	m.opening()
	return m.Clash
}

func (m *muster) stairTeams(base []*DelveCard) {
	switch {
	case len(base) == 1:
		m.stairSide(base[0], 3)
	case base[0].matches(m.d.Catalog, base[1]):
		c := base[0].clone()
		c.Level = promoted(c, base[1])
		m.because("Matching pair of %s: level %d", c.Name(m.d.Catalog), c.Level)
		m.stairSide(c, 3)
	default:
		for _, c := range base {
			m.stairSide(c, 2)
		}
	}
}

func (m *muster) stairSide(c *DelveCard, n int) {
	side := &side{muster: m, card: c, k: c.kind(m.d.Catalog)}
	side.keepCompany(m.d.Catalog)
	if side.k.Kind == KeeperCard {
		for _, a := range ruled(m.d.Catalog, onCollar, m.d.Collars, "The collars you found") {
			side.give(m.d.Catalog, a, "the collars you found")
		}
	}
	team := c.Who(m.d.Catalog)
	side.bringTeam(m.d.Catalog, team[:min(n, len(team))])
}

func (m *muster) opening() {
	d := m.d
	if m.Keeper && d.Stair != nil {
		m.addLate()
	}
	m.toughen()
	m.arrive()
	m.standingAuras()
	m.AllEnemies = append(m.AllEnemies, ruled(m.d.Catalog, onDeeper, d.Level-1, "Your level of the dungeon")...)
	m.Enemies = lineUp(m.d.Catalog, m.who)
	if m.Keeper {
		neverWaits(m.Enemies, d.plan().Keeper.kind(m.d.Catalog).KeeperTeam[0])
	}
}

func (d *Delve) standingCards() []*DelveCard {
	if d.Stacks != nil {
		return d.Stacks.Echoes
	}
	return d.Stair.Echoes
}

func (m *muster) standingAuras() {
	for _, c := range m.d.standingCards() {
		for _, r := range c.kind(m.d.Catalog).onNextFight {
			m.AllEnemies = append(m.AllEnemies, r.gives(r.n.At(c.Level), c.Name(m.d.Catalog)))
			if !r.aura.Kind(m.d.Catalog).Hidden {
				m.because("%s affects the next fight", c.Name(m.d.Catalog))
			}
		}
	}
}

// Preview executes the same events and prize hooks on copies. A partial
// line is a prefix only: it never gets as far as what's at the end.
func (r *Run) stairAhead() (a Ahead) {
	d := r.Delve
	if !r.Between() || d.Phase != Placing && d.Phase != Walking {
		return a
	}
	v := newDelver(r.Person.clone(), d.clone(), r.seed)
	v.looking = true
	if d.Phase == Placing {
		v.lockStair()
	}
	a.Route = v.Delve.route(v.Delve.At)
	for v.Delve.At+1 < len(v.Delve.Row) && v.outcome == Ongoing {
		v.walkStair()
		a.Clashes = append(a.Clashes, v.winAhead()...)
	}
	a.Keeper, a.Dies = v.Delve.Door, v.outcome == Lost
	a.Prizes = v.prizes
	a.Health, a.Threat = v.Health-r.Health, v.Threat-r.Threat
	a.Items = v.count(ItemFound)
	a.Memories = v.Memories - r.Memories
	return a
}

// PreviewSlot allows every client to scout a legal fork without recording it.
func (r *Run) PreviewSlot(cmd Command) Ahead {
	if !cmd.Kind.PicksSlot() || r.Check(cmd) != nil {
		return Ahead{}
	}
	other := *r
	other.Delve = r.Delve.clone()
	pick, _ := cmd.slot()
	other.Delve.Stair.Picks = append(other.Delve.Stair.Picks, pick)
	return other.stairAhead()
}
