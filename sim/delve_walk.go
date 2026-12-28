package sim

import "slices"

// check says why a command isn't allowed in the board, or returns nil if it is.
func (d *Delve) check(c Command) error {
	switch c.Kind {
	case PickCard:
		return d.canPick(c.Num)
	case Reroll:
		return d.canReroll()
	case TakePath, OpenUp:
		return d.canTravel(c)
	}
	return d.checkStair(c)
}

// do is for a command that the board allows.
func (v *delver) do(c Command) {
	switch c.Kind {
	case PickCard:
		v.pick(c.Num)
	case Reroll:
		v.reroll()
	case TakeOffer:
		v.takeOffer(c)
	case TakePath:
		v.takePath(c.Num)
	case OpenUp:
		v.openUp()
	case UndoPick:
		s := v.Delve.Stair
		s.Picks = s.Picks[:len(s.Picks)-1]
	case CommitLine:
		v.lockStair()
		v.walkStair()
	case WalkOn:
		v.walkStair()
	case SelectSlot, ReplaceSlot, ForceSlot:
		s := v.Delve.Stair
		s.Picks = append(s.Picks, c)
	}
}

// commands lists what the board might allow.
func (d *Delve) commands() []Command {
	if d.Phase == Placing || d.Phase == Walking {
		return d.stairCommands()
	}
	return d.sharedCommands()
}

func (d *Delve) sharedCommands() []Command {
	all := []Command{{Kind: WalkOn}, {Kind: PickCard}, {Kind: OpenUp}, {Kind: Reroll}}
	for _, to := range d.Stops[d.From].Paths {
		all = append(all, Command{Kind: TakePath, Num: to})
	}
	if d.Phase == Choosing {
		for i := range d.Found[0].size() {
			all = append(all, Command{Kind: PickCard, Num: i + 1})
		}
	}
	return all
}

// catchBreath clears fatigue for the next fight.
func (v *delver) catchBreath() { v.Delve.Tired, v.Delve.Rested = false, true }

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

// pass is what happens once you're past a card.
func (v *delver) pass(c *DelveCard) {
	v.happen(c.Kind().onPast, c.Level, passing{from: c.Kind().Name, card: c})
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

// recallSome gives you memories to spend.
func (v *delver) recallSome(n int) {
	if n > 0 {
		v.Memories += n
		v.emit(Event{Kind: MemoriesGained, Amount: n})
	}
}
