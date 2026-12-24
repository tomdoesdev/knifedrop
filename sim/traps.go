package sim

import (
	"fmt"
	"strings"
)

// Some of the cards in your deck can come from the ground you're fighting on, for
// that fight only. The bad ones catch you if you're still holding them when your turn
// ends. The good ones are yours to use, and some can wait in the line: placed.go is
// about those. Each works once. A fight never knows what ground it was: an aura put
// the cards in your deck.

// catch is what a card does if you're still holding it when your turn ends.
type catch struct {
	damage, threat int
	aura           Aura
}

// Catches says whether holding on to this is bad for you.
func (c CardKind) Catches() bool { return c.catches != nil }

func (c catch) describe() string {
	var does []string
	if c.damage > 0 {
		does = append(does, fmt.Sprintf("you take %d damage", c.damage))
	}
	if c.threat > 0 {
		does = append(does, fmt.Sprintf("+%d threat", c.threat))
	}
	if c.aura.ID != "" {
		does = append(does, "you're "+c.aura.named(1))
	}
	return strings.Join(does, ", ")
}

// caught is every bad card you're still holding as your turn ends. Each one is done
// after that.
func (f *Fight) caught() {
	var kept, bad []Card
	for _, card := range f.Hand {
		if card.Kind().Catches() {
			bad = append(bad, card)
		} else {
			kept = append(kept, card)
		}
	}
	if bad == nil {
		return
	}
	f.Hand = kept
	for _, card := range bad {
		f.Graveyard = append(f.Graveyard, card)
		f.catchYou(card)
	}
}

func (f *Fight) catchYou(card Card) {
	f.emit(cardEvent(TrapCaught, card))
	k := card.Kind()
	was := f.cause
	f.cause = k.Name
	f.hurt(You, k.catches.damage)
	f.cause = was
	f.makeNoise(k.catches.threat)
	if id := k.catches.aura.ID; id != "" {
		f.as(source{name: string(card.ID)}, func() { f.giveAura(You, id, 1) })
	}
}

// groundCards is what some auras put in your deck for the fight that's starting.
func groundCards(auras []AuraStack) []CardID {
	var added []CardID
	for _, a := range auras {
		for range a.Stacks {
			added = append(added, a.Aura.Kind().cards...)
		}
	}
	return added
}

// cardNames is a list of cards, for the player.
func cardNames(ids []CardID, cards map[CardID]CardKind) string {
	var names []string
	for _, id := range ids {
		names = append(names, cards[id].Name)
	}
	return together(names)
}
