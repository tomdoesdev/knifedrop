package sim

// Some things make your attacks do a percentage more. It's worked out from the whole blow, so
// it counts your own bonuses, but nothing about whoever you're hitting.

// attackScaling is every percentage that a card would get, by what gives it.
func (f *Fight) attackScaling(card Card) (all Sum) {
	if !f.kind(card).attack() {
		return nil
	}
	f.imbuing(card, func() { all = f.asks(You, beforeScale, moment{candidate: card, isAttack: true}) })
	return all
}

// scaled adds what the percentages come to, and then takes off whatever's weakening you. Only your
// own blows get either.
func (f *Fight) scaled(why Sum, t DamageType) Sum {
	if !f.swinging {
		return why
	}
	return f.weakened(You, why.with(Part{percentOf(why.total(), f.scaling.total()), f.scaling.names()}), t)
}

// percentOf rounds up, so a small percentage is never worth nothing.
func percentOf(n, percent int) int { return (max(0, n)*percent + 99) / 100 }

// justMoved is every enemy that what you're using has moved, once each.
func (f *Fight) justMoved() []Subject {
	return union(nil, f.moved[f.movedBefore:])
}
