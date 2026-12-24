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
	if c.Way == Absorb {
		if f.Absorbs(f.Hand[c.Index]) == 0 {
			return ErrNotTaken
		}
		return nil
	}
	return f.canPlayCard(f.Kind(f.Hand[c.Index]), c)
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
	// Worked out first, because a card could move or kill whoever's in the way.
	cost, overexerted := f.Cost(card, c.Target), f.WouldOverexert(card, c.Target)
	enemies := len(f.Enemies)
	f.chosen = c
	f.carryOut(card, c.Target)
	f.chosen = Command{}
	if f.Kind(card).attack() {
		f.attacked()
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
	f.catchBreath(len(f.Enemies) < enemies)
	f.enemiesAct(unplayed)
}

// pushTooFar puts a Strain on top of your draw pile, so you have to deal with it next.
func (f *Fight) pushTooFar() {
	strain := f.newCard(Strain)
	f.Draw = append(f.Draw, strain)
	f.emit(cardEvent(Overexerted, strain))
	if n := f.strength(You, coverUp); n > 0 {
		f.gainBlock(n)
	}
}

// catchBreath is what overexerting does to your next turn. You lose it, unless you've
// just killed someone, or nothing tires you.
func (f *Fight) catchBreath(killed bool) {
	switch {
	case killed:
		f.emit(Event{Kind: BreathKept, Text: "The kill steadies you"})
	case f.Has(You, tireless):
		f.emit(Event{Kind: BreathKept, Text: "You don't tire"})
	default:
		f.Winded = true
	}
}

// putAway is where a card goes once you've played it.
func (f *Fight) putAway(card Card) {
	if k := card.Kind(); k.Lasts && !k.Negative() || k.Ground || k.earned { // it's used up
		f.Graveyard = append(f.Graveyard, card)
		return
	}
	f.Discard = append(f.Discard, card)
}

// carryOut does what a card or item says.
func (f *Fight) carryOut(card Card, target Rank) {
	f.using, f.bonus, f.swinging = card, f.AttackBonus(card), f.Kind(card).attack()
	f.as(source{name: string(card.ID)}, func() {
		switch {
		case f.WouldOverexert(card, target):
			f.playTwice(card, target, "You give it everything", f.performAgain)
		case f.swinging && f.Has(You, twice):
			f.playTwice(card, target, "Nobody's touched you", f.perform)
		default:
			f.perform(card, target)
		}
	})
	f.using, f.bonus, f.swinging = Card{}, 0, false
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
	if card.clearHeld > 0 {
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
		if slices.Contains(cards[:n], i) || !f.Hand[i].Kind().Spare() {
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
		f.Discard = append(f.Discard, card)
		f.emit(cardEvent(CardDropped, card))
	}
	f.Hand, f.Drop = kept, 0
}

func (f *Fight) clear(c Command) {
	card := f.Hand[c.Index]
	var kept []Card
	for i, other := range f.Hand {
		switch {
		case i == c.Index:
			f.Graveyard = append(f.Graveyard, other)
		case slices.Contains(c.Discard, i):
			f.Discard = append(f.Discard, other)
		default:
			kept = append(kept, other)
		}
	}
	f.Hand = kept
	f.cleared(card)
	if card.Kind().breaksChains {
		f.breakChains()
	}
}

// Sheds is which card in your hand you'd clear by ending your turn now, or -1.
// It's only ever one, however long you hold back.
func (f *Fight) Sheds() int {
	unplayed := f.breaths()
	return slices.IndexFunc(f.Hand, func(card Card) bool {
		held := card.Kind().clearHeld
		return held > 0 && unplayed >= held
	})
}

// Strains is how many you have, not counting any you've cleared.
func (f *Fight) Strains() int {
	return countOf(Strain, f.Hand, f.Draw, f.Discard)
}

// WouldOverexert says whether playing a card now would fill the bar. One that
// costs nothing never does, even if the bar's already full.
func (f *Fight) WouldOverexert(card Card, target Rank) bool {
	cost := f.Cost(card, target)
	return !card.Kind().Item() && cost > 0 && f.Exertion+cost >= BarSize
}

// Cost is how much exertion a card adds when aimed at a square. Each enemy in
// the way adds 1, unless the card is made for reach.
func (f *Fight) Cost(card Card, target Rank) int {
	kind := f.Kind(card)
	cost := kind.Cost
	if kind.Targeted && !kind.Reach && !kind.Item() {
		cost += f.inTheWay(target)
	}
	if kind.attack() {
		cost -= f.attacks * f.strength(You, avalanche)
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
func (f *Fight) AttackBonus(card Card) int {
	if !f.Kind(card).attack() {
		return 0
	}
	return f.lastingBonus() + f.fleetingBonus()
}

// lastingBonus is what every blow of yours gets, however many there are.
func (f *Fight) lastingBonus() int {
	n := f.tiredBonus() + f.extra(You, DamageDealt) - f.fleetingBonus()
	if bonus := f.Adventurer.Kind().attackBonus; bonus != nil {
		n += bonus(f)
	}
	return n
}

// fleetingBonus is from what one attack uses up, so only its first blow gets it.
func (f *Fight) fleetingBonus() int {
	n := 0
	for _, a := range f.Auras(You) {
		if a.spentBy == spentByAttack {
			n += a.Adds(DamageDealt)
		}
	}
	return n
}
