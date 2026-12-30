package sim

import "errors"

var (
	errStackDeal = errors.New("invalid stack deal")
	errMoved     = errors.New("that card is no longer on top")
	errFoe       = errors.New("you must fight this enemy or choose another stack")
	errNoTool    = errors.New("you cannot use that item now")
	errNoSecond  = errors.New("there is no card underneath")
	errKnown     = errors.New("you already know this card")
)

// Typed selection excludes untrusted card names or any reference to the
// hidden target. Only the public top identity travels over the wire.
type stackInput struct {
	kind          CommandKind
	stack, source int
	tool          string
}

func (c Command) stackInput() (stackInput, error) {
	p := stackInput{kind: c.Kind}
	if c.Kind != LeaveStop && c.Kind != FaceKeeper {
		p.stack, p.source = take(&c.Stack), take(&c.Source)
	}
	if c.Kind == UseTool {
		p.tool = take(&c.Tool)
	}
	return p, c.noArguments()
}

var stackAction = onBoard(Command.stackInput, (*Run).checkStackAction, (*delver).stackAction)

func (r *Run) checkStackAction(in stackInput) error {
	d := r.Delve
	switch {
	case d.Stacks == nil:
		return ErrNotNow
	case in.kind == LeaveStop:
		return errorIf(d.Phase != Visiting, ErrNotNow)
	case in.kind == FaceKeeper:
		return errorIf(d.Phase != Approaching, ErrNotNow)
	case d.Phase != Browsing:
		return ErrNotNow
	}
	return d.checkTop(in)
}

func (d *Delve) checkTop(in stackInput) error {
	top := d.StackTop(in.stack)
	switch {
	case top == nil || top.Num != in.source:
		return errMoved
	case in.kind == UseTool:
		return d.Stacks.checkTool(in)
	case in.kind == PassStack:
		return errorIf(top.kind(d.Catalog).fights(), errFoe)
	}
	return nil
}

func (s *StackState) tool(id string) *StackTool {
	for i, t := range s.Tools {
		if t.ID == id {
			return &s.Tools[i]
		}
	}
	return nil
}

func (s *StackState) checkTool(in stackInput) error {
	item, p := s.tool(in.tool), s.Piles[in.stack-1]
	if item == nil || item.Charges < 1 {
		return errNoTool
	}
	if len(p) < 2 {
		return errNoSecond
	}
	_, known := s.Known[p[1].Num]
	return errorIf(item.Effect == "peek" && known, errKnown)
}

// Enumerate by stable table order. Run.Legal applies the same checks as a
// typed command, including charges, known targets and enemy blocks.
func (d *Delve) stackCommands() []Command {
	switch d.Phase {
	case Visiting:
		return []Command{{Kind: LeaveStop}}
	case Approaching:
		return []Command{{Kind: FaceKeeper}}
	}
	var all []Command
	for i := range d.Stacks.Piles {
		c := d.StackTop(i + 1)
		if c == nil {
			continue
		}
		cmd := Command{Kind: UseStack, Stack: i + 1, Source: c.Num}
		all = append(all, cmd)
		cmd.Kind = PassStack
		all = append(all, cmd)
		cmd.Kind = UseTool
		for _, tool := range d.Stacks.Tools {
			cmd.Tool = tool.ID
			all = append(all, cmd)
		}
	}
	return all
}

func (v *delver) stackAction(in stackInput) {
	d := v.Delve
	switch in.kind {
	case FaceKeeper:
		v.startStackFight(d.Stacks.Keeper)
	case LeaveStop:
		v.leaveStackStop()
	case UseTool:
		v.useTool(in)
	case PassStack:
		v.emit(Event{Kind: RoomPassed, Name: d.StackTop(in.stack).Name(v.Catalog)})
		d.Stacks.remove(in.stack)
		v.settleStacks()
	case UseStack:
		v.enterRoom(in.stack)
	}
}

// Peek and swap both reveal exactly the second copy. Swapping changes the
// order, never the stock, paid state, ability to fight or identity.
func (v *delver) useTool(in stackInput) {
	s := v.Delve.Stacks
	item, p := s.tool(in.tool), s.Piles[in.stack-1]
	revealed := p[1]
	v.revealStack(revealed)
	if item.Effect == "swap" {
		p[0], p[1] = p[1], p[0]
	}
	item.Charges--
	v.emit(Event{Kind: ToolUsed, Name: item.Name, Text: revealed.Name(v.Catalog), Amount: item.Charges})
}

// StackThreat gives the cost of completing an encounter. A merchant
// displays the cost of the first purchase, never a fee for entering.
func (r *Run) StackThreat(cmd Command) int {
	d := r.Delve
	if d == nil || d.Stacks == nil {
		return 0
	}
	if cmd.Kind == UseStack {
		if c := d.Find(cmd.Source); c != nil {
			return d.roomThreat(c)
		}
	}
	if cmd.Kind == TakeOffer && d.Visit != nil && d.Stacks.Active > 0 {
		return d.purchaseThreat(cmd.Offer)
	}
	return 0
}

func (d *Delve) roomThreat(c *DelveCard) int {
	k, p := c.kind(d.Catalog), d.plan().Stacks
	switch {
	case k.Kind == KeeperCard:
		return 0
	case k.elite():
		return p.EliteThreat
	case k.Kind == Monsters:
		return p.FightThreat
	case k.Kind == Stopping:
		return d.stopThreat(c)
	}
	return p.ServiceThreat
}

func (d *Delve) stopThreat(c *DelveCard) int {
	stop := StopID(c.ID).kind(d.Catalog)
	if d.Stacks.Paid[c.Num] || stop.ID == d.plan().Stacks.Camp {
		return 0
	}
	if len(stop.Offers) == 1 {
		return d.offerThreat(stop.Offers[0])
	}
	return d.plan().Stacks.ServiceThreat
}

// A vault's ranked deed is the whole price. A normal service instead
// takes the dungeon default once, even when it generates multiple rewards.
func (d *Delve) offerThreat(o Offer) int {
	if n, ok := authoredThreat(o, d.Level); ok {
		return n
	}
	return d.plan().Stacks.ServiceThreat
}

func authoredThreat(o Offer, level int) (int, bool) {
	amount := 0
	found := false
	for _, r := range o.does {
		if r.name == "threat" {
			amount += r.n.At(level)
			found = true
		}
	}
	return amount, found
}

func (d *Delve) purchaseThreat(i int) int {
	if i < 0 || i >= len(d.Visit.Wares) {
		return 0
	}
	o := d.Visit.Kind(d.Catalog, i)
	if d.Stacks.Paid[d.StackTop(d.Stacks.Active).Num] {
		again, _ := authoredThreat(o, d.Level) // it's part of what you're buying, so you get it each time
		return again
	}
	return d.offerThreat(o)
}

func (v *delver) enterRoom(stack int) {
	d := v.Delve
	c := d.StackTop(stack)
	s := d.Stacks
	s.Active = stack
	k := c.kind(v.Catalog)
	v.emit(Event{Kind: CardReached, Name: k.Name})
	switch k.Kind {
	case Monsters:
		v.startStackFight(c)
	case Stopping:
		v.visitStack(c)
	default:
		v.takeRoom(c)
		s.remove(stack)
		s.Active = 0
		v.afterStack()
	}
}

func (v *delver) takeRoom(c *DelveCard) {
	d := v.Delve
	k := c.kind(v.Catalog)
	v.addThreat(d.roomThreat(c))
	switch k.Kind {
	case Prize:
		v.emit(Event{Kind: TreasureGathered, Name: k.Name})
		k.onClaim(v, d.Stacks.Known[c.Num].Danger)
	case Treasure:
		v.take(c.worth(v.Catalog))
	default:
		v.happen(k.stackReach(), c.Level, passing{from: k.Name, card: c})
	}
	if v.outcome == Ongoing {
		v.pass(c)
	}
}

// Visits persist by copy even if a Hook covers the merchant. Generate
// stock on the first actual visit so looking below never opens a shop.
func (v *delver) visitStack(c *DelveCard) {
	d := v.Delve
	s := d.Stacks
	k := StopID(c.ID).kind(v.Catalog)
	d.Phase = Visiting
	if saved := s.Shops[c.Num]; saved != nil {
		d.Visit = saved
		return
	}
	v.forCopy(c, 2).openVisit(k)
	if d.Visit == nil {
		d.Phase = Browsing
		v.consumeStop(c)
		v.afterStack()
		return
	}
	s.Shops[c.Num] = d.Visit
}

// Existing board arrival taxes have no place on a browsable card.
// Apply any other authored effects once when a service is consumed.
func (v *delver) arrival(k StopKind) {
	v.happen(k.stackArrival(), v.Delve.Level, passing{from: k.Name})
}

func (v *delver) consumeStop(c *DelveCard) {
	d := v.Delve
	v.arrival(StopID(c.ID).kind(v.Catalog))
	v.addThreat(d.roomThreat(c))
	d.Stacks.remove(d.Stacks.Active)
	d.Stacks.Active = 0
}

func (v *delver) leaveStackStop() {
	d := v.Delve
	d.Stacks.Camped = d.Stacks.Active == 0
	d.Stacks.Active, d.Phase, d.Visit = 0, Browsing, nil
	v.settleStacks()
}

// takeOffer has already paid the memory price and run the offer deeds.
// Only the first accepted transaction is noisy. Reopening is free.
func (v *delver) finishStackOffer(o Offer) {
	d := v.Delve
	s := d.Stacks
	if s.Active == 0 {
		s.Camped, d.Visit, d.Phase = true, nil, Browsing
	} else {
		v.finishService(o)
	}
	v.afterStack()
}

func (v *delver) finishService(o Offer) {
	d := v.Delve
	s := d.Stacks
	c := d.StackTop(s.Active)
	k := d.Visit.Stop.kind(v.Catalog)
	if !s.Paid[c.Num] {
		s.Paid[c.Num] = true
		v.arrival(k)
		if _, custom := authoredThreat(o, d.Level); !custom {
			v.addThreat(d.plan().Stacks.ServiceThreat)
		}
	}
	s.Shops[c.Num] = d.Visit
	if !k.Merchant {
		s.remove(s.Active)
		s.Active, d.Visit, d.Phase = 0, nil, Browsing
	}
}
