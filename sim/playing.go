package sim

import (
	"slices"
)

func (f *Fight) canPlay(c Command) error {
	inHand := within(f.Hand, c.Index)
	if inHand && f.Hand[c.Index].Kind().Item() {
		return f.canUseItem(f.Hand[c.Index], c)
	}
	if f.Winded {
		return ErrWinded
	}
	if !inHand {
		return ErrNoCard
	}
	card := f.Hand[c.Index].Kind()
	if card.Play == nil {
		return ErrUnplayable
	}
	if card.Targeted && f.enemyAt(c.Target) < 0 {
		return ErrNoTarget
	}
	if card.Pay > 0 && f.Health <= card.Pay {
		return ErrTooHurt
	}
	if card.Choose != (Choices{}) {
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
	// Discarded last, so a card that draws can't shuffle itself back in.
	if card.Kind().Lasts { // it's used up
		f.Graveyard = append(f.Graveyard, card)
	} else {
		f.Discard = append(f.Discard, card)
	}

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

// carryOut does what a card or item says.
func (f *Fight) carryOut(card Card, target Square) {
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
func (f *Fight) playTwice(card Card, target Square) {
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
	attacks := 0
	for n, i := range c.Discard {
		if !within(f.Hand, i) {
			return ErrNoCard
		}
		// Otherwise you could clear one negative card by throwing away another.
		if i == c.Index || slices.Contains(c.Discard[:n], i) || f.Hand[i].Kind().Play == nil {
			return ErrBadDiscard
		}
		given := f.Hand[i].Kind()
		if card.clearAttacks > 0 && !given.attack() {
			return card.clearCost()
		}
		attacks += given.Cost
	}
	if attacks < card.clearAttacks || card.clearCards > 0 && len(c.Discard) != card.clearCards {
		return card.clearCost()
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
func (f *Fight) WouldOverexert(card Card, target Square) bool {
	cost := f.Cost(card, target)
	return !card.Kind().Item() && cost > 0 && f.Exertion+cost >= BarSize
}

// Cost is how much exertion a card adds when aimed at a square. Each enemy in
// the way adds 1, unless the card is made for reach.
func (f *Fight) Cost(card Card, target Square) int {
	kind := card.Kind()
	cost := kind.Cost
	if !kind.Targeted || kind.Reach || kind.Item() {
		return cost
	}
	for _, e := range f.Enemies {
		if e.At.Col == target.Col && e.At.Row < target.Row {
			cost++
		}
	}
	return cost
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
