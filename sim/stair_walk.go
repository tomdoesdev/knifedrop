package sim

import (
	"slices"
	"strings"
)

// Passage preserves the relation between a forecast fight and its source
// rows even when a forced foe inserted a step before a prize.
type Passage struct {
	Kind                   DelveKind
	Effect                 string
	Place, Row, Span       int
	Name                   string
	Guard, Forced, Pending bool
	Match                  int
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
	p := Passage{Kind: c.Kind().Kind, Place: i + 1, Row: step.Row + 1, Span: step.Span, Name: c.Name(), Guard: c.Fixed, Forced: step.Forced}
	if p.Kind == Happening {
		p.Effect = c.Summary()
	}
	if p.Kind == Prize {
		p.Effect = "Gives nothing without a fight"
	}
	p.Pending = d.pairable(i) && step.Span == 1 && i == len(d.Row)-1 && p.Row < d.Stair.Shape.Floors
	if step.Span == 2 && c.ID == d.Row[i+1].ID {
		p.Match = promoted(c, d.Row[i+1])
	}
	if c.Kind().fights() {
		p.Name = d.encounterName(i)
	}
	return p
}

// Include spent attackers in the label while retaining the pair's own span.
func (d *Delve) encounterName(i int) string {
	var names []string
	for j := i; j < i+d.Stair.Steps[i].Span; j++ {
		names = append(names, d.Row[j].Name())
		for _, extra := range d.Stair.Steps[j].Extra {
			names = append(names, extra.Name()+" (forced)")
		}
	}
	return strings.Join(names, " + ")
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
	d.Reminded = false // Commit is also the opportunity to spend before setting out.
	for i, c := range p.Line {
		d.addStep(i, c, p.Extras[i])
	}
	if s.Guard != nil && len(p.Line) == s.Shape.Floors {
		d.addStep(s.Shape.Floors, s.Guard, nil)
	}
	s.Guard = nil
	d.pairSteps()
	v.addThreat(p.Cost())
	v.settle()
}

func (d *Delve) addStep(row int, c, extra *DelveCard) {
	s := d.Stair
	step := StairStep{Row: row, Span: 1}
	if extra != nil && !c.Kind().fights() {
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
	return !d.Stair.Steps[i].Forced && !d.Row[i].Fixed && d.Row[i].Kind().Kind == Monsters
}

// walkStair advances on explicit continuation, stopping for reminders,
// actual combat or queued loot. The cursor always precedes the next step.
func (v *delver) walkStair() {
	d := v.Delve
	d.Paused = false
	if d.At+1 == len(d.Row) {
		v.finishStair()
		return
	}
	if v.pauses() {
		return
	}
	d.At++
	c := d.Row[d.At]
	if c.Kind().fights() {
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
	k := c.Kind()
	v.emit(Event{Kind: CardReached, Name: c.Name()})
	switch k.Kind {
	case Prize:
		if len(d.Victories) > 0 {
			v.stairPrize(d.At, d.Victories[len(d.Victories)-1].Danger)
		}
	case Treasure:
		v.take(c.worth())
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
		v.happen(c.Kind().onHeld, c.Level, passing{from: c.Name(), card: c})
	}
	v.findKeepsake(keepsakeChance)
	d.At, d.Row, d.Victories = -1, nil, nil
	d.Tired, d.Rested, d.Paused = false, len(d.Stair.Echoes) > 0, false
	d.Stair.Steps = nil
	if !v.settle() {
		v.arrive()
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
	k := d.newCard(d.Plan().Keeper, TopLevel)
	d.Row = []*DelveCard{k}
	d.Stair.Steps = []StairStep{{Span: 1, Extra: owed}}
	d.At, d.Phase, d.Door, d.Paused, d.Reminded = -1, Walking, true, false, false
	d.To = 0
	v.emit(Event{Kind: KeeperMet, Name: k.Name()})
}

// Complete a real battle using its immutable opening inputs. Preserve the
// distinction between combat XP and prizes unlocked by that victory.
func (v *delver) beatStair(standing []CardID, fought Fought) {
	d := v.Delve
	c := d.wonStep()
	d.At = c.Last
	w := Victory{From: c.From, Last: c.Last, Danger: c.Danger, Fought: fought}
	d.Plan().onWin(v, w)
	if c.Keeper {
		v.outcome = Won
		return
	}
	d.Following = d.Following[c.Followers:]
	d.Tired, d.Rested = true, false
	d.Stair.Echoes = nil
	for _, id := range standing {
		v.queueStanding(id)
	}
	if len(d.Victories) == 0 {
		v.leadingPrizes(c)
	}
	d.Victories = append(d.Victories, w)
	for _, source := range c.Cards {
		v.pass(source)
		if loot := source.Kind().Becomes; loot != "" {
			v.take((&DelveCard{ID: loot, Level: source.Level}).worth())
		}
	}
	v.afterStep()
}

func (v *delver) leadingPrizes(c Clash) {
	for i := 0; i < c.From; i++ {
		if v.Delve.Row[i].Kind().Kind == Prize {
			v.stairPrize(i, c.Danger)
		}
	}
}

// Standing creations keep their scripted rest and opening effects even
// though the new line has no empty placement slots.
func (v *delver) queueStanding(id CardID) {
	k, ok := loaded.standing(id)
	if !ok {
		return
	}
	d := v.Delve
	c := d.newCard(k, 1)
	d.Stair.Echoes = append(d.Stair.Echoes, c)
	v.happen(c.Kind().onReach, 1, passing{from: c.Name(), card: c})
	v.emit(Event{Kind: CardStands, Name: id.Kind().Name})
}

// Build mandatory sides before followers. Each source contributes danger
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
	}
	m.stairOpening()
	return m.Clash
}

func (m *muster) stairTeams(base []*DelveCard) {
	switch {
	case len(base) == 1:
		m.stairSide(base[0], 3)
	case base[0].ID == base[1].ID:
		c := base[0].clone()
		c.Level = promoted(c, base[1])
		m.because("Matching pair of %s: level %d", c.Name(), c.Level)
		m.stairSide(c, 3)
	default:
		for _, c := range base {
			m.stairSide(c, 2)
		}
	}
}

func (m *muster) stairSide(c *DelveCard, n int) {
	side := &side{muster: m, card: c, k: c.Kind()}
	side.keepCompany()
	if side.k.Kind == KeeperCard {
		for _, a := range ruled(onCollar, m.d.Collars, "The collars you found") {
			side.give(a, "the collars you found")
		}
	}
	team := c.Who()
	side.bringTeam(team[:min(n, len(team))])
}

func (m *muster) stairOpening() {
	d := m.d
	if m.Keeper {
		m.addLate()
	}
	m.Followers = min(len(d.Following), mostRanked-len(m.who))
	m.join(d.Following[:m.Followers], nil)
	if left := len(d.Following) - m.Followers; left > 0 {
		m.because("Followers that will wait for the next fight: %d", left)
	}
	m.arrive()
	m.standingAuras()
	m.AllEnemies = append(m.AllEnemies, ruled(onDeeper, d.Level-1, "Your level of the dungeon")...)
	m.Enemies = lineUp(m.who)
	if m.Keeper {
		neverWaits(m.Enemies, d.Plan().Keeper.Kind().Bands[0][0])
	}
}

func (m *muster) standingAuras() {
	for _, c := range m.d.Stair.Echoes {
		for _, near := range c.Kind().beside {
			for _, r := range near.does {
				m.AllEnemies = append(m.AllEnemies, r.gives(r.n.At(c.Level), c.Name()))
				m.because("%s affects the next fight", c.Name())
			}
		}
	}
}

// Preview executes the same events and prize hooks on copies. A partial
// line is a prefix only: it never receives a guard, map arrival or exit loot.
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
	a.Health, a.Threat, a.Strain = v.Health-r.Health, v.Threat-r.Threat, v.strains()-r.strains()
	a.Items = v.count(ItemFound)
	a.Memories = v.Memories - r.Memories
	a.Experience = a.Memories*ExperienceFor + v.Experience - r.Experience
	return a
}

// PreviewSlot allows every client to scout a legal fork without recording it.
func (r *Run) PreviewSlot(cmd Command) Ahead {
	if cmd.Kind < SelectSlot || cmd.Kind > ForceSlot || r.Check(cmd) != nil {
		return Ahead{}
	}
	other := *r
	other.Delve = r.Delve.clone()
	other.Delve.Stair.Picks = append(other.Delve.Stair.Picks, cmd)
	return other.stairAhead()
}
