package sim

import (
	"slices"
)

// Weight is everything you're carrying, including items you've found by
// rummaging but not used up. Gear you're wearing doesn't count.
func (f *Fight) Weight() int {
	return weigh(f.everything()...)
}

func (f *Fight) everything() [][]Card {
	return [][]Card{f.Baggage, f.Bag, f.Belt, f.Hand, f.Aside, f.Draw, f.Discard}
}

func weigh(piles ...[]Card) int {
	w := 0
	for _, card := range slices.Concat(piles...) {
		w += card.Kind().Weight
	}
	return w
}

// PipsFor is how many pips a weight blocks. Past MaxBlocked, each one becomes a
// Strain in your deck at the start of a fight instead.
func PipsFor(weight int) int {
	return (max(0, weight-ComfortableLoad) + weightPerPip - 1) / weightPerPip
}

// loadUp fills the bar with what your load blocks, and gives you what you bring.
func (f *Fight) loadUp() {
	f.Blocked = min(PipsFor(f.Weight()), MaxBlocked)
	f.Exertion = f.Blocked
	f.bringAuras()
}

// reweigh is for when you're carrying less. It frees pips, and lowers the bar to
// match.
func (f *Fight) reweigh() {
	if freed := f.Blocked - min(PipsFor(f.Weight()), MaxBlocked); freed > 0 {
		f.Blocked -= freed
		f.Exertion -= freed
		f.emit(Event{Kind: PipsFreed, Amount: freed})
	}
}

// bringAuras gives you what you already had when the fight began.
func (f *Fight) bringAuras() {
	for _, l := range f.Lasting {
		f.put(You, l.Aura, source{name: l.From}, l.Stacks)
	}
}
