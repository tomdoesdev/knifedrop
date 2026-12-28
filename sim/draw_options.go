package sim

import "slices"

// A draw can be owed until the next playable turn. Track its position in
// the queue so its discount never spills onto the ordinary opening hand.
type handChange struct {
	start, end     int
	filter         Shape
	cheaper        int
	expires, bonus bool
}

func (c handChange) apply(cat *Catalog, cards []Card) {
	for i := max(c.start, 0); i < min(c.end, len(cards)); i++ {
		card := &cards[i]
		if c.bonus {
			card.Extra = card.kind(cat).spare()
		}
		if c.cheaper > 0 && c.matches(card.kind(cat)) {
			card.Cheaper, card.expires = c.cheaper, c.expires
		}
	}
}

// Use the same attack test as on_attack and the original set_up.
func (c handChange) matches(card CardKind) bool {
	if c.filter == Attack {
		return card.attack()
	}
	return c.filter == "" || card.CountsAs(c.filter)
}

var discountFilters = []Shape{"", Attack, Defend, Trick, Storm}

// Read a discount once. Bonus draws and created cards have different
// lifetimes, but they use the same filter and cost change.
func (g *given) handChange() handChange {
	c := handChange{bonus: g.name == "draw_bonus"}
	o := g.options
	if o == nil {
		return c
	}
	c.filter, c.cheaper, c.expires = Shape(o.text("filter")), o.number("discount", 1), o.flag("this_turn")
	o.reject(!slices.Contains(discountFilters, c.filter) || c.cheaper > 99, "choose a card type and a discount of 1 to 99")
	o.reject(c.cheaper == 0 && (c.filter != "" || c.expires), "choose a discount before setting its duration or filter")
	return c
}

// Keep deferred draws in the same order as the actions that requested them.
// Use a value receiver so two uses never share offsets in the deck.
func (c handChange) draw(f *Fight, n int) {
	if f.ending() {
		c.start, c.end = f.owed, f.owed+n
		f.owed += n
		if c.cheaper != 0 || c.bonus {
			f.pendingDraws = append(f.pendingDraws, c)
		}
		return
	}
	if f.forecasting {
		f.previewDraw(n)
	}
	c.start = len(f.Hand)
	f.draw(n)
	c.end = len(f.Hand)
	c.apply(f.Catalog, f.Hand)
}

// Both draw actions share calculations and discount timing.
func drawDeed(g *given) deed {
	q, change := g.amount(), g.change
	sign, noun := SignDrawing, "card"
	if change.bonus {
		sign, noun = SignBonusCard, "bonus card"
	}
	if q.fixed != 1 {
		noun += "s"
	}
	return deed{draws: true, do: some(q, yours(change.draw)), say: words("draw %d "+noun, q), show: several(sign, q)}
}

// drawSoon draws some cards. If it isn't your turn, you get them when it is, so they can't
// change what was in your hand as you ended it.
func (f *Fight) drawSoon(n int) { handChange{}.draw(f, n) }

// setUp is the original shorthand for one discounted bonus draw.
func (f *Fight) setUp(cheaper int) {
	handChange{bonus: true, filter: Attack, cheaper: cheaper}.draw(f, 1)
}
