package sim

import (
	"slices"
)

// Weight is everything you're carrying, including items you've taken out of the
// satchel but not used up. Gear you're wearing doesn't count.
func (f *Fight) Weight() int {
	return weigh(f.everything()...)
}

func (f *Fight) everything() [][]Card {
	return [][]Card{f.Baggage, f.Satchel, f.Bag, f.Belt, f.Hand, f.Draw, f.Discard}
}

func weigh(piles ...[]Card) int {
	w := 0
	for _, card := range slices.Concat(piles...) {
		w += card.Kind().Weight
	}
	return w
}

// PipsFor is how many pips a weight blocks. Past MaxBlocked, each one becomes a
// stack of Overexertion at the start of a fight instead.
func PipsFor(weight int) int {
	return (max(0, weight-ComfortableLoad) + weightPerPip - 1) / weightPerPip
}

// loadUp blocks pips for the weight you start with. Any that don't fit on the
// bar become Overexertion instead.
func (f *Fight) loadUp() {
	pips := PipsFor(f.Weight())
	f.Blocked = min(pips, MaxBlocked)
	f.Exertion = f.Blocked
	f.SetAura(You, Overexertion, pips-f.Blocked)
	f.bringAuras()
}

// reweigh is for when you're carrying less. It frees pips, lowers the bar to
// match, and ends anything you only had while you carried it.
func (f *Fight) reweigh() {
	if freed := f.Blocked - min(PipsFor(f.Weight()), MaxBlocked); freed > 0 {
		f.Blocked -= freed
		f.Exertion -= freed
		f.emit(Event{Kind: PipsFreed, Amount: freed})
	}
	f.carryAuras(func(id AuraID, from source) {
		f.as(from, func() { f.giveAura(You, id, 1) })
	})
}

// bringAuras gives you what you already had when the fight began.
func (f *Fight) bringAuras() {
	for _, l := range f.Lasting {
		f.put(You, l.Aura, source{name: l.From}, l.Stacks)
	}
	f.carryAuras(func(id AuraID, from source) { f.put(You, id, from, 1) })
}

// carryAuras gives you the auras of everything you're carrying, and takes away
// those of anything you aren't.
func (f *Fight) carryAuras(give func(AuraID, source)) {
	carrying := map[CardID]bool{} // by kind, because two gems don't make you see any better
	for _, card := range slices.Concat(f.everything()...) {
		id, aura := card.ID, card.Kind().whileCarried
		if aura == "" || carrying[id] {
			continue
		}
		carrying[id] = true
		from := source{name: string(id), carried: true}
		if !slices.ContainsFunc(f.grants, func(g grant) bool { return g.from == from }) {
			give(aura, from)
		}
	}
	f.endAuras(putDown, true, func(g grant) bool { return g.from.carried && !carrying[CardID(g.from.name)] })
}
