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

func (r *Run) checkDelving(c Command) error {
	d := r.Delve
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

func (r *Run) delve(c Command) {
	d := r.Delve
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
		r.nextPlace()
	case PickCard:
		r.pickCard(c.Num)
	case GoDown:
		r.descend()
	}
}

// delving lists the commands the row might allow.
func (r *Run) delving() []Command {
	d := r.Delve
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
func (r *Run) nextPlace() {
	d := r.Delve
	d.At = d.next()
	if d.At == Places {
		r.endRound(false)
		return
	}
	c := d.Row[d.At]
	switch {
	case c == nil:
		r.tread(d.Grounds[d.At].Kind())
		r.settle()
	case c.Given:
		r.emit(Event{Kind: CardGivenUp, Name: c.Kind().Name})
		d.Row[d.At] = nil
		d.Fed += c.Level
		r.addThreat(-GiveRelief(c))
	case c.Kind().Kind == KeyCard:
		// Your own cards come with you, or this would be a free way to lose monsters.
		d.takeBackAhead()
		r.emit(Event{Kind: KeyTurned})
		r.endRound(true)
	case c.Kind().fights():
		r.meet()
	default:
		r.deal(c)
	}
}

// tread is what happens in a place you left empty.
func (r *Run) tread(g GroundKind) {
	d := r.Delve
	r.emit(Event{Kind: GroundTrodden, Name: g.Name})
	if g.Aura != "" {
		d.Pending = append(d.Pending, g.Aura)
		r.emit(Event{Kind: AuraGained, Text: g.Aura.Kind().Name})
	}
	r.addThreat(g.Threat.At(d.Level))
	r.recover(g.Heals.At(d.Level))
	r.findGold(g.Gold.At(d.Level))
}

// deal is for a card that isn't a fight.
func (r *Run) deal(c *DelveCard) {
	k := c.Kind()
	obstacle := k.Kind == Obstacle
	skipped := obstacle && c.skipped()
	climbs := k.Releases != "" && !skipped
	if skipped {
		r.emit(Event{Kind: CardSkipped, Name: k.Name})
	} else {
		r.emit(Event{Kind: CardReached, Name: k.Name})
		r.endure(c)
	}
	if r.Outcome != Ongoing {
		return
	}
	r.spend(c)
	if obstacle {
		r.overcome(c, climbs)
	}
	switch {
	case r.settle():
	case climbs:
		r.meet()
	case obstacle:
		r.offerFrom(c)
	}
}

// overcome is what you get for dealing with an obstacle, and what it leaves
// behind. That's whoever climbs out, if anyone does.
func (r *Run) overcome(c *DelveCard, climbs bool) {
	k := c.Kind()
	r.addThreat(-k.Relief.At(c.Level))
	r.fragment()
	left := k.Becomes
	if climbs {
		left = k.Releases
	}
	if left != "" {
		r.become(r.Delve.At, left, c.Level)
	}
}

// offerFrom lets you add a card to the deck, if that's something the obstacle does.
func (r *Run) offerFrom(c *DelveCard) {
	if offers := c.Kind().Offers; len(offers) > 0 {
		r.offerCards(offers, c.Level)
	}
}

// endure is what a card does to you.
func (r *Run) endure(c *DelveCard) {
	d, k := r.Delve, c.Kind()
	if putOut(d.Row, d.At) {
		r.emit(Event{Kind: FireOut, Name: k.Name})
	} else if r.wound(k.Hurts.At(c.Level)); r.Outcome != Ongoing {
		return
	}
	if !c.quiet() {
		r.addThreat(k.Threat.At(c.Level))
	}
	if r.strain(k.Strain.At(c.Level)); r.Outcome != Ongoing {
		return
	}
	if k.Aura != "" {
		r.last(k.Aura, k.Name)
	}
	if n := k.Favour.At(c.Level); n > 0 {
		d.Favour += n
		r.emit(Event{Kind: FavourGained, Amount: n})
	}
	r.ease(min(k.Clears.At(c.Level), countOf(Strain, r.Added)))
	heals := k.Heals.At(c.Level)
	if slices.ContainsFunc(beside(d.Row, d.At), func(j int) bool { return alight(d.Row, j) }) {
		heals += k.ByFire
	}
	r.recover(heals)
}

// ease gets rid of some of the Strain in your deck.
func (r *Run) ease(n int) {
	if n <= 0 {
		return
	}
	for range n {
		takeOut(&r.Added, indexOf(r.Added, Strain))
	}
	r.emit(Event{Kind: StrainRested, Amount: r.Strains()})
}

// last gives you an aura that outlasts a fight.
func (r *Run) last(id AuraID, from string) {
	i := slices.IndexFunc(r.Lasting, func(l Lasting) bool { return l.Aura == id && l.From == from })
	if i < 0 {
		i = len(r.Lasting)
		r.Lasting = append(r.Lasting, Lasting{Aura: id, From: from})
	}
	r.Lasting[i].Stacks = min(r.Lasting[i].Stacks+1, id.Kind().MaxStacks)
	r.emit(Event{Kind: AuraGained, Text: id.Kind().Name})
}

func (r *Run) wound(n int) {
	if n == 0 {
		return
	}
	r.Health = max(0, r.Health-n)
	r.emit(Event{Kind: Wounded, Amount: n})
	if r.Health == 0 {
		r.finish(Lost)
	}
}

func (r *Run) recover(n int) {
	if n = min(n, r.MaxHealth()-r.Health); n > 0 {
		r.Health += n
		r.emit(Event{Kind: Healed, Amount: n})
	}
}

func (r *Run) findGold(n int) {
	if n > 0 {
		r.Delve.Gold += n
		r.emit(Event{Kind: GoldFound, Amount: n})
	}
}

// strain puts Strain in your deck, the same as overexerting yourself in a fight.
func (r *Run) strain(n int) {
	if n == 0 {
		return
	}
	for range n {
		r.Added = append(r.Added, r.newCard(Strain))
	}
	r.emit(Event{Kind: StrainGained, Amount: n})
	if r.Strains() >= ExhaustedAt {
		r.exhaust()
	}
	if r.MaxHealth() <= 0 {
		r.finish(Lost)
	}
}

// become turns a card into something else, right there in the row.
func (r *Run) become(i int, id DelveCardID, level int) {
	c := r.Delve.newCard(id, level)
	r.Delve.Row[i] = c
	r.emit(Event{Kind: CardLeft, Name: c.Kind().Name, Amount: level})
}

// spend is what happens to the tools on a card once you're past it.
func (r *Run) spend(c *DelveCard) {
	d := r.Delve
	tools := c.Tools
	c.Quiet = c.quiet()
	c.Tools = nil
	back := false
	for _, t := range tools {
		k := t.Kind()
		r.recover(k.Heals.At(t.Level))
		if k.Lost || t.Slot > 0 { // anything on your belt only works once
			continue
		}
		d.Deck = append(d.Deck, t)
		back = true
		r.emit(Event{Kind: ToolBack, Name: k.Name})
	}
	if back {
		shuffled(r.luck(), d.Deck)
	}
}

// fragment is a piece of the key, which every fight and obstacle gives you. It's
// never down to luck, or a bad run of it could trap you on a level.
func (r *Run) fragment() {
	d := r.Delve
	if d.HasKey {
		return
	}
	d.Fragments++
	if d.Fragments < keyPieces {
		r.emit(Event{Kind: FragmentFound, Amount: d.Fragments, Blocked: keyPieces})
		return
	}
	d.HasKey = true
	d.Hand = append(d.Hand, d.newCard(keyCard, 1))
	r.emit(Event{Kind: KeyMade})
}

// offerCards is how you answer the Keeper's cards: clear an obstacle, and you can
// add a good one to the deck, as strong as the obstacle was.
func (r *Run) offerCards(ids []DelveCardID, level int) {
	if r.ahead != nil {
		return
	}
	d := r.Delve
	ids = slices.Clone(ids)
	shuffled(r.luck(), ids)
	for _, id := range ids[:min(offered, len(ids))] {
		n := 1
		if id.Kind().Grows != "" {
			n = level
		}
		d.Offer = append(d.Offer, d.newCard(id, n))
	}
	d.Phase = Choosing
	r.emit(Event{Kind: CardsOffered})
}

// pickCard shuffles one of them into the deck, or none.
func (r *Run) pickCard(num int) {
	d := r.Delve
	for _, c := range d.Offer {
		if c.Num == num {
			d.Deck = append(d.Deck, c)
			shuffled(r.luck(), d.Deck)
			r.emit(Event{Kind: CardChosen, Name: c.Kind().Name})
			r.addThreat(OfferPrice(c))
		}
	}
	d.Offer, d.Phase = nil, Walking
	r.settle()
}

// gather gives you the treasure in the row. What's in it is luck.
func (r *Run) gather(row []*DelveCard) {
	d := r.Delve
	for i, c := range row {
		if c == nil || c.Given || c.Kind().Kind != Treasure {
			continue
		}
		w := worth(row, i)
		r.emit(Event{Kind: TreasureGathered, Name: c.Kind().Name})
		r.findGold(w.Gold)
		r.findItems(w.Items)
		if w.Collars > 0 {
			d.Collars += w.Collars
			r.emit(Event{Kind: CollarFound, Amount: w.Collars})
		}
	}
}

func (r *Run) findItems(n int) {
	for range n {
		found := r.newCard(pickOne(r.luck(), r.Delve.Plan().Finds))
		r.Pack = append(r.Pack, found)
		r.emit(cardEvent(ItemFound, found))
	}
}

// meet starts a fight with everyone from this place on. The row decides who they
// are, and which auras everyone starts with.
func (r *Run) meet() {
	d := r.Delve
	c := r.clashAt(d.At)
	if r.ahead != nil {
		r.ahead.Clashes = append(r.ahead.Clashes, c)
		d.Pending = nil
		r.beatClash()
		return
	}
	r.before = r.snapshot()
	r.Number++
	r.Offer = nil
	r.emit(Event{Kind: FightStarted, Amount: r.Number})
	for _, why := range c.Why {
		r.emit(Event{Kind: RowMatters, Text: why})
	}
	f, events := startFight(r.fightSeed(), r.Person, c.Enemies)
	r.Fight = f
	r.events = append(r.events, events...)
	for i, auras := range c.Auras {
		for _, a := range auras {
			f.SetAura(Subject(i+1), a.Aura, a.Stacks)
		}
	}
	for _, a := range c.Yours {
		f.SetAura(You, a.Aura, a.Stacks)
	}
	f.Rethink() // because so much has changed since they chose
	d.Pending = nil
}

// beatClash is for when you've won. The row hasn't changed since the fight
// started, so working it out again gives the same answer.
func (r *Run) beatClash() {
	d := r.Delve
	c := r.clashAt(d.At)
	d.At = c.Last
	if c.Keeper {
		r.gather(d.Row)
		if r.ahead == nil {
			r.finish(Won)
		} else {
			d.At = Places - 1
			d.Row = make([]*DelveCard, Places)
		}
		return
	}
	r.fragment()
	for _, card := range c.Cards {
		r.spend(card)
	}
	for _, s := range c.Spoils {
		r.become(s.Place, s.ID, s.Level)
	}
}
