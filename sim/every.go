package sim

import (
	"cmp"
	"maps"
	"slices"
)

// These are for checking that everything has something, such as a picture.

// EveryCard is every fight card and item there is, in order.
func (cat *Catalog) EveryCard() []CardID { return every(cat.cards) }

// EveryAura is every aura you could see on someone, in order. A class works like one, and
// so does an adventurer's passive, but they're shown somewhere else.
func (cat *Catalog) EveryAura() []AuraID {
	return slices.DeleteFunc(every(cat.auras), func(id AuraID) bool {
		return cat.auras[id].hidden || AdventurerID(id).Known(cat)
	})
}

// EveryChain is every chain there is, whatever's in your deck.
func (cat *Catalog) EveryChain() []Chain { return project(cat.chains, Chain.copy) }

// EveryEnemy is everyone you could fight, in order. That leaves out the ones that are only for tests.
func (cat *Catalog) EveryEnemy() []EnemyID {
	return slices.DeleteFunc(every(cat.enemies), func(id EnemyID) bool { return cat.enemies[id].debug })
}

// EveryDelveCard is every card that could be on the board, in order. That leaves out the ones that are
// only for tests.
func (cat *Catalog) EveryDelveCard() []DelveCardID {
	return slices.DeleteFunc(every(cat.delveCards), func(id DelveCardID) bool { return cat.delveCards[id].debug })
}

func every[ID cmp.Ordered, T any](all map[ID]T) []ID { return slices.Sorted(maps.Keys(all)) }
