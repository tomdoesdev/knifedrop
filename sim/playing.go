package sim

import (
	"fmt"
	"slices"
)

func (f *Fight) canPlay(c Command) error {
	switch {
	case f.Winded:
		return ErrWinded
	case !within(f.Hand, c.Index):
		return ErrNoCard
	}
	if len(c.Remove) > 0 && !f.Hand[c.Index].Kind().Item() {
		return ErrReplace
	}
	if c.Way == Absorb {
		if f.Absorbs(f.Hand[c.Index]) == 0 {
			return ErrNotTaken
		}
		return nil
	}
	held := f.Hand[c.Index]
	if held.Kind().Item() {
		return f.Adventurer.checkSwap(f.Equipped, held, c.Remove)
	}
	return f.canPlayCard(f.Kind(held), c)
}

func (f *Fight) canPlayCard(card CardKind, c Command) error {
	switch {
	case card.Play == nil:
		return ErrUnplayable
	case card.Targeted:
		return f.checkTarget(card, c.Target)
	case card.Choose != (Choices{}):
		return f.checkChoice(card, c)
	}
	return nil
}

func (f *Fight) play(c Command) {
	if c.Way == Absorb {
		f.absorb(c)
		return
	}
	card := takeOut(&f.Hand, c.Index)
	f.emit(cardEvent(CardPlayed, card))
	cost, overexerted := f.Cost(card), f.WouldOverexert(card)
	enemies := len(f.Enemies)
	f.chosen = c
	f.playFromHand(card, c.Target)
	f.chosen = Command{}
	if len(f.Enemies) == 0 {
		f.fought.LastHeld = card.held
	}
	if card.Kind().Loud {
		f.makeNoise(1)
	}
	f.putAway(card) // last, so a card that draws can't shuffle itself back in

	f.Exertion += cost
	if overexerted {
		f.pushTooFar()
	}
	if f.settle() { // you keep the Strain, even if this card won the fight
		return
	}
	if !overexerted {
		f.follow(card)
		return
	}
	unplayed := f.breaths() // before you're winded, because they still count this turn
	f.tireOut(len(f.Enemies) < enemies)
	f.enemiesAct(unplayed)
}

// pushTooFar puts a Strain in your deck. Locked pips are what it costs you now, so this is for later.
func (f *Fight) pushTooFar() {
	f.fought.Overexerted++
	strain := f.newCard(Strain)
	f.Discard = append(f.Discard, strain)
	f.emit(cardEvent(Overexerted, strain))
	f.happens(You, onOverexert, moment{})
}

// putAway is where a card goes once you've played it.
func (f *Fight) putAway(card Card) {
	if card.Kind().Item() {
		return
	}
	card = card.afterHolding()
	if k := card.Kind(); k.Lasts && !k.Negative() || k.Ground || k.earned || k.temporary { // it's used up
		f.Graveyard = append(f.Graveyard, card)
		return
	}
	f.Discard = append(f.Discard, card)
}

// playFromHand charges footwork once per attack card, even when it hits several
// times. Bar previews need the same charge. Quick actions bypass it.
func (f *Fight) playFromHand(card Card, target Rank) {
	f.carryOut(card, target)
	if f.Kind(card).attack() {
		f.attacked()
	}
}

// Repeats reports the doubled attack after someone misses you. Overexertion
// already doubles its own card and never stacks with this effect.
func (f *Fight) Repeats(card Card) bool {
	return f.Kind(card).attack() && f.Has(You, twice)
}

// carryOut does what a card or item says.
func (f *Fight) carryOut(card Card, target Rank) {
	f.using, f.bonus, f.swinging = card, f.attackBonus(card), f.Kind(card).attack()
	f.as(source{name: string(card.ID)}, func() {
		switch {
		case card.Kind().Item():
			f.perform(card, target)
		case f.WouldOverexert(card):
			f.playTwice(card, target, "You give it everything", f.performAgain)
		case f.Repeats(card):
			f.playTwice(card, target, "They missed you", f.perform)
		default:
			f.perform(card, target)
		}
	})
	f.using, f.bonus, f.swinging = Card{}, nil, false
}

// playTwice is mostly the reward for giving a card everything you have left. The second
// time follows whoever it was aimed at, in case the first one moved them.
func (f *Fight) playTwice(card Card, target Rank, why string, again func(Card, Rank)) {
	i, enemies := f.enemyAt(target), len(f.Enemies)
	f.perform(card, target)
	if len(f.Enemies) == 0 {
		return
	}
	if i >= 0 && len(f.Enemies) == enemies { // if anyone died, they've changed places in the list
		target = f.Enemies[i].At
	}
	said := len(f.events)
	again(card, target)
	if len(f.events) > said { // otherwise there was nobody left to hit
		e := cardEvent(PlayedAgain, card)
		e.Text = why
		f.events = slices.Insert(f.events, said, e)
	}
}

func (f *Fight) canClear(c Command) error {
	if f.Winded {
		return ErrWinded
	}
	if !within(f.Hand, c.Index) {
		return ErrNoCard
	}
	card := f.Hand[c.Index].Kind()
	if !card.Negative() {
		return ErrNotClear
	}
	if card.stuck {
		return card.clearCost()
	}
	return f.canPayToClear(card, c)
}

// canPayToClear checks the cards you'd give up.
func (f *Fight) canPayToClear(card CardKind, c Command) error {
	if slices.Contains(c.Discard, c.Index) {
		return ErrBadDiscard
	}
	if err := f.canGiveUp(c.Discard); err != nil {
		return err
	}
	notAttack := func(i int) bool { return !f.Hand[i].Kind().attack() }
	if len(c.Discard) != card.clearCards+card.clearAttacks || card.clearAttacks > 0 && slices.ContainsFunc(c.Discard, notAttack) {
		return card.clearCost()
	}
	return nil
}

// canGiveUp says why you can't discard some cards of your choice.
func (f *Fight) canGiveUp(cards []int) error {
	for n, i := range cards {
		if !within(f.Hand, i) {
			return ErrNoCard
		}
		if slices.Contains(cards[:n], i) || !f.Hand[i].Spare() {
			return ErrBadDiscard
		}
	}
	return nil
}

// canDrop is for when your hand is too full. You can't do anything else until it isn't.
func (f *Fight) canDrop(c Command) error {
	switch {
	case f.Drop == 0:
		return ErrNoDrop
	case c.Kind != DropCards, len(c.Discard) != f.Drop:
		return fmt.Errorf("your hand is too full. Cards to discard first: %d", f.Drop)
	}
	return f.canGiveUp(c.Discard)
}

func (f *Fight) drop(c Command) {
	var kept []Card
	for i, card := range f.Hand {
		if !slices.Contains(c.Discard, i) {
			kept = append(kept, card)
			continue
		}
		f.Discard = append(f.Discard, card.afterHolding())
		f.emit(cardEvent(CardDropped, card))
	}
	f.Hand, f.Drop = kept, 0
}

// stillHolding is what cards that get in your way do as your turn ends.
func (f *Fight) stillHolding() {
	for _, card := range slices.Clone(f.Hand) {
		if do := card.Kind().onWait; do != nil {
			f.as(source{name: string(card.ID)}, func() { do(f, You, moment{card: true, holding: card.Num}) })
		}
	}
}

// vanish takes a card you're holding out of the fight altogether, so it isn't in any pile.
func (f *Fight) vanish(num int) {
	f.Hand = slices.DeleteFunc(f.Hand, func(c Card) bool { return c.Num == num })
}

// letGo discards one card you're holding, without you choosing to.
func (f *Fight) letGo(num int) {
	i := slices.IndexFunc(f.Hand, func(c Card) bool { return c.Num == num })
	if i < 0 {
		return
	}
	card := takeOut(&f.Hand, i)
	f.Discard = append(f.Discard, card.afterHolding())
	f.emit(cardEvent(CardDropped, card))
}

func (f *Fight) clear(c Command) {
	card := f.Hand[c.Index]
	var kept []Card
	for i, other := range f.Hand {
		switch {
		case i == c.Index:
			f.Graveyard = append(f.Graveyard, other)
		case slices.Contains(c.Discard, i):
			f.Discard = append(f.Discard, other.afterHolding())
		default:
			kept = append(kept, other)
		}
	}
	f.Hand = kept
	f.cleared(card)
}

// Strains is how many are in your deck.
func (f *Fight) Strains() int {
	return countOf(Strain, f.Hand, f.Draw, f.Discard)
}

// WouldOverexert says whether playing a card now would fill what you can use of the bar. One that
// costs nothing never does, even if the bar's already full.
func (f *Fight) WouldOverexert(card Card) bool {
	cost := f.Cost(card)
	return cost > 0 && f.Exertion+cost >= f.Limit()
}

// Cost is how much exertion a card adds, whoever you aim it at.
func (f *Fight) Cost(card Card) int {
	kind := f.Kind(card)
	cost := kind.Cost
	if kind.attack() {
		cost -= f.attacks * f.extra(You, AttackDiscount)
	}
	return max(kind.leastCost(), cost)
}

// leastCost is what a card costs, however easy it gets. An attack that draws is never free,
// or it could keep finding you more of them.
func (c CardKind) leastCost() int {
	if c.draws && c.attack() {
		return 1
	}
	return 0
}

// AttackBonus is the extra damage a card would do now, on top of its own.
func (f *Fight) AttackBonus(card Card) int { return f.attackBonus(card).total() }

func (f *Fight) attackBonus(card Card) Sum {
	if !f.Kind(card).attack() {
		return nil
	}
	return f.cardBonus(card).with(f.fleetingBonus()...)
}

// cardBonus follows the specific card through every blow of a multi-hit attack.
func (f *Fight) cardBonus(card Card) Sum {
	return f.lastingBonus().with(f.adding(You, HeldDamage, card.held)...)
}

// quartersLost counts complete quarters even when maximum health isn't divisible by four.
func quartersLost(health, full int) int {
	return 4 * max(0, full-health) / max(1, full)
}

// lastingBonus is what every blow of yours gets, however many there are.
func (f *Fight) lastingBonus() Sum {
	n := f.tiredBonus()
	for _, a := range f.Auras(You) {
		n = n.with(Part{a.Adds(DamageDealt) - f.fleeting(a.ID), a.Name})
	}
	n = n.with(f.adding(You, BloodiedDamage, quartersLost(f.Health, f.MaxHealth()))...)
	if you := f.Adventurer.Kind(); you.attackBonus != nil {
		n = n.with(Part{you.attackBonus(f), you.Name + "'s passive"})
	}
	return n
}

// fleetingBonus is from what one attack uses up, so only its first blow gets it.
func (f *Fight) fleetingBonus() Sum {
	var n Sum
	for _, a := range f.Auras(You) {
		n = n.with(Part{f.fleeting(a.ID), a.Name})
	}
	return n
}

// fleeting is how much of an aura's damage is only for one attack.
func (f *Fight) fleeting(id AuraID) int {
	n := 0
	for _, g := range f.grants {
		if g.on == You && g.aura == id && g.until == untilAttack {
			n += g.stacks * id.Kind().adds(DamageDealt)
		}
	}
	return n
}
