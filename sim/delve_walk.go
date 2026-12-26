package sim

import (
	"slices"
)

// check says why a command isn't allowed in the board, or returns nil if it is.
func (d *Delve) check(c Command) error {
	if d.Stair != nil && !d.shared(c.Kind) {
		return d.checkStair(c)
	}

	switch c.Kind {
	case PlaceCard:
		return d.canPlace(c.Num, c.Place)
	case TakeBack:
		return d.canTakeBack(c.Num)
	case ResetBoard:
		return d.canReset()
	case WalkOn:
		return d.canWalk()
	case PickCard:
		return d.canPick(c.Num)
	case TakePath, OpenUp:
		if d.Phase == Walking && c.Kind == OpenUp {
			return d.canTry()
		}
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
	if d.Stair != nil && !d.shared(c.Kind) {
		v.doStair(c)
		return
	}
	switch c.Kind {
	case PlaceCard:
		d.place(c.Num, c.Place)
	case TakeBack:
		d.takeBack(c.Num)
	case ResetBoard:
		d.reset()
	case WalkOn:
		if d.Phase == Placing {
			d.setOff()
			v.tellAsks()
		}
		v.walkOn()
	case PickCard:
		v.pickCard(c.Num)
	case TakePath:
		v.takePath(c.Num)
	case OpenUp:
		if d.Phase == Walking {
			v.try()
			return
		}
		v.openUp()
	}
}

// commands lists what the board might allow.
func (d *Delve) commands() []Command {
	if d.Stair != nil && (d.Phase == Placing || d.Phase == Walking) {
		return d.stairCommands()
	}
	return d.sharedCommands()
}

func (d *Delve) sharedCommands() []Command {
	all := []Command{{Kind: WalkOn}, {Kind: PickCard}, {Kind: OpenUp}, {Kind: ResetBoard}}
	for _, to := range d.Stops[d.From].Paths {
		all = append(all, Command{Kind: TakePath, Num: to})
	}
	if d.Phase == Choosing {
		for i := range d.Found[0].Cards {
			all = append(all, Command{Kind: PickCard, Num: i + 1})
		}
	}
	if d.Stair == nil {
		all = append(all, d.placementCommands()...)
	}
	return all
}

func (d *Delve) placementCommands() []Command {
	var all []Command
	for _, c := range slices.Concat(d.Hand, d.Row) {
		if c != nil {
			all = append(all, c.moves(len(d.Row))...)
		}
	}
	return all
}

// moves is everything you might do with one card, or what's on top of it.
func (c *DelveCard) moves(places int) []Command {
	var all []Command
	for _, each := range c.stack() {
		all = append(all, Command{Kind: TakeBack, Num: each.Num})
	}
	for i := range places {
		all = append(all, Command{Kind: PlaceCard, Num: c.Num, Place: i + 1})
	}
	return all
}

// setOff is the end of setting out the board.
func (d *Delve) setOff() {
	d.Phase, d.Owed = Walking, d.Holding()
	d.Reminded = false // you could have spent it while you were setting out the board
	d.settleAsks()
	d.Start = nil // it's too late to go back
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

// walkOn takes you past everything you'd only watch, up to the next thing that needs you: a
// fight, something to open, or the end of the board.
func (v *delver) walkOn() {
	v.Delve.Paused = false
	for !v.pauses() {
		v.nextPlace()
		if v.stopped() {
			return
		}
	}
}

// pauses stops you just before a fight, if you've something new to spend. Everything you
// passed on the way has already happened. It only asks once.
func (v *delver) pauses() bool {
	d := v.Delve
	i := d.next()
	if !d.Reminded || i == len(d.Row) || !d.Row[i].Kind().fights() || !v.canGrow() {
		return false
	}
	d.Reminded, d.Paused = false, true
	return true
}

// stopped is whether where you've got to needs you, or you aren't on your way any more.
func (v *delver) stopped() bool {
	d := v.Delve
	return v.outcome != Ongoing || v.met != nil || d.Phase != Walking || d.untried(d.At)
}

// nextPlace takes you to the next card, and plays it out.
func (v *delver) nextPlace() {
	d := v.Delve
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
	if c.Kind().fights() {
		v.meet()
		return
	}
	v.deal(c)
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
func (v *delver) last(id AuraID, n int, until Until, from string) {
	i := slices.IndexFunc(v.Lasting, func(l Lasting) bool { return l.Aura == id && l.From == from && l.Until == until })
	if i < 0 {
		i = len(v.Lasting)
		v.Lasting = append(v.Lasting, Lasting{Aura: id, From: from, Until: until})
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

// pass is what happens once you're past a card.
func (v *delver) pass(c *DelveCard) {
	v.happen(c.Kind().onPast, c.Level, passing{from: c.Kind().Name, card: c})
}

// collect is everything you get for walking a board.
func (v *delver) collect() {
	v.gather()
	v.payRoom()
}

// gather gives you the treasure in the board. What's in it is luck.
func (v *delver) gather() {
	d := v.Delve
	for i, c := range d.Row {
		if c == nil {
			continue
		}
		switch c.Kind().Kind {
		case Treasure:
			v.emit(Event{Kind: TreasureGathered, Name: c.Kind().Name})
			v.take(c.worth())
		case Prize:
			v.payOut(i)
		}
	}
}

// take gives you what the treasure in a place was worth.
func (v *delver) take(w Worth) {
	d := v.Delve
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
	if v.Delve.Stair != nil {
		v.beatStair(standing, fought)
		return
	}
	d := v.Delve
	c := d.clashAt(d.At)
	d.At, d.Following = c.Last, nil
	v.claim(c, fought)
	if c.Keeper {
		v.gather()
		d.Found = nil // There is no next fight to prepare for after the Keeper.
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
		v.Delve.Reminded = true
		v.emit(Event{Kind: MemoriesGained, Amount: n})
	}
}

// findKeepsake might give you one, as long as there's still a tree to open with it.
func (v *delver) findKeepsake(percent int) {
	if percent > 0 && v.canUseKeepsake() && v.chance(percent) {
		v.Keepsakes++
		v.Delve.Reminded = true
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
