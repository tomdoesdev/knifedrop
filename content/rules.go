package content

import "fmt"

// Rules are the numbers that belong to the whole game, and not to one card or
// enemy. Leave one out for its usual value.
type Rules struct {
	Hand    int // cards you draw each turn
	MaxHand int // cards you can hold, with the ones that stayed
	MaxDice int // dice you can have in a fight
	Reveal  int // cards that a card lets you pick from
	Deals   int // deals to compare before the best one is used
	Broken  int // extra turns that an enemy loses with a broken or interrupted move
}

// The reader only changes what a file mentions, so these stay for the rest.
// That way, zero can still be a choice.
var usual = Rules{Hand: 5, MaxHand: 8, MaxDice: 8, Reveal: 3, Deals: 12, Broken: 1}

// MaxFoes is how many places there are in a line of enemies. Cards, guards and
// checks count ranks up to the same number.
const MaxFoes = 6

// Each card more doubles the ways to redraw, and a command names every card.
const MaxHand = 8

// Each die more adds to the ways to pay, and the tray has to show them all.
const MaxDice = 10

// Some deals break a limit. This many is enough to find one that doesn’t.
const MaxDeals = 100

func (r Rules) validate(v *checks) {
	for _, n := range []struct {
		name          string
		value, lo, hi int
	}{
		{"hand", r.Hand, 1, r.MaxHand},
		{"maxhand", r.MaxHand, 1, MaxHand},
		{"maxdice", r.MaxDice, 4, MaxDice},
		{"reveal", r.Reveal, 2, 5},
		{"deals", r.Deals, 1, MaxDeals},
		{"broken", r.Broken, 0, 9},
	} {
		v.want(n.value >= n.lo && n.value <= n.hi, "rules", fmt.Sprintf("%s must be from %d to %d", n.name, n.lo, n.hi))
	}
}
