package sim

import (
	"fmt"
	"slices"
	"strings"
)

func (c *DelveCard) conducts() bool { return c.Kind().Conducts && !c.Given }

// beside is every card that can affect the one in a place: the one on each side,
// and if that one conducts, the next one along too, and so on. An empty place
// breaks the chain, and so does a face-down card.
func beside(row []*DelveCard, i int) []int {
	var found []int
	for _, way := range []int{-1, 1} {
		for j := i + way; j >= 0 && j < len(row) && row[j] != nil && !row[j].Given; j += way {
			found = append(found, j)
			if !row[j].conducts() {
				break
			}
		}
	}
	return found
}

func (c *DelveCard) noisy() bool { return c.Kind().Noisy && !c.quiet() }

// putOut is whether there's water beside a fire.
func putOut(row []*DelveCard, i int) bool {
	return row[i].Kind().has(fire) && slices.ContainsFunc(beside(row, i), func(j int) bool { return row[j].Kind().has(water) })
}

func alight(row []*DelveCard, i int) bool { return row[i].Kind().has(fire) && !putOut(row, i) }

// Link is two places where one card is affecting the other.
type Link struct{ From, To int }

// Spoil is what a card will turn into once you've dealt with it.
type Spoil struct {
	Place int
	ID    DelveCardID
	Level int
}

// AuraStack is an aura someone starts a fight with.
type AuraStack struct {
	Aura   AuraID
	Stacks int
}

// Clash is everyone you'd fight together from one place in the row, and what the
// row does to them and you.
type Clash struct {
	From, Last int
	Cards      []*DelveCard
	Enemies    []Enemy
	Auras      [][]AuraStack // for each enemy
	Yours      []AuraStack
	Why        []string // what caused all that
	Spoils     []Spoil
	Links      []Link
	Keeper     bool
}

// clashAt works out who you'd fight: every monster up to an empty place, or a
// card that isn't one and doesn't conduct.
func (d *Delve) clashAt(from int) Clash {
	at := monstersFrom(d.Row, from)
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
	if m.bold > 0 {
		m.because("Everyone hits %d harder, because of how deep you are", m.bold)
	}
	m.Enemies = lineUp(m.who)
	if m.Keeper {
		neverWaits(m.Enemies, d.Plan().Keeper.Kind().enemies(1)[0])
	}
	return m.Clash
}

// monstersFrom is the places of everyone who'd fight together.
func monstersFrom(row []*DelveCard, from int) []int {
	var at []int
	for i := from; i < len(row) && row[i] != nil && !row[i].Given; i++ {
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
	for _, g := range s.k.gains(s.level) {
		if g.Leader {
			led = append(led, AuraStack{g.Aura, 1})
			s.because("%s: one is %s, because of their level", s.card.Name(), strings.ToLower(g.Aura.Kind().Name))
			continue
		}
		s.give(g.Aura, 1, "their level")
	}
	s.join(s.card.Who(), s.auras)
	if first < len(s.who) {
		s.Auras[first] = append(s.Auras[first], led...)
	}
}

// standOn is for monsters you've put in a place where something was waiting. It's in
// the fight now.
func (m *muster) standOn(id GroundID) {
	if id == "" || id.Kind().Fight == "" {
		return
	}
	g := id.Kind()
	m.Yours = append(m.Yours, AuraStack{g.Fight, 1})
	m.because("You fight on the %s, which puts these in your deck for the fight: %s", g.Name, cardNames(g.Fight.Kind().cards, loaded.cards))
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
	row := s.d.Row
	canRise := s.k.Kind == Monsters && s.card.Level < TopLevel
	noise, treasure := 0, 0
	for _, j := range beside(row, i) {
		if slices.Contains(s.at, j) {
			continue
		}
		noise += s.link(i, j, canRise && row[j].noisy())
		treasure += s.link(i, j, s.k.LovesTreasure != "" && row[j].Kind().Kind == Treasure)
		s.helpedBy(i, j)
	}
	if noise > 0 {
		s.level++
		s.because("%s: a level higher, because of the noise beside it", s.card.Name())
	}
	s.give(s.k.LovesTreasure, treasure, "the treasure beside it")
}

// helpedBy is for a card that gives an aura to any monsters beside it.
func (s *side) helpedBy(i, j int) {
	other := s.d.Row[j].Kind()
	helps := other.BesideMonsters != "" && !putOut(s.d.Row, j)
	if helps {
		s.give(other.BesideMonsters, 1, "the "+other.Name)
	}
	s.link(i, j, helps)
}

// link joins two places if one affects the other, and counts how many it joined.
func (s *side) link(i, j int, affects bool) int {
	if !affects {
		return 0
	}
	s.Links = append(s.Links, Link{i, j})
	return 1
}

// useTools is what the tools you put on them do, to them and to you.
func (s *side) useTools() {
	for _, t := range s.card.Tools {
		tool := t.Kind()
		stacks := max(1, tool.Stacks.At(t.Level))
		s.give(tool.MonstersGet, stacks, "the "+tool.Name)
		if tool.YouGet != "" {
			s.Yours = append(s.Yours, AuraStack{tool.YouGet, stacks})
		}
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
	row := d.Row
	c, k := row[i], row[i].Kind()
	level, more, spoiled, matching := c.Level, 0, 0, 0
	var w Worth
	for _, j := range beside(row, i) {
		other := row[j].Kind()
		spoils := spoiling(row, j)
		same := k.Matching > 0 && row[j].ID == c.ID
		if same {
			matching++
		}
		level += other.Raises
		more += other.Enriches
		spoiled = max(spoiled, spoils)
		if same || other.Raises > 0 || other.Enriches > 0 || spoils > 0 {
			w.Links = append(w.Links, Link{i, j})
		}
	}
	times := func(n int) int { return n * (100 + more) * (100 - spoiled) / 10000 }
	alone := times(k.Gold.At(level) + k.Matching*matching)
	w.Gold = times(k.Gold.At(level) + k.Matching*matching + d.under(i))
	w.Items, w.Collars, w.Under = times(k.Items.At(level)), times(k.Collars.At(level)), w.Gold-alone
	return w
}

// under is the gold that was waiting in a place. It becomes part of any treasure that
// ends up there.
func (d *Delve) under(i int) int {
	if d.Grounds[i] == "" {
		return 0
	}
	return d.Grounds[i].Kind().Gold.At(d.Level)
}

// spoiling is how much a card takes off the treasure beside it, in percent. A
// fire that's been put out does nothing.
func spoiling(row []*DelveCard, i int) int {
	if putOut(row, i) {
		return 0
	}
	return row[i].Kind().Spoils
}

// Ahead is what would happen if you walked the row now, apart from the fights
// themselves. It can't know what they'll cost you.
type Ahead struct {
	Clashes []Clash
	Links   [Places]string // how each place is joined to the one before it: "fight", "effect", or not at all

	// How each would change.
	Health, Threat, Strain, Gold, Items int

	Left int // items you'd have no room for

	Keeper bool // threat fills up on the way
	Dies   bool
}

// Ahead finds out by walking a copy of the row, and winning every fight. So it
// can't disagree with what really happens.
func (r *Run) Ahead() Ahead {
	if !r.Between() || r.Delve.Phase == Routing {
		return Ahead{}
	}
	v := newDelver(r.Person.clone(), r.Delve.clone(), r.seed)
	v.Delve.Phase = Walking
	a, effects := v.walkAhead()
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
	return a
}

// join marks every place from one end of a link to the other.
func (a *Ahead) join(l Link, how string) {
	for i := min(l.From, l.To) + 1; i <= max(l.From, l.To); i++ {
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
		if i == Places {
			links = append(links, d.treasureLinks()...)
			v.gather()
			break
		}
		links = append(links, waterLinks(d.Row, i)...)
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
func waterLinks(row []*DelveCard, i int) []Link {
	if row[i] == nil || !putOut(row, i) {
		return nil
	}
	var links []Link
	for _, j := range beside(row, i) {
		if row[j].Kind().has(water) {
			links = append(links, Link{i, j})
		}
	}
	return links
}
