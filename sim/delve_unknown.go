package sim

import (
	"slices"

	lua "github.com/yuin/gopher-lua"
)

// An unknown memory is one that isn't quite yours. You choose a card from it, and it's in
// your deck for the rest of the run. Which cards you're offered is luck, but it leans
// towards ones that suit you. Each says how well in its own "suits" hook.

// UnknownMemory is where the deck says those cards came from.
const UnknownMemory = "An unknown memory"

// offered is how many cards or fragments you usually choose between.
const offered = 3

type weighted = weightedID[CardID]

// Unknown memories draw from every class. Filter before running Lua so
// a scenario-only hook cannot influence a regular run or consume luck.
func (c CardKind) offerableMemory() bool { return !c.debug && c.suits != nil }

// suited is every card you could find, by how well each suits you.
func (p *Person) suited() []weighted {
	var all []weighted
	for _, id := range every(p.Catalog.cards) {
		card := p.Catalog.cards[id]
		if !card.offerableMemory() {
			continue
		}
		n, _ := card.suits(p).(lua.LNumber)
		if n >= 1 {
			all = append(all, weighted{id, int(n)})
		}
	}
	return all
}

// best is only the ones that suit you better than most, or all of them if they're the same.
func best(all []weighted) []weighted {
	total := totalWeight(all)
	above := slices.DeleteFunc(slices.Clone(all), func(w weighted) bool { return w.weight*len(all) <= total })
	if len(above) == 0 {
		return all
	}
	return above
}

// findMemories offers you some cards. The first is always one that suits you, and then
// they're shuffled, so you can't tell which it was.
func (v *delver) findMemories(choices, picks int) {
	left := v.suited()
	from := best(left)
	var cards []CardID
	for range min(choices, len(left)) {
		id := pickWeighted(v, from)
		cards = append(cards, id)
		left = slices.DeleteFunc(left, func(w weighted) bool { return w.id == id })
		from = left
	}
	if len(cards) == 0 {
		return
	}
	shuffled(v.luck(), cards)
	v.Delve.Found = append(v.Delve.Found, Found{Cards: cards, Picks: min(picks, len(cards))})
}
