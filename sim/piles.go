package sim

import "slices"

// These are for any pile of cards.

func within(pile []Card, i int) bool { return i >= 0 && i < len(pile) }

// indexOf is where a kind of card is in a pile, or -1.
func indexOf(pile []Card, id CardID) int {
	return slices.IndexFunc(pile, func(c Card) bool { return c.ID == id })
}

// countOf is how many of a kind of card there are.
func countOf(id CardID, piles ...[]Card) int {
	n := 0
	for _, pile := range piles {
		n += countWhere(pile, func(c Card) bool { return c.ID == id })
	}
	return n
}

func countWhere[T any](all []T, is func(T) bool) int {
	n := 0
	for _, each := range all {
		if is(each) {
			n++
		}
	}
	return n
}

func takeOut[T any](pile *[]T, i int) T {
	card := (*pile)[i]
	*pile = slices.Delete(*pile, i, i+1)
	return card
}
