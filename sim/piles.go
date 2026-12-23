package sim

import "slices"

// These are for any pile of cards.

func within(pile []Card, i int) bool { return i >= 0 && i < len(pile) }

// indexOf is where a kind of card is in a pile, or -1.
func indexOf(pile []Card, id CardID) int {
	return slices.IndexFunc(pile, func(c Card) bool { return c.ID == id })
}

// indexOfSame finds one particular card, however much of it has been used.
func indexOfSame(pile []Card, card Card) int {
	return slices.IndexFunc(pile, func(c Card) bool { return c.Num == card.Num })
}

// countOf is how many of a kind of card there are.
func countOf(id CardID, piles ...[]Card) int {
	n := 0
	for _, card := range slices.Concat(piles...) {
		if card.ID == id {
			n++
		}
	}
	return n
}

func takeOut(pile *[]Card, i int) Card {
	card := (*pile)[i]
	*pile = slices.Delete(*pile, i, i+1)
	return card
}
