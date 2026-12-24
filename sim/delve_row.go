package sim

import (
	"fmt"
	"slices"
	"strings"
)

func (c *DelveCard) conducts() bool { return c.Kind().Conducts && !c.Given }

// beside is every card that can affect the one in a place: the one on each side,
// and if that one conducts, the next one along too, and so on. An empty place
// breaks the chain, and so do a face-down card and the end of a floor.
func (d *Delve) beside(i int) []int {
	row, b := d.Row, d.board()
	var found []int
	for _, way := range []int{-1, 1} {
		for j := i + way; b.sameFloor(i, j) && row[j] != nil && !row[j].Given; j += way {
			found = append(found, j)
			if !row[j].conducts() {
				break
			}
		}
	}
	return found
}

// putOut is whether there's water beside a fire.
func (d *Delve) putOut(i int) bool {
	return d.Row[i].Kind().has(fire) && slices.ContainsFunc(d.beside(i), func(j int) bool { return d.Row[j].Kind().has(water) })
}

// neighbours is every card beside a place that matches something. A fire that's been put
// out isn't one any more.
func (d *Delve) neighbours(i int, who string) []int {
	return slices.DeleteFunc(d.beside(i), func(j int) bool {
		return !d.Row[j].Kind().matches(who) || who == fire && d.putOut(j)
	})
}

// doneBy is everything that one card does to another that's beside it. A fire that's been
// put out does nothing.
func (d *Delve) doneBy(j int, to *DelveCard) []rowDeed {
	if d.putOut(j) {
		return nil
	}
	var all []rowDeed
	for _, near := range d.Row[j].Kind().beside {
		if to.Kind().matches(near.who) {
			all = append(all, d.Row[j].able(near.does)...)
		}
	}
	return all
}

// able leaves out anything that a card can't do at its level, or because it's quiet.
func (c *DelveCard) able(all []rowDeed) []rowDeed {
	return slices.DeleteFunc(slices.Clone(all), func(r rowDeed) bool { return r.n.At(c.Level) == 0 || r.disturbs && c.quiet() })
}

// Link is two places where one card is affecting the other.
type Link struct{ From, To int }

// Spoil is what a card will turn into once you've dealt with it.
type Spoil struct {
	Place int
	ID    DelveCardID
	Level int
}

// Clash is everyone you'd fight together from one place in the row, and what the
// row does to them and you.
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
	Danger int
}

// clashAt works out who you'd fight: every monster up to an empty place, or a
// card that isn't one and doesn't conduct.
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
	for _, id := range d.Pending {
		m.Yours = append(m.Yours, AuraStack{id, 1})
	}
	if d.Tired {
		m.Tired = true
		m.Yours = append(m.Yours, AuraStack{arrivingTired, 1})
		m.because("No gap since the previous fight. You %s", arrivingTired.Kind().Text)
	}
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
	row, b := d.Row, d.board()
	var at []int
	for i := from; b.sameFloor(from, i) && row[i] != nil && !row[i].Given; i++ {
		if row[i].Kind().fights() {
			at = append(at, i)
		} else if !row[i].conducts() {
			break
		}
	}
	return at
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

// add brings in the monsters from one place, with whatever the row does to them.
func (m *muster) add(i int) {
	card := m.d.Row[i]
	m.Cards = append(m.Cards, card)
	m.standOn(m.d.Grounds[i])
	s := &side{muster: m, card: card, k: card.Kind(), level: card.Level}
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
		m.Spoils = append(m.Spoils, Spoil{i, s.k.Becomes, min(TopLevel, s.level+better)})
	}
}

// bringEveryone gives them whatever their level lets them do, and brings them into the
// fight.
func (s *side) bringEveryone() {
	first, led := len(s.who), []AuraStack(nil)
	for _, r := range s.k.gained(s.level) {
		n := r.n.At(s.level)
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

// standOn is for monsters you've put in a place where something was waiting. It's in
// the fight now.
func (m *muster) standOn(id GroundID) {
	if id == "" || id.Kind().onFight == nil {
		return
	}
	g := id.Kind()
	m.Yours = append(m.Yours, g.yours(m.d.Level)...)
	m.because("You fight on the %s, which puts these in your deck for the fight: %s", g.Name, cardNames(g.deck(m.d.Level), loaded.cards))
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

// side is the monsters from one card, and what the row does to them.
type side struct {
	*muster
	card  *DelveCard
	k     DelveCardKind
	level int // which noise can raise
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
	disturbed := false
	for _, j := range s.d.beside(i) {
		if !slices.Contains(s.at, j) {
			disturbed = s.changedBy(i, j) || disturbed
		}
	}
	if disturbed {
		s.level++
		s.because("%s: a level higher, because of the noise beside it", s.card.Name())
	}
	for _, near := range s.k.forEach {
		s.countEach(i, near)
	}
}

// changedBy is what one card does to the monsters beside it. It returns whether it
// disturbs them, which only matters once.
func (s *side) changedBy(i, j int) (disturbed bool) {
	other := s.d.Row[j]
	canRise := s.k.Kind == Monsters && s.card.Level < TopLevel
	for _, r := range s.d.doneBy(j, s.card) {
		s.give(r.aura, r.n.At(other.Level), "the "+other.Kind().Name)
		disturbed = disturbed || r.disturbs && canRise
		s.link(i, j, r.aura != "" || r.disturbs && canRise)
	}
	return disturbed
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

// Worth is what a treasure in the row gives you when the round ends.
type Worth struct {
	Gold, Items, Collars int
	Under                int // how much of the gold was waiting in that place
	Links                []Link
}

func (d *Delve) worth(i int) Worth {
	k := d.Row[i].Kind()
	var w Worth
	a := appraisal{level: d.Row[i].Level}
	for _, j := range d.beside(i) {
		if d.appraise(&a, i, j) {
			w.Links = append(w.Links, Link{i, j})
		}
	}
	alone := a.of(k.Gold.At(a.level) + a.extra)
	w.Gold = a.of(k.Gold.At(a.level) + a.extra + d.under(i))
	w.Items, w.Collars, w.Under = a.of(k.Items.At(a.level)), a.of(k.Collars.At(a.level)), w.Gold-alone
	return w
}

// of is how much of something you'd really get.
func (a appraisal) of(n int) int { return n * (100 + a.more) * (100 - a.less) / 10000 }

// appraise counts what one card does for a treasure beside it, and says whether it has
// anything to do with it. It can without making a difference, if something else spoils
// the treasure more.
func (d *Delve) appraise(a *appraisal, i, j int) bool {
	c := d.Row[i]
	done := d.doneBy(j, c)
	a.addAll(done, d.Row[j].Level)
	affects := len(done) > 0
	for _, near := range c.Kind().forEach {
		if slices.Contains(d.neighbours(i, near.who), j) {
			a.addAll(near.does, c.Level)
			affects = true
		}
	}
	return affects
}

func (a *appraisal) addAll(all []rowDeed, level int) {
	for _, r := range all {
		r.appraise(a, r.n.At(level))
	}
}

// under is the gold that was waiting in a place. It becomes part of any treasure that
// ends up there.
func (d *Delve) under(i int) int {
	if d.Grounds[i] == "" {
		return 0
	}
	return d.Grounds[i].Kind().Gold.At(d.Level)
}

// Ahead is what would happen if you walked the row now, apart from the fights
// themselves. It can't know what they'll cost you.
type Ahead struct {
	Clashes []Clash
	Prizes  []Payout
	Links   []string // how each place is joined to the one before it: "fight", "effect", or not at all
	Above   []string // and to the one above it

	// How each would change.
	Health, Threat, Strain, Gold, Items int

	Left int // items you'd have no room for

	Keeper bool // threat fills up on the way
	Dies   bool
}

// Ahead finds out by walking a copy of the row, and winning every fight. So it
// can't disagree with what really happens.
func (r *Run) Ahead() Ahead {
	if r.Delve == nil {
		return Ahead{}
	}
	n := len(r.Delve.Row)
	nothing := Ahead{Links: make([]string, n), Above: make([]string, n)}
	if !r.Between() || r.Delve.Phase == Routing {
		return nothing
	}
	v := newDelver(r.Person.clone(), r.Delve.clone(), r.seed)
	v.Delve.Phase = Walking
	a, effects := v.walkAhead()
	a.Links, a.Above = nothing.Links, nothing.Above
	a.Prizes = v.prizes
	for _, clash := range a.Clashes {
		effects = append(effects, clash.Links...)
	}
	for _, l := range effects {
		a.join(v.Delve.board(), l, "effect")
	}
	for _, clash := range a.Clashes { // last, because being in one fight matters more
		a.join(v.Delve.board(), Link{clash.From, clash.Last}, "fight")
	}
	a.Health, a.Threat, a.Strain = v.Health-r.Health, v.Threat-r.Threat, v.strains()-r.strains()
	a.Gold, a.Items = v.Delve.Gold-r.Delve.Gold, v.count(ItemFound)
	a.Left = v.leftBehind()
	return a
}

// join marks every place from one end of a link to the other. If there are stairs
// between them, one is above the other.
func (a *Ahead) join(b Board, l Link, how string) {
	from, to := min(l.From, l.To), max(l.From, l.To)
	if !b.sameFloor(from, to) {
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
		links = append(links, d.waterLinks(i)...)
		v.nextPlace()
		if v.met != nil {
			a.Clashes = append(a.Clashes, *v.met)
			v.met, d.Pending = nil, nil
			v.beat(nil) // it can't know what you'd leave standing
		}
	}
	a.Keeper, a.Dies = d.Door != atDoor, v.outcome == Lost
	return a, links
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

// waterLinks is whatever's putting out the fire in a place, if anything is.
func (d *Delve) waterLinks(i int) []Link {
	if d.Row[i] == nil || !d.putOut(i) {
		return nil
	}
	var links []Link
	for _, j := range d.beside(i) {
		if d.Row[j].Kind().has(water) {
			links = append(links, Link{i, j})
		}
	}
	return links
}
