package state

import "slices"

// A Tally is what one effect remembers. Seen counts the moments towards an
// effect that only happens every few times. Used is the turn it last happened
// in, and a fight starts at turn 1, so 0 is never.
type Tally struct{ Seen, Used int }

// Spent says if the limit for a turn or a fight is used up.
func (n Tally) Spent(limit string, turn int) bool {
	return limit == "turn" && n.Used == turn || limit == "fight" && n.Used > 0
}

// Tally is empty for an effect that has nothing to remember yet.
func (b *Battle) Tally(id ID, effect int) Tally {
	if list := b.Tallies[id]; effect < len(list) {
		return list[effect]
	}
	return Tally{}
}

// Note gives the tally to change, and makes room for it.
func (b *Battle) Note(id ID, effect int) *Tally {
	if b.Tallies == nil {
		b.Tallies = map[ID][]Tally{}
	}
	list := b.Tallies[id]
	for len(list) <= effect {
		list = append(list, Tally{})
	}
	b.Tallies[id] = list
	return &list[effect]
}

// A tally outlives what it's about, such as an aura that ended or a die that
// left. IDs are never used again, so that does no harm.
func (b *Battle) validTallies() bool {
	for id, list := range b.Tallies {
		if id <= 0 || slices.ContainsFunc(list, b.wrong) {
			return false
		}
	}
	return true
}

func (b *Battle) wrong(n Tally) bool { return min(n.Seen, n.Used) < 0 || n.Used > b.Turn }
