package sim

import "slices"

// A draw can be owed until the next playable turn. Track its position in
// the queue so its discount never spills onto the ordinary opening hand.
type handChange struct {
	discount
	start, end int
	bonus      bool
}

// discount makes some cards cost less, once you have them.
type discount struct {
	Filter  Shape `json:"filter,omitempty"` // which ones, or nothing for all of them
	By      int   `json:"by,omitempty"`
	Expires bool  `json:"expires,omitempty"` // at the end of this turn
}

func (c handChange) apply(cat *Catalog, cards []Card) {
	for i := max(c.start, 0); i < min(c.end, len(cards)); i++ {
		card := &cards[i]
		if c.bonus {
			card.Extra = card.kind(cat).spare()
		}
		if c.By > 0 && c.matches(card.kind(cat)) {
			card.Cheaper, card.expires = c.By, c.Expires
		}
	}
}

// Use the same attack test as on_attack and the original set_up.
func (c handChange) matches(card CardKind) bool {
	if c.Filter == Attack {
		return card.attack()
	}
	return c.Filter == "" || card.CountsAs(c.Filter)
}

var discountFilters = []Shape{"", Attack, Defend, Trick, Storm}

// readDiscount is the same for the cards you draw and the ones you're given.
func (g *given) readDiscount() discount {
	o := g.options
	if o == nil {
		return discount{}
	}
	c := discount{Shape(o.text("filter")), o.number("discount", 1), o.flag("this_turn")}
	o.reject(!slices.Contains(discountFilters, c.Filter) || c.By > 99, "choose a card type and a discount of 1 to 99")
	o.reject(c.By == 0 && (c.Filter != "" || c.Expires), "choose a discount before setting its duration or filter")
	return c
}

// Keep deferred draws in the same order as the actions that requested them.
// Use a value receiver so two uses never share offsets in the deck.
func (c handChange) draw(f *Fight, n int) {
	if f.ending() {
		c.start, c.end = f.owed, f.owed+n
		f.owed += n
		if c.By != 0 || c.bonus {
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
func draws(f *Fight, _ Subject, _ moment, d Deed, n int) {
	handChange{discount: d.Discount, bonus: d.Do == "draw_bonus"}.draw(f, n)
}

func sayDraw(noun string) wording {
	return func(_ *content, d Deed) string { return "draw " + plural(noun)(d.Amount.Fixed) }
}

// drawSoon draws some cards. If it isn't your turn, you get them when it is, so they can't
// change what was in your hand as you ended it.
func (f *Fight) drawSoon(n int) { handChange{}.draw(f, n) }

func showSetUp(s signing, d Deed) []Signs {
	return []Signs{means(SignBonusCard), slices.Concat(means(SignAttackCard, SignThen), Signs{{Means: SignExerting, N: -s.amount(d.Amount)}})}
}

// setUp is the original shorthand for one discounted bonus draw.
func (f *Fight) setUp(cheaper int) {
	handChange{bonus: true, discount: discount{Filter: Attack, By: cheaper}}.draw(f, 1)
}
