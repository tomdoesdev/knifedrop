package sim

import (
	"errors"
	"math/rand/v2"
	"slices"
)

// Validate dimensions before arithmetic on a user-supplied recording.
func (b Board) Validate() error {
	return invalidIf(b.Wide < 1 || b.Floors < 1 || b.Wide > 64 || b.Floors > 64, "board columns and rows must each be 1 to 64")
}

// CheckDeal also validates incoming coverage: every card can be reached
// by at least one ordinary route, even without spending a monster.
func (b Board) CheckDeal(cat *Catalog, row []*DelveCard, links [][]int) error {
	if err := b.Validate(); err != nil {
		return err
	}
	if len(row) != b.Places() || len(links) != b.Places()-b.Wide {
		return errors.New("wrong number of stair cards or forks")
	}
	if !cat.ValidStairCards(row) {
		return errors.New("invalid stair card")
	}
	for r := 0; r < b.Floors-1; r++ {
		if err := b.checkForks(cat, row, links, r); err != nil {
			return err
		}
	}
	return nil
}

func (b Board) checkForks(cat *Catalog, row []*DelveCard, links [][]int, r int) error {
	reached := make([]bool, b.Wide)
	for _, i := range b.onFloor(r) {
		if !b.validFork(cat, row, links[i], i) {
			return errors.New("invalid or empty stair fork")
		}
		for _, j := range links[i] {
			reached[j] = true
		}
	}
	return invalidIf(slices.Contains(reached, false), "unreachable stair slot")
}

func (b Board) validFork(cat *Catalog, row []*DelveCard, link []int, i int) bool {
	next := b.Wide * (b.floorOf(i) + 1)
	kind := row[i].kind(cat).Opens
	seen := make([]bool, b.Wide)
	for _, j := range link {
		if j < 0 || j >= b.Wide || seen[j] {
			return false
		}
		if kind != "" && row[next+j].kind(cat).Kind != kind {
			return false
		}
		seen[j] = true
	}
	return len(link) > 0
}

// ValidStairDeck also applies to scripted draws and saved decks, which
// bypass the Lua level checks.
func (cat *Catalog) ValidStairDeck(deck []*DelveCard) bool {
	return !slices.ContainsFunc(deck, func(c *DelveCard) bool { return c == nil || c.Fixed || !c.kind(cat).dealable() })
}

// ValidStairCards checks loose cards in exact hands and rows.
func (cat *Catalog) ValidStairCards(cards []*DelveCard) bool {
	return !slices.ContainsFunc(cards, func(c *DelveCard) bool { return !stairCard(cat, c) })
}

func stairCard(cat *Catalog, c *DelveCard) bool {
	if c == nil || c.Fixed {
		return false
	}
	k := c.kind(cat)
	return k.Kind == Treasure || k.dealable()
}

// Loot can appear in a scripted preview. Random draws exclude it, along
// with Keepers, elites and the effects of surviving summons.
func (k DelveCardKind) dealable() bool {
	return k.Kind == Monsters && len(k.Classes) == 0 || k.Kind == Prize || k.Kind == Happening && k.StandsFor == ""
}

func (v *delver) enterStair(s DelveStart) {
	d := v.Delve
	if s.Shape == (Board{}) {
		s.Shape = DefaultBoard
	}
	d.Stair = &Stair{Shape: s.Shape}
	for _, link := range s.Links {
		d.Stair.Links = append(d.Stair.Links, slices.Clone(link))
	}
	if !s.Exact {
		v.descend()
		return
	}
	d.line(s.Path)
	d.Level = max(1, s.Level)
	v.startStair()
	for _, c := range s.Row {
		d.Row = append(d.Row, v.stairCopy(c))
	}
	for _, c := range s.Hand {
		d.Hand = append(d.Hand, v.stairCopy(c))
	}
	d.Deck = nil
	for _, id := range s.Deck {
		d.Deck = append(d.Deck, d.newCard(id.ID, id.Level))
	}
}

func (v *delver) stairCopy(c *DelveCard) *DelveCard {
	t := v.Delve.newCard(c.ID, c.Level)
	t.Band = slices.Clone(c.Band)
	if len(t.Band) == 0 {
		v.stairTeam(t)
	}
	return t
}

// Freeze visible teams for the whole deal. More alert changes the roles in
// the next deal rather than silently enlarging an already previewed fight.
func (v *delver) stairTeam(c *DelveCard) {
	if c.kind(v.Catalog).Kind != Monsters {
		return
	}
	// Retained monsters only pay for levels gained outside alert upgrades.
	if more := leastLevel(v.Delve.Alert) - c.Level; more > 0 {
		c.Level += more
		c.Free += more
	}
	teams := c.kind(v.Catalog).Teams
	c.Band = slices.Clone(teams[min(v.Delve.Alert/2, len(teams)-1)])
}

func (v *delver) startStair() {
	d := v.Delve
	d.Round++
	d.SetOut = v.Health
	d.At, d.Phase, d.Alert, d.Row = -1, Placing, d.Seen, nil
	v.emit(Event{Kind: RoundBegan, Amount: d.Round})
	if d.guarded() {
		g := d.newCard(d.Heading().Guard, guardLevel(d.Level))
		v.stairTeam(g)
		g.Fixed = true
		d.Stair.Guard = g
	}
	for _, c := range d.Hand {
		v.stairTeam(c)
	}
}

func (v *delver) dealStair() {
	d := v.Delve
	v.startStair()
	for len(d.Hand) < StairHand {
		monster := len(d.Hand) > 0 && d.Hand[0].kind(v.Catalog).Kind != Monsters
		c := v.drawSlot(func(k DelveCardKind) bool { return (k.Kind == Monsters) == monster })
		d.Hand = append(d.Hand, c)
	}
	b := d.Stair.Shape
	var need DelveKind
	for range b.Floors {
		need = v.dealRow(need)
	}
	for r := 0; r < b.Floors-1; r++ {
		d.Stair.Links = append(d.Stair.Links, d.forks(r, v.luck())...)
	}
}

// drawSlot searches the remaining deck before refilling. Ineligible cards
// stay available for later threat tiers. Never reroll until a match appears.
func (v *delver) drawSlot(want func(DelveCardKind) bool) *DelveCard {
	d := v.Delve
	eligible := func(c *DelveCard) bool { return c.kind(v.Catalog).Appears(d.Seen) && want(c.kind(v.Catalog)) }
	i := slices.IndexFunc(d.Deck, eligible)
	if i < 0 {
		d.refill()
		shuffled(v.luck(), d.Deck)
		v.emit(Event{Kind: DeckRefilled})
		i = slices.IndexFunc(d.Deck, eligible)
	}
	if i < 0 {
		return nil
	}
	c := d.Deck[i]
	d.Deck = slices.Delete(d.Deck, i, i+1)
	v.stairTeam(c)
	return c
}

// Reserve destinations before filling the rest of the row. One restricted
// source per row leaves enough free sources to cover every remaining target.
func (v *delver) dealRow(need DelveKind) DelveKind {
	d := v.Delve
	w := d.Stair.Shape.Wide
	row := make([]*DelveCard, 0, w)
	var next DelveKind
	for i := range w {
		c := v.drawSlot(func(k DelveCardKind) bool {
			return allows(k, next, need, i)
		})
		if c == nil {
			panic("dungeon deck cannot satisfy stair links")
		}
		row = append(row, c)
		if c.kind(v.Catalog).Opens != "" {
			next = c.kind(v.Catalog).Opens
		}
	}
	shuffled(v.luck(), row)
	d.Row = append(d.Row, row...)
	return next
}

// Each source gets one distinct destination. Assign constrained sources
// first, then add alternative links without weakening those constraints.
func (d *Delve) forks(r int, luck *rand.Rand) [][]int {
	b := d.Stair.Shape
	row := b.onFloor(r)
	used := make([]bool, b.Wide)
	out := make([][]int, b.Wide)
	slices.SortStableFunc(row, func(i, j int) int {
		return oneIf(d.Row[j].kind(d.Catalog).Opens != "") - oneIf(d.Row[i].kind(d.Catalog).Opens != "")
	})
	for _, i := range row {
		candidates := luck.Perm(b.Wide)
		kind := d.Row[i].kind(d.Catalog).Opens
		candidates = slices.DeleteFunc(candidates, func(j int) bool { return kind != "" && d.Row[(r+1)*b.Wide+j].kind(d.Catalog).Kind != kind })
		k := slices.IndexFunc(candidates, func(j int) bool { return !used[j] })
		candidates[0], candidates[k] = candidates[k], candidates[0]
		used[candidates[0]] = true
		link := candidates[:min(len(candidates), 2+luck.IntN(2))]
		slices.Sort(link)
		out[i%b.Wide] = link
	}
	return out
}

// Two reserved outlets keep a restricted fork a choice when width permits.
func allows(k DelveCardKind, next, need DelveKind, i int) bool {
	return (k.Opens == "" || next == "") && (need == "" || i >= 2 || k.Kind == need)
}
