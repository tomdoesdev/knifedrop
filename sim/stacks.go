package sim

import (
	"maps"
	"math/rand/v2"
	"slices"
)

// These phases are shared by all clients. An active battle is still a Fight,
// with a frozen source until it ends, so a loss can never advance a pile.
const (
	Browsing    Phase = "stacks"
	Visiting    Phase = "visit"
	Approaching Phase = "keeper"
)

// StackReveal stores the inputs that must not drift when another stack
// advances. The actual team and rank live on the physical card itself.
type StackReveal struct {
	Fought int
	Danger int
}

// StackState owns one level. Only permanent run progress (collars, class,
// purchase limits, threat and early wins) lives beyond it on Delve.
type StackState struct {
	Piles      [3][]*DelveCard
	Known      map[int]StackReveal
	Tools      []StackTool
	Shops      map[int]*Visit
	Paid       map[int]bool
	Goal, Wins int
	LastDanger int
	Active     int // one-based source until its fight or visit ends
	Pending    *StairFight
	Keeper     *DelveCard
	Echoes     []*DelveCard // surviving summons affect the next encounter
	Camped     bool
}

// Saves and forecasts need independent copies, including stock on a
// merchant that is currently covered or open in another view.
func (s *StackState) clone() *StackState {
	if s == nil {
		return nil
	}
	out := *s
	for i, pile := range s.Piles {
		out.Piles[i] = cloneCards(pile)
	}
	out.Known = maps.Clone(s.Known)
	out.Tools = slices.Clone(s.Tools)
	out.Paid = maps.Clone(s.Paid)
	out.Shops = maps.Clone(s.Shops)
	for n, shop := range s.Shops {
		out.Shops[n] = shop.clone()
	}
	out.Pending = s.Pending.clone()
	out.Keeper = s.Keeper.clone()
	out.Echoes = cloneCards(s.Echoes)
	return &out
}

// StackTop returns nil for stale targets, including a card whose successor
// has not yet been revealed because the player is still taking loot.
func (d *Delve) StackTop(stack int) *DelveCard {
	if d.Stacks == nil || stack < 1 || stack > len(d.Stacks.Piles) {
		return nil
	}
	pile := d.Stacks.Piles[stack-1]
	if len(pile) == 0 {
		return nil
	}
	if _, ok := d.Stacks.Known[pile[0].Num]; !ok {
		return nil
	}
	return pile[0]
}

// A known card can be either face up or covered by a single other card.
func (s *StackState) knownCards() []*DelveCard {
	if s.Keeper != nil {
		return []*DelveCard{s.Keeper}
	}
	var out []*DelveCard
	for _, p := range s.Piles {
		for _, c := range p[:min(2, len(p))] {
			if _, ok := s.Known[c.Num]; ok {
				out = append(out, c)
			}
		}
	}
	return out
}

// enterDungeon confines the historical layout to explicit board fixtures
// and content packs that have yet to declare any stacks.
func (v *delver) enterDungeon(start DelveStart) {
	p := v.Delve.plan()
	scripted := hasPiles(start.Piles)
	board := start.Exact || start.Shape != (Board{})
	if p.Stacks == nil || board && !scripted && len(p.Levels[0].Deck) > 0 {
		v.enterStair(start)
		return
	}
	v.Delve.Level = max(1, start.Level)
	v.enterStacks(start.Piles)
}

func hasPiles(piles [3][]*DelveCard) bool {
	return slices.ContainsFunc(piles[:], func(p []*DelveCard) bool { return len(p) > 0 })
}

// enterStacks replays reached notice tiers into the new reserve, never into
// displayed piles. The next level is the only normal way tools recharge.
func (v *delver) enterStacks(piles [3][]*DelveCard) {
	d := v.Delve
	d.Phase, d.Round, d.Alert = Browsing, 1, d.Seen
	d.Deck, d.Visit = nil, nil
	d.Stacks = &StackState{}
	v.emit(Event{Kind: WentDown, Amount: d.Level})
	for range d.Seen {
		d.plan().onNotice(v)
	}
	if hasPiles(piles) {
		v.dealExactStacks(piles)
	} else {
		v.dealStacks()
	}
	s := d.Stacks
	s.Known = make(map[int]StackReveal)
	s.Shops = make(map[int]*Visit)
	s.Paid = make(map[int]bool)
	v.settleStacks()
}

// CheckStackDeal validates scripted prefixes before creating physical
// copies. A short teaching scenario still has enough fights to reach camp.
func (cat *Catalog) CheckStackDeal(start DelveStart) error {
	p, ok := cat.FindDelve(start.ID)
	if !ok || p.Stacks == nil || start.Level < 0 || start.Level > len(p.Levels) {
		return errStackDeal
	}
	return checkEach(start.Piles[:], func(cards []*DelveCard) error {
		return cat.checkStackPrefix(p, max(1, start.Level), cards)
	})
}

func (cat *Catalog) checkStackPrefix(plan DelvePlan, level int, cards []*DelveCard) error {
	if len(cards) == 0 || len(cards) > 256 {
		return errStackDeal
	}
	if err := checkCards(cat, "stack", cards); err != nil {
		return err
	}
	for _, c := range cards {
		if !cat.canRevealStack(plan, level, c.ID) || c.Was != "" || c.Fixed || c.Free != 0 || len(c.Band) > 0 {
			return errStackDeal
		}
	}
	return nil
}

func (v *delver) dealExactStacks(piles [3][]*DelveCard) {
	d := v.Delve
	p := d.plan().Stacks
	s := d.Stacks
	s.Goal, s.Tools = p.Goal, slices.Clone(p.Tools)
	for i, pile := range piles {
		fights := d.fightCount(pile)
		for _, c := range pile {
			s.Piles[i] = append(s.Piles[i], d.newCard(c.ID, c.Level))
		}
		for ; fights < p.Goal; fights++ {
			s.Piles[i] = append(s.Piles[i], d.newCard(p.Padding, 1))
		}
	}
}

func (d *Delve) fightCount(pile []*DelveCard) int {
	return countWhere(pile, func(c *DelveCard) bool { return c.kind(d.Catalog).fights() })
}

// Local randomness is anchored to the physical copy and purpose. Looking
// underneath a card or opening a shop cannot perturb combat or reward RNG.
func (v *delver) forCopy(c *DelveCard, purpose uint64) *delver {
	child := newDelver(v.Person, v.Delve, v.seed)
	child.stream = rand.New(rand.NewPCG(v.seed, purpose<<48|uint64(c.Num)))
	return child
}

func (v *delver) revealStack(c *DelveCard) {
	d := v.Delve
	s := d.Stacks
	if _, known := s.Known[c.Num]; known {
		return
	}
	v.forCopy(c, 1).discloseStack(c)
	s.Known[c.Num] = StackReveal{Fought: d.Fought, Danger: max(1, s.LastDanger)}
}

// Only settlement discloses a successor. In particular, a final victory or
// a full threat meter cannot leak the contents of a room about to expire.
func (v *delver) showTops() {
	for _, p := range v.Delve.Stacks.Piles {
		if len(p) > 0 {
			v.revealStack(p[0])
		}
	}
}

// Consuming a room retires all knowledge and stock attached to its copy.
func (s *StackState) remove(stack int) {
	p := s.Piles[stack-1]
	n := p[0].Num
	delete(s.Known, n)
	delete(s.Shops, n)
	delete(s.Paid, n)
	s.Piles[stack-1] = slices.Delete(p, 0, 1)
}
