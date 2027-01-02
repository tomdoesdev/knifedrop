package state

import (
	"slices"

	core "knifedrop/content"
)

// An EffectKey is one effect of one thing. Two copies never share it, and
// neither do two things on one die.
type EffectKey struct {
	ID    ID
	Face  int // the one it's on, if it only belongs to one face of a die
	Index int
}

// A Tally is what one effect remembers. Seen counts the moments towards an
// effect that only happens every few times. Used is the turn it last happened
// in, and a fight starts at turn 1, so 0 is never.
type Tally struct {
	EffectKey
	Seen, Used int
}

// Spent says if the limit for a turn or a fight is used up.
func (n Tally) Spent(limit string, turn int) bool {
	return limit == "turn" && n.Used == turn || limit == "fight" && n.Used > 0
}

// Tally is empty for an effect that has nothing to remember yet.
func (b *Battle) Tally(e EffectKey) Tally {
	if i := b.tallied(e); i >= 0 {
		return b.Tallies[i]
	}
	return Tally{}
}

// Note gives the tally to change, and makes room for it.
func (b *Battle) Note(e EffectKey) *Tally {
	i := b.tallied(e)
	if i < 0 {
		i = len(b.Tallies)
		b.Tallies = append(b.Tallies, Tally{EffectKey: e})
	}
	return &b.Tallies[i]
}

func (b *Battle) tallied(e EffectKey) int {
	return slices.IndexFunc(b.Tallies, func(n Tally) bool { return n.EffectKey == e })
}

// A tally outlives what it's about, such as an aura that ended or a die that
// left. IDs are never used again, so that does no harm.
func (b *Battle) validTallies() bool {
	return !slices.ContainsFunc(b.Tallies, func(n Tally) bool {
		return n.ID <= 0 || min(n.Face, n.Index, n.Seen, n.Used) < 0 || n.Face > core.Faces || n.Used > b.Turn
	})
}
