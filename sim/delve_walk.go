package sim

import (
	"slices"
)

// What the Keeper takes for a card you sacrifice, by its level.
var giveRelief = Levels{8, 18, 30}

// GiveRelief is the threat that sacrificing a card takes away.
func GiveRelief(c *DelveCard) int { return giveRelief.At(c.Level) }

// check says why a command isn't allowed in the board, or returns nil if it is.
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

// do is for a command that the board allows.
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

// commands lists what the board might allow.
func (d *Delve) commands() []Command {
	all := []Command{{Kind: WalkOn}, {Kind: PickCard}, {Kind: OpenUp}}
	for _, p := range d.Stops[d.From].Paths {
		all = append(all, Command{Kind: TakePath, Num: p.To})
	}
	if d.Phase == Choosing {
		for i := range d.Found[0].Cards {
			all = append(all, Command{Kind: PickCard, Num: i + 1})
		}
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

// setOff is the end of setting out the board. What's on your belt stays there now.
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
		if d.Row[i] != nil {
			return i
		}
	}
	return len(d.Row)
}

// catchBreath is what a gap does for you, and so does anywhere you can stop.
func (v *delver) catchBreath() { v.Delve.Tired, v.Delve.Rested = false, true }

// nextPlace takes you to the next card, and plays it out.
func (v *delver) nextPlace() {
	d := v.Delve
	// A sacrifice disappears on the way. Only places we actually skipped
	// count as gaps, so looking back at the board would give the wrong answer.
	next := d.next()
	if next > d.At+1 {
		v.catchBreath()
	}
	d.At = next
	if d.At == len(d.Row) {
		v.endRound()
		return
	}
	c := d.Row[d.At]
	switch {
	case c.Given:
		d.Rested = false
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

// deal is for a card that isn't a fight.
func (v *delver) deal(c *DelveCard) {
	k := c.Kind()
	v.Delve.Rested = false // you only arrive rested from the last place before a fight
	v.emit(Event{Kind: CardReached, Name: k.Name})
	v.happen(k.onReach, c.Level, passing{from: k.Name, card: c})
	if v.outcome == Ongoing {
		v.cross(c)
	}
	if v.outcome == Ongoing {
		v.pass(c)
		v.settle()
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

// become turns a card into something else, right there in the board.
func (v *delver) become(i int, id DelveCardID, level int) {
	c := v.Delve.newCard(id, level)
	v.Delve.Row[i] = c
	v.emit(Event{Kind: CardLeft, Name: c.Kind().Name, Amount: level})
}

// pass is what happens once you're past a card, starting with the tools on it.
func (v *delver) pass(c *DelveCard) {
	tools := c.Tools
	c.Tools = nil
	for _, t := range tools {
		v.useUp(t)
	}
	v.happen(c.Kind().onPast, c.Level, passing{from: c.Kind().Name, card: c})
}

// useUp is what a tool does once you're past the card it was on. After that it's gone,
// unless it has more uses.
func (v *delver) useUp(t *DelveCard) {
	k := t.Kind()
	v.happen(k.onPast, t.Level, passing{from: k.Name, card: t})
	if t.charges() > 0 {
		t.Spent++
	}
	if t.UsesLeft() > 0 {
		v.Delve.hang(t)
	}
}

// gather gives you the treasure in the board. What's in it is luck.
func (v *delver) gather() {
	d := v.Delve
	for i, c := range d.Row {
		if c == nil || c.Given {
			continue
		}
		switch c.Kind().Kind {
		case Treasure:
			v.emit(Event{Kind: TreasureGathered, Name: c.Kind().Name})
			v.take(d.worth(i))
		case Prize:
			v.payOut(i)
		}
	}
}

// take gives you what the treasure in a place was worth.
func (v *delver) take(w Worth) {
	d := v.Delve
	v.findGold(w.Gold)
	v.findItems(w.Items)
	if w.Collars > 0 {
		d.Collars += w.Collars
		v.emit(Event{Kind: CollarFound, Amount: w.Collars})
	}
}

// meet stops at everyone from this place on. Whoever is moving you along the board
// decides what comes of it.
func (v *delver) meet() {
	c := v.Delve.clashAt(v.Delve.At)
	v.met = &c
}

// beat is for when you've won. The board hasn't changed since the fight started, so
// working it out again gives the same answer. standing is any cards you left in the line,
// and fought is how it went.
func (v *delver) beat(standing []CardID, fought Fought) {
	d := v.Delve
	c := d.clashAt(d.At)
	d.At = c.Last
	v.claim(c, fought)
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

// leaveStanding puts whatever you left standing in the next empty places in the board, if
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
