package sim

import (
	"slices"
)

// What the Keeper takes for a card you sacrifice, and what it costs to add one to
// the deck, by its level.
var (
	giveRelief = Levels{8, 18, 30}
	offerPrice = Levels{3, 5, 8}
)

const offered = 3 // cards to choose from

// OfferPrice is the threat for adding a card you're offered to the deck.
func OfferPrice(c *DelveCard) int { return offerPrice.At(c.Level) }

// GiveRelief is the threat that sacrificing a card takes away.
func GiveRelief(c *DelveCard) int { return giveRelief.At(c.Level) }

// check says why a command isn't allowed in the row, or returns nil if it is.
func (d *Delve) check(c Command) error {
	allowed := false
	switch c.Kind {
	case PlaceCard:
		return d.canPlace(c.Num, c.Place)
	case TakeBack:
		return d.canTakeBack(c.Num)
	case GiveUp:
		return d.canSacrifice(c.Num)
	case Buckle:
		return d.canBuckle(c.Num)
	case WalkOn:
		allowed = d.Phase == Placing || d.Phase == Walking
	case PickCard:
		if d.Phase == Choosing && c.Num != 0 && !slices.ContainsFunc(d.Offer, func(o *DelveCard) bool { return o.Num == c.Num }) {
			return ErrNoSuchCard
		}
		allowed = d.Phase == Choosing
	case GoDown:
		allowed = d.Phase == Resting
	}
	if !allowed {
		return ErrNotNow
	}
	return nil
}

// do is for a command that the row allows.
func (v *delver) do(c Command) {
	d := v.Delve
	switch c.Kind {
	case PlaceCard:
		d.place(c.Num, c.Place)
	case TakeBack:
		d.takeBack(c.Num)
	case GiveUp:
		d.sacrifice(c.Num)
	case Buckle:
		d.buckle(c.Num)
	case WalkOn:
		if d.Phase == Placing {
			d.setOff()
		}
		v.nextPlace()
	case PickCard:
		v.pickCard(c.Num)
	case GoDown:
		v.descend()
	}
}

// commands lists what the row might allow.
func (d *Delve) commands() []Command {
	all := []Command{{Kind: WalkOn}, {Kind: PickCard}, {Kind: GoDown}}
	for _, c := range d.Offer {
		all = append(all, Command{Kind: PickCard, Num: c.Num})
	}
	for _, c := range slices.Concat(d.Hand, d.Belt, d.Row) {
		if c != nil {
			all = append(all, c.moves()...)
		}
	}
	return all
}

// moves is everything you might do with one card, or what's on top of it.
func (c *DelveCard) moves() []Command {
	var all []Command
	for _, each := range slices.Concat([]*DelveCard{c}, c.Tools, c.Pile) {
		all = append(all, Command{Kind: TakeBack, Num: each.Num})
	}
	all = append(all, Command{Kind: GiveUp, Num: c.Num}, Command{Kind: Buckle, Num: c.Num})
	for i := range Places {
		all = append(all, Command{Kind: PlaceCard, Num: c.Num, Place: i + 1})
	}
	return all
}

// setOff is the end of setting out the row. What's on your belt stays there now.
func (d *Delve) setOff() {
	d.Phase = Walking
	for _, c := range slices.Concat(d.Belt, d.Row) {
		if c == nil {
			continue
		}
		c.Fresh = false
		for _, t := range c.Tools {
			t.Fresh = false
		}
	}
}

// next is the next place with anything in it, or Places if there isn't one.
func (d *Delve) next() int {
	for i := d.At + 1; i < Places; i++ {
		if d.Row[i] != nil || d.Grounds[i] != "" {
			return i
		}
	}
	return Places
}

// nextPlace takes you to the next card, and plays it out.
func (v *delver) nextPlace() {
	d := v.Delve
	d.At = d.next()
	if d.At == Places {
		v.endRound(false)
		return
	}
	c := d.Row[d.At]
	switch {
	case c == nil:
		v.tread(d.Grounds[d.At].Kind())
		v.settle()
	case c.Given:
		v.emit(Event{Kind: CardGivenUp, Name: c.Kind().Name})
		d.Row[d.At] = nil
		d.Fed += c.Level
		v.addThreat(-GiveRelief(c))
	case c.Kind().Kind == KeyCard:
		// Your own cards come with you, or this would be a free way to lose monsters.
		d.takeBackAhead()
		v.emit(Event{Kind: KeyTurned})
		v.endRound(true)
	case c.Kind().fights():
		v.meet()
	default:
		v.deal(c)
	}
}

// tread is what happens in a place you left empty.
func (v *delver) tread(g GroundKind) {
	d := v.Delve
	v.emit(Event{Kind: GroundTrodden, Name: g.Name})
	if g.Aura != "" {
		d.Pending = append(d.Pending, g.Aura)
		v.emit(Event{Kind: AuraGained, Text: g.Aura.Kind().Name})
	}
	v.addThreat(g.Threat.At(d.Level))
	v.recover(g.Heals.At(d.Level))
	v.findGold(g.Gold.At(d.Level))
}

// deal is for a card that isn't a fight.
func (v *delver) deal(c *DelveCard) {
	k := c.Kind()
	obstacle := k.Kind == Obstacle
	skipped := obstacle && c.skipped()
	climbs := k.Releases != "" && !skipped
	if skipped {
		v.emit(Event{Kind: CardSkipped, Name: k.Name})
	} else {
		v.emit(Event{Kind: CardReached, Name: k.Name})
		v.endure(c)
	}
	if v.outcome != Ongoing {
		return
	}
	v.spend(c)
	if obstacle {
		v.overcome(c, climbs)
	}
	switch {
	case v.settle():
	case climbs:
		v.meet()
	case obstacle:
		v.offerFrom(c)
	}
}

// overcome is what you get for dealing with an obstacle, and what it leaves
// behind. That's whoever climbs out, if anyone does.
func (v *delver) overcome(c *DelveCard, climbs bool) {
	k := c.Kind()
	v.addThreat(-k.Relief.At(c.Level))
	v.fragment()
	left := k.Becomes
	if climbs {
		left = k.Releases
	}
	if left != "" {
		v.become(v.Delve.At, left, c.Level)
	}
}

// offerFrom lets you add a card to the deck, if that's something the obstacle does.
func (v *delver) offerFrom(c *DelveCard) {
	if offers := c.Kind().Offers; len(offers) > 0 {
		v.offerCards(offers, c.Level)
	}
}

// endure is what a card does to you.
func (v *delver) endure(c *DelveCard) {
	d, k := v.Delve, c.Kind()
	if putOut(d.Row, d.At) {
		v.emit(Event{Kind: FireOut, Name: k.Name})
	} else if v.wound(k.Hurts.At(c.Level)); v.outcome != Ongoing {
		return
	}
	if !c.quiet() {
		v.addThreat(k.Threat.At(c.Level))
	}
	if v.strain(k.Strain.At(c.Level)); v.outcome != Ongoing {
		return
	}
	if k.Aura != "" {
		v.last(k.Aura, k.Name)
	}
	if n := k.Favour.At(c.Level); n > 0 {
		d.Favour += n
		v.emit(Event{Kind: FavourGained, Amount: n})
	}
	v.ease(min(k.Clears.At(c.Level), countOf(Strain, v.Added)))
	heals := k.Heals.At(c.Level)
	if slices.ContainsFunc(beside(d.Row, d.At), func(j int) bool { return alight(d.Row, j) }) {
		heals += k.ByFire
	}
	v.recover(heals)
}

// ease gets rid of some of the Strain in your deck.
func (v *delver) ease(n int) {
	if n <= 0 {
		return
	}
	for range n {
		takeOut(&v.Added, indexOf(v.Added, Strain))
	}
	v.emit(Event{Kind: StrainRested, Amount: v.strains()})
}

// last gives you an aura that outlasts a fight.
func (v *delver) last(id AuraID, from string) {
	i := slices.IndexFunc(v.Lasting, func(l Lasting) bool { return l.Aura == id && l.From == from })
	if i < 0 {
		i = len(v.Lasting)
		v.Lasting = append(v.Lasting, Lasting{Aura: id, From: from})
	}
	v.Lasting[i].Stacks = min(v.Lasting[i].Stacks+1, id.Kind().MaxStacks)
	v.emit(Event{Kind: AuraGained, Text: id.Kind().Name})
}

func (v *delver) wound(n int) {
	if n == 0 {
		return
	}
	v.Health = max(0, v.Health-n)
	v.emit(Event{Kind: Wounded, Amount: n})
	if v.Health == 0 {
		v.outcome = Lost
	}
}

func (v *delver) recover(n int) {
	if n = min(n, v.mostHealth()-v.Health); n > 0 {
		v.Health += n
		v.emit(Event{Kind: Healed, Amount: n})
	}
}

func (v *delver) findGold(n int) {
	if n > 0 {
		v.Delve.Gold += n
		v.emit(Event{Kind: GoldFound, Amount: n})
	}
}

// strain puts Strain in your deck, the same as overexerting yourself in a fight.
func (v *delver) strain(n int) {
	if n == 0 {
		return
	}
	for range n {
		v.Added = append(v.Added, v.newCard(Strain))
	}
	v.emit(Event{Kind: StrainGained, Amount: n})
	if v.strains() >= ExhaustedAt {
		v.exhaust()
		v.emit(Event{Kind: BecameExhausted, Amount: v.mostHealth()})
	}
	if v.mostHealth() <= 0 {
		v.outcome = Lost
	}
}

// become turns a card into something else, right there in the row.
func (v *delver) become(i int, id DelveCardID, level int) {
	c := v.Delve.newCard(id, level)
	v.Delve.Row[i] = c
	v.emit(Event{Kind: CardLeft, Name: c.Kind().Name, Amount: level})
}

// spend is what happens to the tools on a card once you're past it.
func (v *delver) spend(c *DelveCard) {
	d := v.Delve
	tools := c.Tools
	c.Quiet = c.quiet()
	c.Tools = nil
	back := false
	for _, t := range tools {
		back = v.useUp(t) || back
	}
	if back {
		shuffled(v.luck(), d.Deck)
	}
}

// useUp is what a tool does once you're past the card it was on. It says whether it
// goes back in the deck.
func (v *delver) useUp(t *DelveCard) bool {
	d, k := v.Delve, t.Kind()
	v.recover(k.Heals.At(t.Level))
	v.ease(min(k.Clears.At(t.Level), countOf(Strain, v.Added)))
	if t.charges() > 0 {
		t.Spent++
	}
	switch {
	case t.UsesLeft() > 0:
		d.hang(t)
		return false
	case k.Lost || t.Slot > 0: // anything on your belt only works once
		return false
	}
	d.Deck = append(d.Deck, t)
	v.emit(Event{Kind: ToolBack, Name: k.Name})
	return true
}

// fragment is a piece of the key, which every fight and obstacle gives you. It's
// never down to luck, or a bad run of it could trap you on a level.
func (v *delver) fragment() {
	d := v.Delve
	if d.HasKey {
		return
	}
	d.Fragments++
	if d.Fragments < KeyPieces {
		v.emit(Event{Kind: FragmentFound, Amount: d.Fragments, Blocked: KeyPieces})
		return
	}
	d.HasKey = true
	d.Hand = append(d.Hand, d.newCard(keyCard, 1))
	v.emit(Event{Kind: KeyMade})
}

// offerCards is how you answer the Keeper's cards: clear an obstacle, and you can
// add a good one to the deck, as strong as the obstacle was.
func (v *delver) offerCards(ids []DelveCardID, level int) {
	d := v.Delve
	ids = slices.Clone(ids)
	shuffled(v.luck(), ids)
	for _, id := range ids[:min(offered, len(ids))] {
		n := 1
		if id.Kind().Grows != "" {
			n = level
		}
		d.Offer = append(d.Offer, d.newCard(id, n))
	}
	d.Phase = Choosing
	v.emit(Event{Kind: CardsOffered})
}

// pickCard shuffles one of them into the deck, or none.
func (v *delver) pickCard(num int) {
	d := v.Delve
	for _, c := range d.Offer {
		if c.Num == num {
			d.Deck = append(d.Deck, c)
			shuffled(v.luck(), d.Deck)
			v.emit(Event{Kind: CardChosen, Name: c.Kind().Name})
			v.addThreat(OfferPrice(c))
		}
	}
	d.Offer, d.Phase = nil, Walking
	v.settle()
}

// gather gives you the treasure in the row. What's in it is luck.
func (v *delver) gather(row []*DelveCard) {
	d := v.Delve
	for i, c := range row {
		if c == nil || c.Given || c.Kind().Kind != Treasure {
			continue
		}
		w := worth(row, i)
		v.emit(Event{Kind: TreasureGathered, Name: c.Kind().Name})
		v.findGold(w.Gold)
		v.findItems(w.Items)
		if w.Collars > 0 {
			d.Collars += w.Collars
			v.emit(Event{Kind: CollarFound, Amount: w.Collars})
		}
	}
}

// findItems puts them in your hand, like any card you'd drawn.
func (v *delver) findItems(n int) {
	d := v.Delve
	for range n {
		found := d.newCard(pickOne(v.luck(), d.Plan().Finds), 1)
		d.Hand = append(d.Hand, found)
		v.emit(Event{Kind: ItemFound, Name: found.Kind().Name})
	}
}

// meet stops at everyone from this place on. Whoever is moving you along the row
// decides what comes of it.
func (v *delver) meet() {
	c := v.Delve.clashAt(v.Delve.At)
	v.met = &c
}

// beat is for when you've won. The row hasn't changed since the fight started, so
// working it out again gives the same answer.
func (v *delver) beat() {
	d := v.Delve
	c := d.clashAt(d.At)
	d.At = c.Last
	if c.Keeper {
		v.gather(d.Row)
		v.outcome = Won
		return
	}
	v.fragment()
	for _, card := range c.Cards {
		v.spend(card)
	}
	for _, s := range c.Spoils {
		v.become(s.Place, s.ID, s.Level)
	}
}
