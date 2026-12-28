package sim

import "slices"

// Board operations also settle any encounters or outcomes they trigger.
// Gear changes only touch the player and need no board pass.
func onBoard[P any](read func(Command) (P, error), check func(*Run, P) error, do func(*delver, P)) operation[Run, Command] {
	return handle(read, check, func(r *Run, c P) { r.delve(func(v *delver) { do(v, c) }) })
}

var selectSlot = onBoard(Command.slot, (*Run).checkStair, func(v *delver, c SlotPick) {
	s := v.Delve.Stair
	s.Picks = append(s.Picks, c)
})

var betweenCommands = map[CommandKind]operation[Run, Command]{
	Equip:    handle(Command.gear, (*Run).checkLoadout, (*Run).dress),
	Unequip:  handle(Command.gear, (*Run).checkLoadout, (*Run).dress),
	Merge:    handle(Command.gear, (*Run).checkLoadout, (*Run).merge),
	Imbue:    handle(Command.imbue, func(r *Run, c imbueInput) error { return r.CanImbue(c.Fragment, c.Num) }, (*Run).imbue),
	PickCard: onBoard(Command.pick, func(r *Run, n int) error { return r.Delve.canPick(n) }, (*delver).pick),
	Reroll: {func(r *Run, c Command) error {
		if err := c.noArguments(); err != nil {
			return err
		}
		return r.Delve.canReroll()
	}, func(r *Run, _ Command) { r.delve((*delver).reroll) }},
	TakeOffer:  onBoard(Command.offer, func(r *Run, c purchase) error { return r.Delve.canTake(r.Person, c) }, (*delver).takeOffer),
	TakePath:   onBoard(Command.route, (*Run).checkTravel, func(v *delver, c route) { v.takePath(c.Num) }),
	OpenUp:     onBoard(Command.route, (*Run).checkTravel, func(v *delver, _ route) { v.openUp() }),
	SelectSlot: selectSlot, ReplaceSlot: selectSlot, ForceSlot: selectSlot,
	UndoPick: onBoard(Command.slot, (*Run).checkStair, func(v *delver, _ SlotPick) {
		s := v.Delve.Stair
		s.Picks = s.Picks[:len(s.Picks)-1]
	}),
	CommitLine: onBoard(Command.slot, (*Run).checkStair, func(v *delver, _ SlotPick) {
		v.lockStair()
		v.walkStair()
	}),
	WalkOn: onBoard(Command.slot, (*Run).checkStair, func(v *delver, _ SlotPick) { v.walkStair() }),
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
	v.Lasting[i].Stacks = min(v.Lasting[i].Stacks+n, id.Kind(v.Catalog).MaxStacks)
	v.emit(Event{Kind: AuraGained, Aura: id, Text: id.Kind(v.Catalog).Name})
}

func (v *delver) wound(n int) {
	if n == 0 {
		return
	}
	v.Health = max(0, v.Health-n)
	v.emit(Event{Kind: Wounded, After: Vitals{Health: v.Health}, Amount: n})
	if v.Health == 0 {
		v.outcome = Lost
	}
}

func (v *delver) recover(n int) {
	if n = min(n, v.mostHealth()-v.Health); n > 0 {
		v.Health += n
		v.emit(Event{Kind: Healed, After: Vitals{Health: v.Health}, Amount: n})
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
	v.happen(c.kind(v.Catalog).onPast, c.Level, passing{from: c.kind(v.Catalog).Name, card: c})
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
