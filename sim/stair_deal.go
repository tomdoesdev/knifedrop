package sim

import (
	"errors"
	"math/rand/v2"
	"slices"
)

// Validate dimensions before arithmetic on a user-supplied recording.
func (b Board) Validate() error {
	if b.Wide < 1 || b.Floors < 1 || b.Wide > 64 || b.Floors > 64 {
		return errors.New("board columns and rows must each be 1 to 64")
	}
	return nil
}

// CheckDeal also validates incoming coverage: every card can be reached
// by at least one ordinary route, even without spending a monster.
func (b Board) CheckDeal(row []*DelveCard, links [][]int) error {
	if err := b.Validate(); err != nil {
		return err
	}
	if len(row) != b.Places() || len(links) != b.Places()-b.Wide {
		return errors.New("wrong number of stair cards or forks")
	}
	if !ValidStairCards(row) {
		return errors.New("invalid stair card")
	}
	for r := 0; r < b.Floors-1; r++ {
		if err := b.checkForks(row, links, r); err != nil {
			return err
		}
	}
	return nil
}

func (b Board) checkForks(row []*DelveCard, links [][]int, r int) error {
	reached := make([]bool, b.Wide)
	for _, i := range b.onFloor(r) {
		if !b.validFork(row, links[i], i) {
			return errors.New("invalid or empty stair fork")
		}
		for _, j := range links[i] {
			reached[j] = true
		}
	}
	if slices.Contains(reached, false) {
		return errors.New("unreachable stair slot")
	}
	return nil
}

func (b Board) validFork(row []*DelveCard, link []int, i int) bool {
	next := b.Wide * (b.floorOf(i) + 1)
	kind := row[i].Kind().Opens
	seen := make([]bool, b.Wide)
	for _, j := range link {
		if j < 0 || j >= b.Wide || seen[j] {
			return false
		}
		if kind != "" && row[next+j].Kind().Kind != kind {
			return false
		}
		seen[j] = true
	}
	return len(link) > 0
}

// ValidStairCards excludes things that need the old placement rules.
func ValidStairCards(cards []*DelveCard) bool {
	return !slices.ContainsFunc(cards, func(c *DelveCard) bool { return !stairCard(c) })
}

func stairCard(c *DelveCard) bool {
	if c == nil || c.Fixed || c.Forced || len(c.Pile) > 0 || c.Given != nil {
		return false
	}
	return c.Kind().UsableOnStair()
}

// UsableOnStair allows previews and generation to use the same pool.
func (k DelveCardKind) UsableOnStair() bool {
	return k.Kind == Monsters || k.Kind == Prize || k.Kind == Treasure || k.Kind == Happening && k.Gamble == nil && !k.keepsCards()
}

// Exact deals bypass random layout but use normal band selection and guards.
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
	d.trimDeck()
}

func (v *delver) stairCopy(c *DelveCard) *DelveCard {
	t := v.Delve.newCard(c.ID, c.Level)
	t.Band, t.Size = slices.Clone(c.Band), c.Size
	if len(t.Band) == 0 {
		v.stairTeam(t)
	}
	return t
}

// Freeze visible teams for the whole deal. More alert changes the roles in
// the next deal rather than silently enlarging an already previewed fight.
func (v *delver) stairTeam(c *DelveCard) {
	if c.Kind().Kind != Monsters {
		return
	}
	// Teams are authored for alert tiers. Avoid rolling a legacy band
	// only to overwrite it, or upgrading the same retained copy twice.
	if more := leastLevel(v.Delve.Alert) - c.Level; more > 0 {
		c.Level += more
		c.Free += more
	}
	c.Roused = v.Delve.Alert
	teams := c.Kind().Teams
	if len(teams) > 0 {
		c.Band = teams[min(v.Delve.Alert/2, len(teams)-1)]
	}
	c.Size = 1
}

func (v *delver) startStair() {
	d := v.Delve
	d.trimDeck()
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
		monster := len(d.Hand) > 0 && d.Hand[0].Kind().Kind != Monsters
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

// trimDeck removes retired terrain and exchanges on refill. Keeping them
// would leak unusable cards into every later save, preview and deck count.
func (d *Delve) trimDeck() {
	d.Deck = slices.DeleteFunc(d.Deck, func(c *DelveCard) bool { return !stairCard(c) })
}

// drawSlot searches the remaining deck before refilling. Ineligible cards
// stay available for later threat tiers. Never reroll until a match appears.
func (v *delver) drawSlot(want func(DelveCardKind) bool) *DelveCard {
	d := v.Delve
	eligible := func(c *DelveCard) bool { return stairCard(c) && c.Kind().Appears(d.Seen) && want(c.Kind()) }
	i := slices.IndexFunc(d.Deck, eligible)
	if i < 0 {
		d.refill()
		d.trimDeck()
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
		if c.Kind().Opens != "" {
			next = c.Kind().Opens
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
	slices.SortStableFunc(row, func(i, j int) int { return oneIf(d.Row[j].Kind().Opens != "") - oneIf(d.Row[i].Kind().Opens != "") })
	for _, i := range row {
		candidates := luck.Perm(b.Wide)
		kind := d.Row[i].Kind().Opens
		candidates = slices.DeleteFunc(candidates, func(j int) bool { return kind != "" && d.Row[(r+1)*b.Wide+j].Kind().Kind != kind })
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
