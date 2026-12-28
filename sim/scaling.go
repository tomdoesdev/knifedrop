package sim

import "slices"

// Some things make your attacks do a percentage more. It's worked out from the whole blow, so
// it counts your own bonuses, but nothing about whoever you're hitting.

// attackScaling is every percentage that a card would get, by what gives it.
func (f *Fight) attackScaling(card Card) (all Sum) {
	if !f.Kind(card).attack() {
		return nil
	}
	f.imbuing(card, func() { all = f.asks(You, beforeScale, moment{candidate: card, isAttack: true}) })
	return all
}

// scaled adds what the percentages come to. Only your own blows get it.
func (f *Fight) scaled(why Sum) Sum {
	if !f.swinging {
		return why
	}
	return why.with(Part{percentOf(why.total(), f.scaling.total()), f.scaling.names()})
}

// percentOf rounds up, so a small percentage is never worth nothing.
func percentOf(n, percent int) int { return (max(0, n)*percent + 99) / 100 }

// justMoved is every enemy that what you're using has moved, once each.
func (f *Fight) justMoved() []Subject {
	var all []Subject
	for _, who := range f.moved[f.movedBefore:] {
		if !slices.Contains(all, who) {
			all = append(all, who)
		}
	}
	return all
}
