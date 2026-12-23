package sim

import (
	"slices"
)

func (f *Fight) canPlay(c Command) error {
	inHand := within(f.Hand, c.Index)
	switch {
	case inHand && f.Hand[c.Index].Kind().Item():
		return f.canUseItem(f.Hand[c.Index], c)
	case f.Winded:
		return ErrWinded
	case !inHand:
		return ErrNoCard
	}
	return f.canPlayCard(f.Hand[c.Index].Kind(), c)
}

func (f *Fight) canPlayCard(card CardKind, c Command) error {
	switch {
	case card.Play == nil:
		return ErrUnplayable
	case card.Targeted && !f.canAim(c.Target):
		return ErrNoTarget
	case card.Pay > 0 && f.Health <= card.Pay:
		return ErrTooHurt
	case card.Choose != (Choices{}):
		return f.checkChoice(card, c)
	}
	return nil
}

func (f *Fight) play(c Command) {
	card := takeOut(&f.Hand, c.Index)
	if card.Kind().Item() {
		f.useItem(card, c)
		return
	}
	f.emit(cardEvent(CardPlayed, card))
	// Worked out first, because a card could move or kill whoever's in the way.
	cost, overexerted := f.Cost(card, c.Target), f.WouldOverexert(card, c.Target)
	enemies := len(f.Enemies)
	if pay := card.Kind().Pay; pay > 0 {
		f.Health -= pay
		f.emit(Event{Kind: HealthPaid, Amount: pay})
	}
	f.chosen = c
	f.carryOut(card, c.Target)
	f.chosen = Command{}
	if card.Kind().Loud {
		f.makeNoise(1)
	}
	f.putAway(card) // last, so a card that draws can't shuffle itself back in

	f.Exertion += cost
	if overexerted {
		strain := f.newCard(Strain)
		f.Draw = append(f.Draw, strain) // on top, so you have to deal with it next
		f.emit(cardEvent(Overexerted, strain))
	}
	switch {
	case f.settle(): // you keep the Strain, even if this card won the fight
	case overexerted:
		f.Winded = len(f.Enemies) == enemies
		if !f.Winded {
			f.emit(Event{Kind: BreathKept})
		}
		f.enemiesAct()
	}
}

// putAway is where a card goes once you've played it.
func (f *Fight) putAway(card Card) {
	if card.Kind().Lasts { // it's used up
		f.Graveyard = append(f.Graveyard, card)
		return
	}
	f.Discard = append(f.Discard, card)
}

// carryOut does what a card or item says.
func (f *Fight) carryOut(card Card, target Rank) {
	f.using, f.bonus = card, f.AttackBonus(card)
	f.as(source{name: string(card.ID)}, func() {
		if f.WouldOverexert(card, target) {
			f.playTwice(card, target)
		} else {
			card.Kind().Play(f, target)
		}
	})
	f.using, f.bonus = Card{}, 0
}

// playTwice is the reward for giving a card everything you have left. The second
// time follows whoever it was aimed at, in case the first one moved them.
func (f *Fight) playTwice(card Card, target Rank) {
	i, enemies := f.enemyAt(target), len(f.Enemies)
	card.Kind().Play(f, target)
	if len(f.Enemies) == 0 {
		return
	}
	if i >= 0 && len(f.Enemies) == enemies { // if anyone died, they've changed places in the list
		target = f.Enemies[i].At
	}
	said := len(f.events)
	card.Kind().Play(f, target)
	if len(f.events) > said { // otherwise there was nobody left to hit
		f.events = slices.Insert(f.events, said, cardEvent(PlayedAgain, card))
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
	attacks := 0
	for n, i := range c.Discard {
		if err := f.canGiveUp(c, n); err != nil {
			return err
		}
		given := f.Hand[i].Kind()
		if card.clearAttacks > 0 && !given.attack() {
			return card.clearCost()
		}
		attacks += given.Cost
	}
	if !card.clearedBy(len(c.Discard), attacks) {
		return card.clearCost()
	}
	return nil
}

// canGiveUp says why one of the cards a command would discard isn't allowed. It
// has to be one you could play, or you could clear one negative card by throwing
// away another.
func (f *Fight) canGiveUp(c Command, n int) error {
	i := c.Discard[n]
	if !within(f.Hand, i) {
		return ErrNoCard
	}
	if i == c.Index || slices.Contains(c.Discard[:n], i) || f.Hand[i].Kind().Play == nil {
		return ErrBadDiscard
	}
	return nil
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
	f.emit(cardEvent(CardCleared, card))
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
	kind := card.Kind()
	cost := kind.Cost
	if !kind.Targeted || kind.Reach || kind.Item() {
		return cost
	}
	return cost + f.inTheWay(target)
}

// AttackBonus is the extra damage a card would do now, on top of its own.
func (f *Fight) AttackBonus(card Card) int {
	if !card.Kind().attack() {
		return 0
	}
	n := f.applied(card.Slot).GearBonus + f.extra(You, DamageDealt)
	if bonus := f.Adventurer.Kind().attackBonus; bonus != nil {
		n += bonus(f)
	}
	return n
}
