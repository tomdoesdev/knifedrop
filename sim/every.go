package sim

import (
	"cmp"
	"maps"
	"slices"
)

// These are for checking that everything has something, such as a picture.

// EveryCard is every fight card and item there is, in order.
func EveryCard() []CardID { return every(loaded.cards) }

// EveryAura is every aura you could see on someone, in order. A talent works like one, but
// it's shown with your talents.
func EveryAura() []AuraID {
	return slices.DeleteFunc(every(loaded.auras), func(id AuraID) bool { return TalentID(id).Known() })
}

// EveryEnemy is everyone you could fight, in order.
func EveryEnemy() []EnemyID { return every(loaded.enemies) }

// EveryDelveCard is every card that could be on the board, in order.
func EveryDelveCard() []DelveCardID { return every(loaded.delveCards) }

func every[ID cmp.Ordered, T any](all map[ID]T) []ID { return slices.Sorted(maps.Keys(all)) }
