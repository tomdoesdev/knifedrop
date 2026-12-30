package sim

import "slices"

// CardByNumber reads a selected copy without exposing how the pile is
// ordered. A missing card returns the zero value, as it has no definition.
func CardByNumber(pile []Card, num int) Card {
	if i := cardIndex(pile, num); i >= 0 {
		return pile[i]
	}
	return Card{}
}

// cardIndex resolves a physical card only when its current position is needed.
// Selections and recordings stay valid when the pile is reordered.
func cardIndex(pile []Card, num int) int {
	return slices.IndexFunc(pile, func(c Card) bool { return c.Num == num })
}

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
