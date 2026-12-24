package sim

import (
	"fmt"
	"slices"
	"strings"
)

// beside is the card on each side of a place, if there is one, on the same floor. One
// that's face down doesn't affect anything.
func (d *Delve) beside(i int) []int {
	var found []int
	for _, j := range []int{i - 1, i + 1} {
		if board.sameFloor(i, j) && d.Row[j] != nil && !d.Row[j].Given {
			found = append(found, j)
		}
	}
	return found
}

// Link is two places where one card is affecting the other.
type Link struct{ From, To int }

// Spoil is what a card will turn into once you've dealt with it.
type Spoil struct {
	Place int
	ID    DelveCardID
	Level int
}

// Clash is everyone you'd fight together from one place on the board, and what the
// board does to them and you.
type Clash struct {
	From, Last int
	Cards      []*DelveCard
	Enemies    []Enemy
	OpeningAuras
	Why    []string // what caused all that
	Spoils []Spoil
	Links  []Link
	Keeper bool
	Tired  bool
	Rested bool
	Danger int
}

// clashAt works out who you'd fight: every monster up to an empty place, a card that
// isn't one, or the end of the floor.
func (d *Delve) clashAt(from int) Clash {
	at := d.monstersFrom(from)
	m := &muster{Clash: Clash{From: from, Last: at[len(at)-1]}, d: d, at: at, kinds: map[DelveCardID]bool{}}
	for _, i := range at {
		m.kinds[d.Row[i].ID] = true
	}
	m.bold = d.Level - 1
	for _, i := range at {
		m.add(i)
	}
	if m.Keeper {
		m.addLate()
	}
	m.arrive()
	m.assessFight()
	if m.bold > 0 {
		m.because("Everyone hits %d harder, because of how deep you are", m.bold)
	}
	m.Enemies = lineUp(m.who)
	if m.Keeper {
		neverWaits(m.Enemies, d.Plan().Keeper.Kind().enemies(1)[0])
	}
	return m.Clash
}

// monstersFrom is the places of everyone who'd fight together. Nobody comes up or down
// the stairs to join in.
func (d *Delve) monstersFrom(from int) []int {
	var at []int
	for i := from; board.sameFloor(from, i) && d.Row[i] != nil && !d.Row[i].Given && d.Row[i].Kind().fights(); i++ {
		at = append(at, i)
	}
	return at
}

// arrive is how you are when you get there, which depends on the gaps you left.
func (m *muster) arrive() {
	m.Tired, m.Rested = m.d.Tired, m.d.Rested
	switch {
	case m.Tired:
		m.Yours = append(m.Yours, AuraStack{arrivingTired, 1})
		m.because("No gap since the last fight. You %s", arrivingTired.Kind().Text)
	case m.Rested:
		m.Yours = append(m.Yours, AuraStack{caughtBreath, 1})
		m.because("You caught your breath just before this. You %s", caughtBreath.Kind().Text)
	}
}

// muster is a Clash that's still being worked out.
type muster struct {
	Clash
	d     *Delve
	at    []int                // the places with monsters in them
	kinds map[DelveCardID]bool // which monsters those are
	bold  int                  // how much harder everyone hits
	who   []EnemyID            // in the same order as Auras
}

func (m *muster) because(format string, args ...any) {
	m.Why = append(m.Why, fmt.Sprintf(format, args...))
}

// join brings enemies into the fight, who all start with the same auras.
func (m *muster) join(ids []EnemyID, auras []AuraStack) {
	for _, id := range ids {
		if len(m.who) == mostRanked {
			return // there's no more room to wait
		}
		m.who = append(m.who, id)
		m.Auras = append(m.Auras, append(slices.Clone(auras), AuraStack{emboldened, m.bold}))
	}
}

// add brings in the monsters from one place, with whatever the board does to them.
func (m *muster) add(i int) {
	card := m.d.Row[i]
	m.Cards = append(m.Cards, card)
	s := &side{muster: m, card: card, k: card.Kind()}
	s.meetNeighbours(i)
	s.useTools()
	s.keepCompany()
	if s.k.Kind == KeeperCard {
		m.Keeper = true
		s.give(wellFed, m.d.Fed, "your sacrifices")
		s.give(collared, m.d.Collars, "the collars you found")
	}
	s.bringEveryone()
	if s.k.Becomes != "" {
		better := len(card.Pile)
		if len(m.kinds) > 1 {
			better++
		}
		m.Spoils = append(m.Spoils, Spoil{i, s.k.Becomes, min(TopLevel, card.Level+better)})
	}
}

// bringEveryone gives them whatever their level lets them do, and brings them into the
// fight.
func (s *side) bringEveryone() {
	first, led := len(s.who), []AuraStack(nil)
	for _, r := range s.k.gained(s.card.Level) {
		n := r.n.At(s.card.Level)
		if r.leader {
			led = append(led, AuraStack{r.aura, n})
			s.because("%s: one is %s, because of their level", s.card.Name(), strings.ToLower(r.aura.Kind().Name))
			continue
		}
		s.give(r.aura, n, "their level")
	}
	s.join(s.card.Who(), s.auras)
	if first < len(s.who) {
		s.Auras[first] = append(s.Auras[first], led...)
	}
}

// addLate brings in everyone you were still holding when you reached the Keeper.
func (m *muster) addLate() {
	late := m.d.waiting()
	for _, c := range late {
		m.join(c.Kind().enemies(1)[:1], nil)
	}
	if len(late) > 0 {
		m.because("%d you never faced will fight beside the Keeper", len(late))
	}
}

// side is the monsters from one card, and what the board does to them.
type side struct {
	*muster
	card  *DelveCard
	k     DelveCardKind
	auras []AuraStack
}

func (s *side) give(id AuraID, stacks int, why string) {
	if id != "" && stacks > 0 {
		s.auras = append(s.auras, AuraStack{id, stacks})
		s.because("%s: %s, because of %s", s.card.Name(), strings.ToLower(id.Kind().Name), why)
	}
}

// meetNeighbours is what the cards beside them do, apart from the other monsters
// in the fight.
func (s *side) meetNeighbours(i int) {
	for _, j := range s.d.beside(i) {
		if !slices.Contains(s.at, j) {
			s.changedBy(i, j)
		}
	}
	for _, near := range s.k.forEach {
		s.countEach(i, near)
	}
}

// changedBy is what one card does to the monsters beside it.
func (s *side) changedBy(i, j int) {
	other := s.d.Row[j]
	for _, near := range other.Kind().beside {
		if !s.k.matches(near.who) {
			continue
		}
		for _, r := range near.does {
			s.give(r.aura, r.n.At(other.Level), "the "+other.Kind().Name)
			s.link(i, j, r.n.At(other.Level) > 0)
		}
	}
}

// countEach is what they get for every neighbour of some kind that isn't in the fight.
func (s *side) countEach(i int, near nearby) {
	count := 0
	for _, j := range s.d.neighbours(i, near.who) {
		if !slices.Contains(s.at, j) {
			count++
			s.link(i, j, true)
		}
	}
	for _, r := range near.does {
		s.give(r.aura, count*r.n.At(s.card.Level), "the "+s.k.called(near.who)+" beside it")
	}
}

// link joins two places if one affects the other.
func (s *side) link(i, j int, affects bool) {
	if affects {
		s.Links = append(s.Links, Link{i, j})
	}
}

// useTools is what the tools you put on them do, to them and to you.
func (s *side) useTools() {
	for _, t := range s.card.Tools {
		for _, r := range t.Kind().onFight {
			s.useTool(t, r)
		}
	}
}

func (s *side) useTool(t *DelveCard, r rowDeed) {
	n := r.n.At(t.Level)
	if !r.yours {
		s.give(r.aura, n, "the "+t.Kind().Name)
		return
	}
	if n > 0 {
		s.Yours = append(s.Yours, AuraStack{r.aura, n})
	}
}

// keepCompany is what they get from any other kind of monster that's there.
func (s *side) keepCompany() {
	for _, p := range loaded.pairs {
		if p.On == s.card.ID && s.kinds[p.Cards[0]] && s.kinds[p.Cards[1]] {
			s.give(p.Aura, 1, "the company it keeps")
		}
	}
}

// waiting is the monsters you're still holding when you reach the Keeper.
func (d *Delve) waiting() []*DelveCard {
	var late []*DelveCard
	for _, c := range d.Hand {
		if c.Kind().Kind == Monsters && len(late) < mostWaiting {
			late = append(late, c)
		}
	}
	return late
}

// Worth is what a treasure on the board gives you when the round ends.
type Worth struct {
	Gold, Items, Collars int
	Links                []Link
}

func (d *Delve) worth(i int) Worth {
	c := d.Row[i]
	k := c.Kind()
	w := Worth{Gold: k.Gold.At(c.Level), Items: k.Items.At(c.Level), Collars: k.Collars.At(c.Level)}
	for _, near := range k.forEach {
		for _, j := range d.neighbours(i, near.who) {
			for _, r := range near.does {
				w.Gold += r.n.At(c.Level)
			}
			w.Links = append(w.Links, Link{i, j})
		}
	}
	return w
}

// neighbours is every card beside a place that matches something.
func (d *Delve) neighbours(i int, who string) []int {
	return slices.DeleteFunc(d.beside(i), func(j int) bool { return !d.Row[j].Kind().matches(who) })
}

// Ahead is what would happen if you walked the board now, apart from the fights
// themselves. It can't know what they'll cost you.
type Ahead struct {
	Clashes []Clash
	Prizes  []Payout
	Judged  []Judged
	Rests   []int    // empty places just before a fight, where you'd catch your breath
	Links   []string // how each place is joined to the one before it: "fight", "effect", or not at all
	Above   []string // and to the one above it

	// How each would change.
	Health, Threat, Strain, Gold, Items int

	Experience, Memories int

	Left int // items you'd have no room for

	Keeper bool // threat fills up on the way
	Dies   bool
}

// Ahead finds out by walking a copy of the board, and winning every fight. So it
// can't disagree with what really happens.
func (r *Run) Ahead() Ahead {
	if r.Delve == nil {
		return Ahead{}
	}
	n := len(r.Delve.Row)
	nothing := Ahead{Links: make([]string, n), Above: make([]string, n)}
	if !r.Between() || r.Delve.Phase != Placing && r.Delve.Phase != Walking {
		return nothing
	}
	v := newDelver(r.Person.clone(), r.Delve.clone(), r.seed)
	v.Delve.Phase, v.looking = Walking, true
	a, effects := v.walkAhead()
	a.Links, a.Above = nothing.Links, nothing.Above
	a.Prizes, a.Judged = v.prizes, v.judged
	for _, clash := range a.Clashes {
		effects = append(effects, clash.Links...)
	}
	for _, l := range effects {
		a.join(l, "effect")
	}
	for _, clash := range a.Clashes { // last, because being in one fight matters more
		a.join(Link{clash.From, clash.Last}, "fight")
	}
	a.Health, a.Threat, a.Strain = v.Health-r.Health, v.Threat-r.Threat, v.strains()-r.strains()
	a.Gold, a.Items = v.Delve.Gold-r.Delve.Gold, v.count(ItemFound)
	a.Left = v.leftBehind()
	a.Memories = v.Memories - r.Memories
	a.Experience = a.Memories*ExperienceFor + v.Experience - r.Experience
	return a
}

// join marks every place from one end of a link to the other. If there are stairs
// between them, one is above the other.
func (a *Ahead) join(l Link, how string) {
	from, to := min(l.From, l.To), max(l.From, l.To)
	if !board.sameFloor(from, to) {
		a.Above[to] = how
		return
	}
	for i := from + 1; i <= to; i++ {
		a.Links[i] = how
	}
}

// walkAhead walks to the end of the round, or as far as you'd get. It also returns
// which cards affected each other on the way, apart from in fights.
func (v *delver) walkAhead() (a Ahead, links []Link) {
	d := v.Delve
	atDoor := d.Door
	for v.outcome == Ongoing && d.Door == atDoor {
		i := d.next()
		if i == len(d.Row) {
			links = append(links, d.treasureLinks()...)
			v.gather()
			break
		}
		if i > d.At+1 && d.Row[i].Kind().fights() {
			a.Rests = append(a.Rests, i-1)
		}
		v.nextPlace()
		a.Clashes = append(a.Clashes, v.winAhead()...)
	}
	a.Keeper, a.Dies = d.Door != atDoor, v.outcome == Lost
	return a, links
}

// winAhead is the fight you've just reached, if there is one. You win it, but it can't know
// how, or what you'd leave standing.
func (v *delver) winAhead() []Clash {
	if v.met == nil {
		return nil
	}
	c := *v.met
	v.met = nil
	v.beat(nil, Fought{})
	return []Clash{c}
}

func (d *Delve) treasureLinks() []Link {
	var links []Link
	for i, c := range d.Row {
		if c != nil && !c.Given && c.Kind().Kind == Treasure {
			links = append(links, d.worth(i).Links...)
		}
	}
	return links
}
