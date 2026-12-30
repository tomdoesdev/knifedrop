package sim

import (
	"cmp"
	"errors"
	"reflect"
	"slices"
)

var errStackSave = errors.New("invalid saved stack journey")

// Check the level and card references first. Later checks can then use
// the catalog safely, including when restoring a fight's opening.
func (s Save) checkStackSave(plan DelvePlan) error {
	d := s.Delve
	if plan.Stacks == nil || d.Level < 1 || d.Level > len(plan.Levels) || d.Stair != nil {
		return errStackSave
	}
	if err := d.Stacks.checkProgress(plan.Stacks, d); err != nil {
		return err
	}
	if err := d.checkStackCards(); err != nil {
		return err
	}
	if err := d.checkStackVisits(); err != nil {
		return err
	}
	return s.checkStackPhase()
}

func (s *StackState) checkProgress(p *StackPlan, d *Delve) error {
	if s.Goal != p.Goal || s.Wins < 0 || s.Wins > s.Goal || s.LastDanger < 0 || s.LastDanger > TopLevel {
		return errStackSave
	}
	if s.Known == nil || s.Shops == nil || s.Paid == nil || len(s.Tools) != len(p.Tools) {
		return errStackSave
	}
	return cmp.Or(s.checkTools(p), d.checkStackCounters(), needs(d.Catalog, "an elite", d.Led))
}

func (s *StackState) checkTools(p *StackPlan) error {
	for i, t := range s.Tools {
		def := p.Tools[i]
		if def.ID != t.ID || def.Effect != t.Effect || t.Charges < 0 || t.Charges > def.Charges {
			return errStackSave
		}
		def.Charges = t.Charges
		s.Tools[i] = def // take presentation from the current catalog
	}
	return nil
}

func (d *Delve) checkStackCounters() error {
	if d.Seen < 0 || d.Seen > mostSeen || d.Fought < 0 || d.Collars < 0 || d.Rolled < 0 {
		return errStackSave
	}
	if (d.Stacks.Wins == 0) != (d.Stacks.LastDanger == 0) {
		return errStackSave
	}
	return errorIf(len(d.Row)+len(d.Hand)+len(d.Grids) > 0, errStackSave)
}

func (d *Delve) checkStackCards() error {
	s := d.Stacks
	all := slices.Concat(d.Deck, s.Echoes)
	for _, p := range s.Piles {
		all = append(all, p...)
	}
	if s.Keeper != nil {
		all = append(all, s.Keeper)
	}
	if err := checkCards(d.Catalog, "in stacks", all); err != nil {
		return err
	}
	if err := d.uniqueStackCopies(all); err != nil {
		return err
	}
	if !d.Catalog.ValidStairDeck(d.Deck) {
		return errStackSave
	}
	return d.checkKnowledge()
}

func (d *Delve) uniqueStackCopies(cards []*DelveCard) error {
	seen := map[int]bool{}
	for _, c := range cards {
		if seen[c.Num] || c.Num < 1 || c.Num > d.Made {
			return errStackSave
		}
		seen[c.Num] = true
	}
	return nil
}

// Knowledge can only cover a top card or the one directly underneath.
// After consuming a room, the next top stays unknown until loot is settled.
func (d *Delve) checkKnowledge() error {
	for _, pile := range d.Stacks.Piles {
		for i, c := range pile {
			if err := d.checkStackCopy(i, c); err != nil {
				return err
			}
		}
	}
	s := d.Stacks
	return errorIf(s.Keeper == nil && len(s.knownCards()) != len(s.Known), errStackSave)
}

func (d *Delve) checkStackCopy(i int, c *DelveCard) error {
	if !d.Catalog.canRevealStack(d.plan(), d.Level, c.ID) {
		return errStackSave
	}
	info, seen := d.Stacks.Known[c.Num]
	if !seen {
		return errorIf(c.Was != "" || len(c.Band) != 0, errStackSave)
	}
	if i > 1 || c.kind(d.Catalog).Hidden {
		return errStackSave
	}
	return info.check(d, c)
}

func (known StackReveal) check(d *Delve, c *DelveCard) error {
	if known.Fought < 0 || known.Fought > d.Fought || known.Danger < 1 || known.Danger > TopLevel {
		return errStackSave
	}
	if c.kind(d.Catalog).Kind == Monsters {
		return errorIf(len(c.Band) < 1 || len(c.Band) > keeperSize, errStackSave)
	}
	return errorIf(len(c.Band) > 0, errStackSave)
}

func (d *Delve) checkStackVisits() error {
	for num, shop := range d.Stacks.Shops {
		if err := d.checkShop(num, shop); err != nil {
			return err
		}
	}
	for n, paid := range d.Stacks.Paid {
		if !paid || d.Stacks.Shops[n] == nil {
			return errStackSave
		}
	}
	return d.Visit.check(d.Catalog)
}

// A covered visit must still match its original stop. Reject impossible
// stock even between fights, when the catalog may have been edited.
func (d *Delve) checkShop(num int, shop *Visit) error {
	c := d.Find(num)
	if c == nil || shop == nil || shop.Stop != StopID(c.ID) || shop.check(d.Catalog) != nil {
		return errStackSave
	}
	if err := shop.checkStock(d.Catalog); err != nil {
		return err
	}
	return errorIf(d.Stacks.Paid[num] != (shop.Taken > 0), errStackSave)
}

func (v *Visit) checkStock(cat *Catalog) error {
	stop := v.Stop.kind(cat)
	if len(stop.Offers) == 0 || (stop.Picks > 0 && v.Taken > stop.Picks) {
		return errStackSave
	}
	count := 0
	stocked := make([]int, len(stop.Offers))
	for _, w := range v.Wares {
		o := stop.Offers[w.Offer]
		stocked[w.Offer]++
		if !w.inStock(cat, o, stocked[w.Offer]) {
			return errStackSave
		}
		count += w.Taken
	}
	return errorIf(count != v.Taken, errStackSave)
}

// Only equipment offers may reference equipment. Limits apply per
// displayed ware, including duplicate copies of the same card.
func (w Ware) inStock(cat *Catalog, o Offer, shown int) bool {
	if w.Taken > o.most || shown > max(1, o.count) {
		return false
	}
	return w.Card == "" || w.Card.kind(cat).Item() == (o.stock == "items")
}

// Only a rewards screen may hold a deferred return. No gameplay command
// may resume at the table after the meter has reached interception.
func (s Save) checkStackPhase() error {
	d := s.Delve
	if (d.Phase == Choosing) != (len(d.Found) > 0) {
		return errStackSave
	}
	if err := checkOffers(d.Catalog, d.Found, d.Phase == Choosing); err != nil {
		return err
	}
	phase := d.Phase
	if phase == Choosing {
		phase = d.Resume
	}
	if err := s.checkStackReturn(phase); err != nil {
		return err
	}
	if err := d.checkReserve(); err != nil {
		return err
	}
	switch phase {
	case Browsing:
		return d.checkTable(s.Fighting)
	case Visiting:
		return d.checkVisitSource()
	case Approaching:
		return d.checkBossSource(s.Fighting)
	}
	return errStackSave
}

func (s Save) checkStackReturn(phase Phase) error {
	d := s.Delve
	if (d.Phase == Choosing) != (d.Resume != "") || (d.Visit != nil) != (phase == Visiting) {
		return errStackSave
	}
	if (d.Stacks.Pending != nil) != s.Fighting || d.Door != (phase == Approaching) || (d.Stacks.Keeper != nil) != d.Door {
		return errStackSave
	}
	return s.checkStackThreat()
}

func (s Save) checkStackThreat() error {
	d := s.Delve
	if s.You.Threat < 0 || s.You.Threat > FullThreat || d.Seen != min(mostSeen, s.You.Threat/ThreatLevel) {
		return errStackSave
	}
	return errorIf(s.You.Threat == FullThreat && !d.Door && d.Phase != Choosing, errStackSave)
}

func (d *Delve) checkTable(fighting bool) error {
	s := d.Stacks
	if fighting {
		c := d.StackTop(s.Active)
		if c == nil || !c.kind(d.Catalog).fights() || d.Phase != Browsing {
			return errStackSave
		}
		return d.checkStackOpening(c)
	}
	return errorIf(s.Active != 0 || (s.Camped && d.Phase != Choosing), errStackSave)
}

// A save can be inside a shop or reward panel. Check the destination
// behind it as well, so closing that panel cannot strand a player.
func (d *Delve) checkReserve() error {
	s := d.Stacks
	if d.Door || s.Camped || (d.Visit != nil && s.Active == 0) {
		return d.checkExpired()
	}
	if s.Wins == s.Goal && d.Phase != Choosing {
		return errStackSave
	}
	return d.checkRemainingFights()
}

func (d *Delve) checkRemainingFights() error {
	s := d.Stacks
	fights := 0
	for i, p := range s.Piles {
		if d.Phase != Choosing && len(p) > 0 && d.StackTop(i+1) == nil {
			return errStackSave
		}
		fights += d.fightCount(p)
	}
	return errorIf(fights+s.Wins < s.Goal, errStackSave)
}

func (d *Delve) checkExpired() error {
	s := d.Stacks
	if hasPiles(s.Piles) || len(s.Known)+len(s.Shops) > 0 || s.Active != 0 {
		return errStackSave
	}
	return errorIf(!d.Door && s.Wins != s.Goal, errStackSave)
}

func (d *Delve) checkVisitSource() error {
	s := d.Stacks
	if s.Pending != nil {
		return errStackSave
	}
	if s.Active == 0 {
		if s.Camped || d.Visit.Stop != d.plan().Stacks.Camp || d.Visit.Taken != 0 {
			return errStackSave
		}
		return d.Visit.checkStock(d.Catalog)
	}
	c := d.StackTop(s.Active)
	return errorIf(c == nil || !reflect.DeepEqual(d.Visit, s.Shops[c.Num]), errStackSave)
}

func (d *Delve) checkBossSource(fighting bool) error {
	s := d.Stacks
	if s.Active != 0 || s.Keeper.ID != d.plan().Keeper || d.Phase != Approaching {
		return errStackSave
	}
	if fighting {
		return d.checkStackOpening(s.Keeper)
	}
	return nil
}

func (d *Delve) checkStackOpening(c *DelveCard) error {
	return errorIf(!reflect.DeepEqual(d.Stacks.Pending, freeze(d.stackClash(c))), errStackSave)
}
