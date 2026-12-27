package sim

import (
	"cmp"
	"maps"
	"slices"
)

// These are for checking that everything has something, such as a picture.

// EveryCard is every fight card and item there is, in order.
func EveryCard() []CardID { return every(loaded.cards) }

// EveryAura is every aura you could see on someone, in order. A class works like one, and
// so does an adventurer's passive, but they're shown somewhere else.
func EveryAura() []AuraID {
	return slices.DeleteFunc(every(loaded.auras), func(id AuraID) bool {
		return loaded.auras[id].hidden || AdventurerID(id).Known()
	})
}

// EveryChain is every chain there is, whatever's in your deck.
func EveryChain() []Chain { return slices.Clone(loaded.chains) }

// EveryEnemy is everyone you could fight, in order. That leaves out the ones that are only for tests.
func EveryEnemy() []EnemyID {
	return slices.DeleteFunc(every(loaded.enemies), func(id EnemyID) bool { return loaded.enemies[id].debug })
}

// EveryDelveCard is every card that could be on the board, in order. That leaves out the ones that are
// only for tests.
func EveryDelveCard() []DelveCardID {
	return slices.DeleteFunc(every(loaded.delveCards), func(id DelveCardID) bool { return loaded.delveCards[id].debug })
}

func every[ID cmp.Ordered, T any](all map[ID]T) []ID { return slices.Sorted(maps.Keys(all)) }
