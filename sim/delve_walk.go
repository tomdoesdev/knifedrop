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

// OfferPrice is the threat for taking a card you're offered.
func OfferPrice(c *DelveCard) int { return offerPrice.At(c.Level) }

// GiveRelief is the threat that sacrificing a card takes away.
func GiveRelief(c *DelveCard) int { return giveRelief.At(c.Level) }

// check says why a command isn't allowed in the row, or returns nil if it is.
func (d *Delve) check(c Command) error {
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
		return d.canWalk()
	case PickCard:
		return d.canPick(c.Num)
	case TakePath, OpenUp:
		return d.canTravel(c)
	}
	return ErrNotNow
}

func (d *Delve) canWalk() error {
	switch {
	case d.Phase != Placing && d.Phase != Walking:
		return ErrNotNow
	case d.leavesOut():
		return ErrLeftOut
	}
	return nil
}

func (d *Delve) canPick(num int) error {
	if d.Phase != Choosing {
		return ErrNotNow
	}
	if num == 0 {
		return nil
	}
	c, ok := find(d.Offer, func(o *DelveCard) bool { return o.Num == num })
	switch {
	case !ok:
		return ErrNoSuchCard
	case c.Kind().Kind == Tool && !d.canCarry():
		return ErrHandFull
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
	case TakePath:
		v.takePath(c.Num)
	case OpenUp:
		v.openUp()
	}
}

// commands lists what the row might allow.
func (d *Delve) commands() []Command {
	all := []Command{{Kind: WalkOn}, {Kind: PickCard}, {Kind: OpenUp}}
	for _, p := range d.Stops[d.From].Paths {
		all = append(all, Command{Kind: TakePath, Num: p.To})
	}
	for _, c := range d.Offer {
		all = append(all, Command{Kind: PickCard, Num: c.Num})
	}
	for _, c := range slices.Concat(d.Hand, d.Belt, d.Row) {
		if c != nil {
			all = append(all, c.moves(len(d.Row))...)
		}
	}
	return all
}

// moves is everything you might do with one card, or what's on top of it.
func (c *DelveCard) moves(places int) []Command {
	var all []Command
	for _, each := range slices.Concat([]*DelveCard{c}, c.Tools, c.Pile) {
		all = append(all, Command{Kind: TakeBack, Num: each.Num})
	}
	all = append(all, Command{Kind: GiveUp, Num: c.Num}, Command{Kind: Buckle, Num: c.Num})
	for i := range places {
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

// next is the next place with anything in it, or the end if there isn't one.
func (d *Delve) next() int {
	for i := d.At + 1; i < len(d.Row); i++ {
		if d.Row[i] != nil || d.Grounds[i] != "" {
			return i
		}
	}
	return len(d.Row)
}

// leftStanding is whether a place has something you left there after a fight. It only ever
// takes an empty one, so you still get the gap you left.
func (d *Delve) leftStanding(i int) bool {
	return i < len(d.Row) && d.Row[i] != nil && d.Row[i].Kind().StandsFor != ""
}

// nextPlace takes you to the next card, and plays it out.
func (v *delver) nextPlace() {
	d := v.Delve
	// A sacrifice disappears on the way. Only places we actually skipped
	// count as gaps, so looking back at the row would give the wrong answer.
	next := d.next()
	if next > d.At+1 || d.leftStanding(next) {
		d.Tired = false
	}
	d.At = next
	if d.At == len(d.Row) {
		v.endRound()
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
	if v.happen(g.onTread, d.Level, passing{from: g.Name}); v.outcome == Ongoing {
		v.findGold(g.Gold.At(d.Level))
	}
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
	v.pass(c)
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
	left := k.Becomes
	if climbs {
		left = k.Releases
	}
	if left != "" {
		v.become(v.Delve.At, left, c.Level)
	}
	if climbs {
		v.climbOut(v.Delve.Row[v.Delve.At])
	}
}

// climbOut is for monsters who were in something. There are as many as its level, so you
// can tell before you open it.
func (v *delver) climbOut(c *DelveCard) {
	c.Size = c.Level
	v.rouse(c)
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
	m := v.passing(c)
	if m.out {
		v.emit(Event{Kind: FireOut, Name: k.Name})
	}
	if v.happen(k.onReach, c.Level, m); v.outcome != Ongoing {
		return
	}
	if k.Kind == Treasure { // it isn't yours until the round ends
		return
	}
	for _, near := range k.forEach {
		v.happen(times(near.does, len(d.neighbours(d.At, near.who))), c.Level, m)
	}
}

// ease gets rid of some of the Strain in your deck, if there is any.
func (v *delver) ease(n int) {
	if n = min(n, v.strains()); n <= 0 {
		return
	}
	for range n {
		takeOut(&v.Added, indexOf(v.Added, Strain))
	}
	v.emit(Event{Kind: StrainRested, Amount: v.strains()})
}

// last gives you an aura that outlasts a fight.
func (v *delver) last(id AuraID, n int, from string) {
	i := slices.IndexFunc(v.Lasting, func(l Lasting) bool { return l.Aura == id && l.From == from })
	if i < 0 {
		i = len(v.Lasting)
		v.Lasting = append(v.Lasting, Lasting{Aura: id, From: from})
	}
	v.Lasting[i].Stacks = min(v.Lasting[i].Stacks+n, id.Kind().MaxStacks)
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
	for v.strains() >= ExhaustedAt {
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

// pass is what happens once you're past a card, starting with the tools on it.
func (v *delver) pass(c *DelveCard) {
	tools, m := c.Tools, v.passing(c)
	c.Quiet = c.quiet()
	c.Tools = nil
	for _, t := range tools {
		v.useUp(t)
	}
	v.happen(c.Kind().onPast, c.Level, m)
}

// passing is how things stand for a card in the row, while its tools are still on it.
func (v *delver) passing(c *DelveCard) passing {
	d := v.Delve
	return passing{from: c.Kind().Name, quiet: c.quiet(), out: d.putOut(d.placeOf(c))}
}

// useUp is what a tool does once you're past the card it was on. After that it's gone,
// unless it has more uses.
func (v *delver) useUp(t *DelveCard) {
	k := t.Kind()
	v.happen(k.onPast, t.Level, passing{from: k.Name})
	if t.charges() > 0 {
		t.Spent++
	}
	if t.UsesLeft() > 0 {
		v.Delve.hang(t)
	}
}

// offerCards is how you answer the Keeper's cards: clear an obstacle, and you can
// have a good one, as strong as the obstacle was.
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

// pickCard gives you one of them, or none. You keep a tool, and anything else is
// shuffled into the deck.
func (v *delver) pickCard(num int) {
	d := v.Delve
	for _, c := range d.Offer {
		if c.Num != num {
			continue
		}
		if c.Kind().Kind == Tool {
			v.pickUp(c)
		} else {
			d.Deck = append(d.Deck, c)
			shuffled(v.luck(), d.Deck)
			v.emit(Event{Kind: CardChosen, Name: c.Kind().Name})
		}
		v.addThreat(OfferPrice(c))
	}
	d.Offer, d.Phase = nil, Walking
	v.settle()
}

// gather gives you the treasure in the row. What's in it is luck.
func (v *delver) gather() {
	d := v.Delve
	for i, c := range d.Row {
		if c == nil || c.Given {
			continue
		}
		switch c.Kind().Kind {
		case Treasure:
			v.emit(Event{Kind: TreasureGathered, Name: c.Kind().Name})
			v.take(i, d.worth(i))
		case Prize:
			p := d.prizeAt(i)
			v.prizes = append(v.prizes, p)
			v.emit(Event{Kind: TreasureGathered, Name: c.Kind().Name})
			v.recallSome(p.Memories)
		}
	}
}

// take gives you what the treasure in a place was worth.
func (v *delver) take(i int, w Worth) {
	d := v.Delve
	if w.Under > 0 {
		v.emit(Event{Kind: GroundAdded, Name: d.Grounds[i].Kind().Name, Amount: w.Under})
	}
	v.findGold(w.Gold)
	v.findItems(w.Items)
	if w.Collars > 0 {
		d.Collars += w.Collars
		v.emit(Event{Kind: CollarFound, Amount: w.Collars})
	}
}

// meet stops at everyone from this place on. Whoever is moving you along the row
// decides what comes of it.
func (v *delver) meet() {
	c := v.Delve.clashAt(v.Delve.At)
	v.met = &c
}

// beat is for when you've won. The row hasn't changed since the fight started, so
// working it out again gives the same answer. standing is any cards you left in the line.
func (v *delver) beat(standing []CardID) {
	d := v.Delve
	c := d.clashAt(d.At)
	d.At = c.Last
	if d.Plan().BuildFights {
		v.claim(c)
	}
	if c.Keeper {
		v.gather()
		v.outcome = Won
		return
	}
	for _, card := range c.Cards {
		v.pass(card)
	}
	for _, s := range c.Spoils {
		v.become(s.Place, s.ID, s.Level)
	}
	v.leaveStanding(standing)
	v.recallFrom(c.Cards)
}

// recallFrom can bring back memories for everyone you've beaten. The stronger they were,
// the more likely it is.
func (v *delver) recallFrom(beaten []*DelveCard) {
	n := 0
	for _, c := range beaten {
		for range c.Level + len(c.Pile) {
			n += oneIf(v.chance(memoryChance))
		}
	}
	v.recallSome(n)
}

func (v *delver) recallSome(n int) {
	if n > 0 {
		v.Memories += n
		v.emit(Event{Kind: MemoriesGained, Amount: n})
	}
}

// findKeepsake might give you one, as long as there's still a tree to open with it.
func (v *delver) findKeepsake(percent int) {
	if percent > 0 && v.canUseKeepsake() && v.chance(percent) {
		v.Keepsakes++
		v.emit(Event{Kind: KeepsakeFound})
	}
}

// leaveStanding puts whatever you left standing in the next empty places in the row, if
// there are any.
func (v *delver) leaveStanding(cards []CardID) {
	d := v.Delve
	for _, id := range cards {
		stands, ok := loaded.standing(id)
		at := slices.Index(d.Row[d.At+1:], nil)
		if !ok || at < 0 {
			continue
		}
		d.Row[d.At+1+at] = d.newCard(stands, 1)
		v.emit(Event{Kind: CardStands, Name: id.Kind().Name})
	}
}
