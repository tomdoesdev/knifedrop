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
func (r *Run) clashAt(from int) Clash {
	d := r.Delve
	row := d.Row
	c := Clash{From: from}
	var at []int
	for i := from; i < len(row) && row[i] != nil && !row[i].Given; i++ {
		if row[i].Kind().fights() {
			at = append(at, i)
		} else if !row[i].conducts() {
			break
		}
	}
	c.Last = at[len(at)-1]
	kinds := map[DelveCardID]bool{}
	for _, i := range at {
		kinds[row[i].ID] = true
	}
	why := func(format string, args ...any) { c.Why = append(c.Why, fmt.Sprintf(format, args...)) }

	// Later levels, and more threat, make everything hit harder.
	bold := d.Level - 1 + d.Seen/2
	var who []EnemyID
	join := func(ids []EnemyID, auras []AuraStack) {
		for _, id := range ids {
			if len(who) == mostRanked {
				return // there's no more room to wait
			}
			who = append(who, id)
			c.Auras = append(c.Auras, append(slices.Clone(auras), AuraStack{emboldened, bold}))
		}
	}
	for _, i := range at {
		card, k := row[i], row[i].Kind()
		c.Cards = append(c.Cards, card)
		var near []int
		for _, j := range beside(row, i) {
			if !slices.Contains(at, j) {
				near = append(near, j)
			}
		}
		level, auras := card.Level, []AuraStack{}
		give := func(id AuraID, stacks int, because string) {
			if id != "" && stacks > 0 {
				auras = append(auras, AuraStack{id, stacks})
				why("%s: %s, because of %s", card.Name(), strings.ToLower(id.Kind().Name), because)
			}
		}
		noise, treasure := false, 0
		for _, j := range near {
			other := row[j].Kind()
			if row[j].noisy() && k.Kind == Monsters && card.Level < TopLevel {
				noise = true
				c.Links = append(c.Links, Link{i, j})
			}
			if other.Kind == Treasure && k.LovesTreasure != "" {
				treasure++
				c.Links = append(c.Links, Link{i, j})
			}
			if other.BesideMonsters != "" && !putOut(row, j) {
				give(other.BesideMonsters, 1, "the "+other.Name)
				c.Links = append(c.Links, Link{i, j})
			}
		}
		if noise {
			level++
			why("%s: a level higher, because of the noise beside it", card.Name())
		}
		give(k.LovesTreasure, treasure, "the treasure beside it")
		for _, t := range card.Tools {
			tool := t.Kind()
			give(tool.MonstersGet, max(1, tool.Stacks.At(t.Level)), "the "+tool.Name)
			if tool.YouGet != "" {
				c.Yours = append(c.Yours, AuraStack{tool.YouGet, max(1, tool.Stacks.At(t.Level))})
			}
		}
		for _, p := range loaded.pairs {
			if p.On == card.ID && kinds[p.Cards[0]] && kinds[p.Cards[1]] {
				give(p.Aura, 1, "the company it keeps")
			}
		}
		if m := card.merged(); m != nil {
			give(m.Aura, m.Stacks, "how many there are")
		}
		if k.Kind == KeeperCard {
			c.Keeper = true
			give(wellFed, d.Fed, "your sacrifices")
			give(collared, d.Collars, "the collars you found")
		}
		join(card.who(level), auras)
		if k.Becomes != "" {
			better := len(card.Pile)
			if len(kinds) > 1 {
				better++
			}
			c.Spoils = append(c.Spoils, Spoil{i, k.Becomes, min(TopLevel, level+better)})
		}
	}
	if c.Keeper {
		late := d.waiting()
		for _, m := range late {
			join(m.Kind().enemies(1)[:1], nil)
		}
		if len(late) > 0 {
			why("%d you never faced will fight beside the Keeper", len(late))
		}
	}
	for _, id := range d.Pending {
		c.Yours = append(c.Yours, AuraStack{id, 1})
	}
	if bold > 0 {
		why("Everyone hits %d harder, because of how deep you are and how high threat is", bold)
	}
	c.Enemies = singleFile(who)
	if c.Keeper {
		neverWaits(c.Enemies, d.Plan().Keeper.Kind().enemies(1)[0])
	}
	return c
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
	Links                []Link
}

func worth(row []*DelveCard, i int) Worth {
	c, k := row[i], row[i].Kind()
	level, more, spoiled, matching := c.Level, 0, 0, 0
	var w Worth
	for _, j := range beside(row, i) {
		other := row[j].Kind()
		spoils := other.Spoils
		if other.has(fire) && !alight(row, j) {
			spoils = 0
		}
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
	w.Gold, w.Items, w.Collars = times(k.Gold.At(level)+k.Matching*matching), times(k.Items.At(level)), times(k.Collars.At(level))
	return w
}

// Ahead is what would happen if you walked the row now, apart from the fights
// themselves. It can't know what they'll cost you.
type Ahead struct {
	Clashes []Clash
	Links   [Places]string // how each place is joined to the one before it: "fight", "effect", or not at all

	// How each would change.
	Health, Threat, Strain, Gold, Items int

	Keeper bool // threat fills up on the way
	Dies   bool
}

// Ahead finds out by walking a copy of the run, and winning every fight. So it
// can't disagree with what really happens.
func (r *Run) Ahead() Ahead {
	if r.Delve == nil || !r.Between() || r.Delve.Phase == Resting {
		return Ahead{}
	}
	you := r.Person.clone()
	c := &Run{Person: you, Fight: noFight(you), Outcome: Ongoing, seed: r.seed, Delve: r.Delve.clone(), ahead: &Ahead{}}
	d, a := c.Delve, c.ahead
	d.Phase = Walking
	var links []Link
	for c.Outcome == Ongoing && !a.Keeper {
		i := d.next()
		if i == Places || d.Row[i] != nil && !d.Row[i].Given && d.Row[i].Kind().Kind == KeyCard {
			row := d.Row[:i]
			for j, card := range row {
				if card != nil && !card.Given && card.Kind().Kind == Treasure {
					links = append(links, worth(row, j).Links...)
				}
			}
			c.gather(row)
			break
		}
		if d.Row[i] != nil && putOut(d.Row, i) {
			for _, j := range beside(d.Row, i) {
				if d.Row[j].Kind().has(water) {
					links = append(links, Link{i, j})
				}
			}
		}
		c.nextPlace()
	}
	for _, clash := range a.Clashes {
		links = append(links, clash.Links...)
	}
	join := func(l Link, how string) {
		for i := min(l.From, l.To) + 1; i <= max(l.From, l.To); i++ {
			a.Links[i] = how
		}
	}
	for _, l := range links {
		join(l, "effect")
	}
	for _, clash := range a.Clashes {
		join(Link{clash.From, clash.Last}, "fight")
	}
	a.Health, a.Threat, a.Strain = you.Health-r.Health, you.Attention-r.Attention, countOf(Strain, you.Added)-countOf(Strain, r.Added)
	a.Gold, a.Items = d.Gold-r.Delve.Gold, len(you.Pack)-len(r.Pack)
	a.Dies = c.Outcome == Lost
	return *a
}
